// What a win, a chest and the ranking pay. EXP and bound silver go to every fighter, charms and keys to the leader alone. A chest takes the
// cheapest key that opens it and gives every member the same find; a member whose bag is full gets it by mail.
package mirage

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"

	"go.uber.org/zap"
)

const weightPerUnit = 10000

type Item struct {
	ID    int
	Count int
	Lost  bool
}

type Payout struct {
	Char      *domainchar.Character
	OldLevel  int
	LeveledUp bool
	Exp       int64
	Silver    int64
	Items     []Item
	Ledger    *appitem.Ledger
}

type Find struct {
	CharacterID int64
	ItemID      int
	Count       int
	Rare        bool
	Mailed      bool
	Ledger      *appitem.Ledger
}

func weight(p *models.PlanTemplate) int { return int(math.Round(p.R * weightPerUnit)) }

func (s *Service) draw(plan string) *models.PlanTemplate {
	var rows []*models.PlanTemplate
	total := 0
	for _, p := range s.Data.PlansByType(int(plan[0] - '0')) {
		if p.St == plan && s.Data.GetItem(int(p.Ii)) != nil {
			rows, total = append(rows, p), total+weight(p)
		}
	}
	if total == 0 {
		return nil
	}
	slices.SortFunc(rows, func(a, b *models.PlanTemplate) int { return cmp.Compare(a.ID, b.ID) })
	at := s.Roll(total)
	for _, p := range rows {
		if at -= weight(p); at < 0 {
			return p
		}
	}
	return nil
}

func grantOf(p *models.PlanTemplate) appitem.BagGrant {
	return appitem.BagGrant{TemplateID: int(p.Ii), ItemType: domainitem.ItemTypeConsumable, Count: max(1, int(p.N)), IsBound: p.B == 1}
}

func share(table [161]int64, level int, pct int64) int64 {
	return table[max(0, min(level, len(table)-1))] * pct / 100
}

func (s *Service) PayWin(ctx context.Context, charID int64, npcID int, leads bool) (*Payout, error) {
	defer s.Items.LockCharacter(charID)()
	ctx = context.WithoutCancel(ctx)
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.Join(errors.New("character not loaded"), err)
	}
	char, t := char.Clone(), tierOfNPC(npcID)
	out := &Payout{Char: char, OldLevel: char.Level, Exp: share(predef.BasicGetExp, char.Level, t.expPct), Silver: share(predef.BasicGetMoney, char.Level, t.silverPct)}
	if s.Buffs.HasActiveBuff(ctx, charID, domain.ExpBuff) {
		out.Exp *= 2
	}
	char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, out.Silver)
	out.LeveledUp = char.GainExperience(out.Exp)
	if err := s.Chars.Update(ctx, char); err != nil {
		return nil, err
	}
	if !leads {
		return out, nil
	}
	out.Ledger = s.Items.OpenLedger(charID)
	if s.Roll(100) < charmPct {
		s.find(ctx, charID, charmPlan, out)
	}
	s.find(ctx, charID, t.keyPlan, out)
	return out, nil
}

func (s *Service) find(ctx context.Context, charID int64, plan string, out *Payout) {
	p := s.draw(plan)
	if p == nil {
		s.Logger.Error("mirage: plan is empty", zap.String("plan", plan))
		return
	}
	grant := grantOf(p)
	err := out.Ledger.Room(ctx, grant)
	if err == nil {
		if _, err = out.Ledger.Give(ctx, grant); err != nil {
			s.Logger.Error("mirage: loot not given", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	out.Items = append(out.Items, Item{ID: grant.TemplateID, Count: grant.Count, Lost: err != nil})
}

func (s *Service) keyFor(ctx context.Context, charID int64, kind int) (*domainitem.Item, error) {
	bag, err := s.Items.GetInventory(ctx, charID)
	if err != nil {
		return nil, s.fail("bag not read", charID, err)
	}
	var best *domainitem.Item
	for _, it := range bag {
		if !domain.Opens(it.TemplateID, kind) || s.Expired(it) {
			continue
		}
		if best == nil || it.TemplateID < best.TemplateID {
			best = it
		}
	}
	if best == nil {
		return nil, appitem.Refusal("Bạn không có chìa khóa mở được bảo rương này.")
	}
	return best, nil
}

func (s *Service) Expired(it *domainitem.Item) bool {
	until, limited := appitem.ParseInstanceExpiryMs(it.Properties)
	return limited && until > 0 && until <= s.Now().UnixMilli()
}

func (s *Service) take(id int) (kind int, ok bool) {
	event, now := s.Event(), s.Now()
	wave, ready := event.Wave(now)
	floor, slot := split(id, chestIDBase)
	_, chests, _ := shares(s.places(floor))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(event)
	if !ready || slot/perWave != wave || slot%perWave >= len(chests) || s.taken[id] {
		return 0, false
	}
	s.taken[id] = true
	return s.kindOf(event, floor, wave, slot%perWave), true
}

func (s *Service) putBack(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.taken, id)
}

func (s *Service) OpenChest(ctx context.Context, leaderID int64, others []int64, id int) ([]Find, error) {
	ctx = context.WithoutCancel(ctx)
	kind, ok := s.take(id)
	if !ok {
		return nil, appitem.Refusal("Bảo rương này không còn nữa.")
	}
	prize, first, err := s.unlock(ctx, leaderID, kind)
	if err != nil {
		s.putBack(id)
		return nil, err
	}
	finds := []Find{first}
	for _, charID := range others {
		finds = append(finds, s.copyFor(ctx, charID, prize))
	}
	for _, f := range finds {
		switch kind {
		case domain.Gold:
			s.achieve(ctx, f.CharacterID, domain.GoldAchievement)
		case domain.Mystery:
			s.achieve(ctx, f.CharacterID, domain.MysteryAchievement)
		}
	}
	return finds, nil
}

func (s *Service) unlock(ctx context.Context, charID int64, kind int) (*models.PlanTemplate, Find, error) {
	defer s.Items.LockCharacter(charID)()
	key, err := s.keyFor(ctx, charID, kind)
	if err != nil {
		return nil, Find{}, err
	}
	prize := s.draw(chestPlans[kind])
	if prize == nil {
		return nil, Find{}, s.fail("chest is empty", charID, errors.New("plan "+chestPlans[kind]))
	}
	ledger := s.Items.OpenLedger(charID)
	if key.StackCount > 1 && ledger.Room(ctx, grantOf(prize)) != nil {
		return nil, Find{}, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi mở bảo rương.")
	}
	if err := ledger.Take(ctx, key.ID, 1); err != nil {
		return nil, Find{}, s.fail("key not taken", charID, err)
	}
	if _, err := ledger.Give(ctx, grantOf(prize)); err != nil {
		s.undo(ctx, charID, ledger)
		return nil, Find{}, s.fail("chest item not given", charID, err)
	}
	return prize, findOf(charID, prize, ledger), nil
}

func (s *Service) undo(ctx context.Context, charID int64, ledger *appitem.Ledger) {
	if err := ledger.Undo(ctx); err != nil {
		s.Logger.Error("mirage: items not put back", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func findOf(charID int64, p *models.PlanTemplate, ledger *appitem.Ledger) Find {
	return Find{CharacterID: charID, ItemID: int(p.Ii), Count: max(1, int(p.N)), Rare: p.R <= rareRate, Ledger: ledger}
}

func (s *Service) copyFor(ctx context.Context, charID int64, p *models.PlanTemplate) Find {
	defer s.Items.LockCharacter(charID)()
	ledger, grant := s.Items.OpenLedger(charID), grantOf(p)
	err := ledger.Room(ctx, grant)
	if err == nil {
		if _, err = ledger.Give(ctx, grant); err == nil {
			return findOf(charID, p, ledger)
		}
		s.undo(ctx, charID, ledger)
	}
	out := findOf(charID, p, nil)
	out.Mailed = true
	if _, mailErr := s.Mail.SendSystemMail(ctx, charID, "Ảo Cảnh Tầm Bảo", "Túi đồ đã đầy, vật phẩm trong bảo rương được gửi qua thư.", 0, 0,
		[]domainmail.Attachment{{TemplateID: grant.TemplateID, StackCount: grant.Count, IsBound: grant.IsBound}}); mailErr != nil {
		s.Logger.Error("mirage: chest item not delivered", zap.Int64("char_id", charID), zap.Int("item_id", grant.TemplateID), zap.Error(errors.Join(err, mailErr)))
	}
	return out
}

func (s *Service) ClaimPrize(ctx context.Context, charID int64) (*Find, int, error) {
	defer s.Items.LockCharacter(charID)()
	event := s.Event()
	if !event.Closed(s.Now()) {
		return nil, 0, appitem.Refusal(activitytime.Text(activitytime.Mirage, "Phần thưởng xếp hạng chỉ nhận được sau khi sự kiện kết thúc lúc 17:00."))
	}
	ranking, err := s.Ranking(ctx)
	if err != nil {
		return nil, 0, s.fail("ranking not read", charID, err)
	}
	at := slices.IndexFunc(ranking, func(f Finisher) bool { return f.CharacterID == charID })
	if at < 0 {
		return nil, 0, appitem.Refusal("Bạn chưa lên tới tầng 20 trong lần Ảo Cảnh gần nhất.")
	}
	ledger, grant := s.Items.OpenLedger(charID), appitem.BagGrant{TemplateID: domain.PrizeBag(ranking[at].Rank), ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: true}
	if ledger.Room(ctx, grant) != nil {
		return nil, 0, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi nhận thưởng.")
	}
	ok, err := s.Store.Claim(ctx, event.Key(), charID)
	if err != nil {
		return nil, 0, s.fail("prize not claimed", charID, err)
	}
	if !ok {
		return nil, 0, appitem.Refusal("Bạn đã nhận phần thưởng này rồi.")
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		s.undo(context.WithoutCancel(ctx), charID, ledger)
		if undoErr := s.Store.Unclaim(context.WithoutCancel(ctx), event.Key(), charID); undoErr != nil {
			s.Logger.Error("mirage: prize claim not given back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, 0, s.fail("prize not given", charID, err)
	}
	return &Find{CharacterID: charID, ItemID: grant.TemplateID, Count: 1, Ledger: ledger}, ranking[at].Rank, nil
}
