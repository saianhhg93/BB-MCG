// What a win pays each fighter, as the original NPC scripts did: Điểm Anh Linh and EXP always, items, seal points and a talent stone by
// chance. Items that do not fit the bag go by mail. A talent stone that finds its own bag full is lost, and the player is told.
package expedition

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"

	"go.uber.org/zap"
)

const (
	itemPlans     = 3
	stonePlans    = 14
	weightPerUnit = 1000
)

type Good struct {
	ItemID int
	Count  int
	Mailed bool
}

type Payout struct {
	Char       *domainchar.Character
	OldLevel   int
	LeveledUp  bool
	Exp        int64
	Pve        int
	Seal       int
	Goods      []Good
	Ledgers    []*appitem.Ledger
	Stone      string
	StoneDelta map[string]interface{}
	StoneLost  bool
}

func defaultRoll(n int) int { return rand.Intn(n) }

func (s *Service) hit(pct int) bool { return pct > 0 && s.Roll(100) < pct }

func (s *Service) draw(kind int, key string) *models.PlanTemplate {
	var rows []*models.PlanTemplate
	total := 0
	for _, p := range s.Data.PlansByType(kind) {
		if p.St == key {
			rows, total = append(rows, p), total+int(p.R*weightPerUnit)
		}
	}
	if total <= 0 {
		return nil
	}
	slices.SortFunc(rows, func(a, b *models.PlanTemplate) int { return cmp.Compare(a.ID, b.ID) })
	at := s.Roll(total)
	for _, p := range rows {
		if at -= int(p.R * weightPerUnit); at < 0 {
			return p
		}
	}
	return nil
}

func (s *Service) credit(ctx context.Context, charID int64, exp int64, out *Payout) error {
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	out.Char, out.OldLevel, out.Exp = char, char.Level, exp
	char.PvePoint += out.Pve
	char.StoneSealPoint += out.Seal
	if exp > 0 {
		out.LeveledUp = char.GainExperience(exp)
	}
	return s.Chars.Update(ctx, char)
}

func (s *Service) PayWin(ctx context.Context, charID int64, area, fort int) (*Payout, error) {
	p := prizeOf(area, fort)
	out, err := s.payBag(ctx, charID, p)
	if err != nil {
		return nil, err
	}
	if s.hit(p.stonePct) {
		s.payStone(ctx, charID, p.stones[s.Roll(len(p.stones))], out)
	}
	return out, nil
}

func (s *Service) payBag(ctx context.Context, charID int64, p prize) (*Payout, error) {
	defer s.Items.LockCharacter(charID)()
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("winner not loaded", charID, err)
	}
	out := &Payout{Pve: p.pve}
	var goods []Good
	if s.hit(p.planPct) {
		out.Seal = p.seal
		if row := s.draw(itemPlans, p.plan); row != nil {
			goods = append(goods, Good{ItemID: int(row.Ii), Count: int(row.N)})
		} else {
			s.Logger.Error("expedition: item plan is empty", zap.String("plan", p.plan))
		}
	}
	if p.direct > 0 {
		goods = append(goods, Good{ItemID: directionItem, Count: p.direct})
	}
	if p.medal {
		goods = append(goods, Good{ItemID: heroMedal, Count: 1})
	}
	level := max(0, min(char.Level, len(predef.BasicGetExp)-1))
	if err := s.credit(ctx, charID, predef.BasicGetExp[level]*p.expPct/100, out); err != nil {
		return nil, s.fail("win not paid", charID, err)
	}
	for _, g := range goods {
		s.hand(ctx, charID, g, out)
	}
	return out, nil
}

func grantOf(g Good) appitem.BagGrant {
	return appitem.BagGrant{TemplateID: g.ItemID, ItemType: domainitem.ItemTypeConsumable, Count: g.Count, IsBound: true}
}

func (s *Service) hand(ctx context.Context, charID int64, g Good, out *Payout) {
	ledger := s.Items.OpenLedger(charID)
	err := ledger.Room(ctx, grantOf(g))
	if err == nil {
		if _, err = ledger.Give(ctx, grantOf(g)); err == nil {
			out.Goods, out.Ledgers = append(out.Goods, g), append(out.Ledgers, ledger)
			return
		}
		s.undo(ctx, charID, ledger)
	}
	_, mailErr := s.Mail.SendSystemMail(ctx, charID, "Viễn Chinh Vô Ưu", "Túi đồ không nhận được chiến lợi phẩm Viễn Chinh, hệ thống gửi qua thư.", 0, 0,
		[]domainmail.Attachment{{TemplateID: g.ItemID, StackCount: g.Count, IsBound: true}})
	if mailErr != nil {
		_ = s.fail(fmt.Sprintf("item %d not delivered", g.ItemID), charID, errors.Join(err, mailErr))
		return
	}
	g.Mailed = true
	out.Goods = append(out.Goods, g)
}

func (s *Service) payStone(ctx context.Context, charID int64, kind stone, out *Payout) {
	row := s.draw(stonePlans, fmt.Sprintf("14-%d-%d", kind.level, kind.page))
	if row == nil {
		s.Logger.Error("expedition: stone plan is empty", zap.Int("page", kind.page), zap.Int("level", kind.level))
		return
	}
	rec := s.Data.GetPetTalent(int(row.Ii))
	if rec == nil {
		s.Logger.Error("expedition: talent stone is missing", zap.Float64("stone_id", row.Ii))
		return
	}
	name, delta, err := s.Stones.GrantStone(ctx, charID, kind.page, kind.level, int(rec.PropType))
	if err != nil {
		out.StoneLost = true
		_ = s.fail("talent stone not granted", charID, err)
		return
	}
	out.Stone, out.StoneDelta = name, delta
}
