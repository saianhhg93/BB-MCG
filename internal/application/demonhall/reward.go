// What a win and a chest pay. A win pays every fighter EXP, bound silver, loot and sometimes a medal; loot that does not fit the bag
// goes by mail. A chest is claimed first, pays all or nothing, and gives the claim back when it could not pay.
package demonhall

import (
	"context"
	"errors"
	"math/rand"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/demonhall"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata/predef"

	"go.uber.org/zap"
)

type Payout struct {
	Char      *domainchar.Character
	OldLevel  int
	LeveledUp bool
	Exp       int64
	Silver    int64
	ItemID    int
	Count     int
	Rare      bool
	Mailed    bool
	Medal     bool
	Ledger    *appitem.Ledger
}

func defaultRoll(n int) int { return rand.Intn(n) }

func share(table [161]int64, level int, pct int64) int64 {
	return table[max(0, min(level, len(table)-1))] * pct / 100
}

func (s *Service) draw(table []loot) loot {
	total := 0
	for _, l := range table {
		total += l.weight
	}
	if total == 0 {
		return loot{}
	}
	at := s.Roll(total)
	for _, l := range table {
		if at < l.weight {
			if l.itemID == firstFormula {
				l.itemID += s.Roll(formulaCount)
			}
			return l
		}
		at -= l.weight
	}
	return loot{}
}

func (s *Service) credit(ctx context.Context, charID, expPct, silverPct int64) (*Payout, error) {
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	out := &Payout{Char: char, OldLevel: char.Level, Exp: share(predef.BasicGetExp, char.Level, expPct), Silver: share(predef.BasicGetMoney, char.Level, silverPct)}
	char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, out.Silver)
	out.LeveledUp = char.GainExperience(out.Exp)
	return out, s.Chars.Update(ctx, char)
}

func grantOf(l loot) appitem.BagGrant {
	return appitem.BagGrant{TemplateID: l.itemID, ItemType: domainitem.ItemTypeConsumable, Count: l.count, IsBound: true}
}

func (s *Service) undo(ctx context.Context, charID int64, ledger *appitem.Ledger) {
	if err := ledger.Undo(context.WithoutCancel(ctx)); err != nil {
		s.Logger.Error("demon hall items not taken back", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) PayKill(ctx context.Context, charID int64, npcID int) (*Payout, error) {
	defer s.Items.LockCharacter(charID)()
	f := foes[npcID]
	out, err := s.credit(ctx, charID, f.expPct, f.silverPct)
	if err != nil {
		return nil, err
	}
	if prize := s.draw(f.loot); prize.itemID > 0 {
		s.handLoot(ctx, charID, prize, out)
	}
	if out.OldLevel > medalAboveLevel && f.medalPct > 0 && s.Roll(100) < f.medalPct {
		if _, _, err := s.Medals.AddMedalToBag(ctx, charID, medalID, 1); err != nil {
			s.Logger.Error("demon hall medal not granted", zap.Int64("char_id", charID), zap.Error(err))
		} else {
			out.Medal = true
		}
	}
	if npcID == domain.KingNPC {
		if err := s.Achievements.AdvanceOne(ctx, charID, domain.KingAchievement, 1); err != nil {
			s.Logger.Error("demon hall achievement not granted", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	return out, nil
}

func (s *Service) handLoot(ctx context.Context, charID int64, prize loot, out *Payout) {
	ledger, grant := s.Items.OpenLedger(charID), grantOf(prize)
	err := ledger.Room(ctx, grant)
	if err == nil {
		if _, err = ledger.Give(ctx, grant); err == nil {
			out.Ledger, out.ItemID, out.Count, out.Rare = ledger, prize.itemID, prize.count, prize.rare
			return
		}
		s.undo(ctx, charID, ledger)
	}
	_, mailErr := s.Mail.SendSystemMail(ctx, charID, "Chu Ma Điện", "Túi đồ không nhận được chiến lợi phẩm ở Chu Ma Điện, hệ thống gửi qua thư.", 0, 0,
		[]domainmail.Attachment{{TemplateID: prize.itemID, StackCount: prize.count, IsBound: true}})
	if mailErr != nil {
		s.Logger.Error("demon hall loot not delivered", zap.Int64("char_id", charID), zap.Int("item_id", prize.itemID), zap.Error(errors.Join(err, mailErr)))
		return
	}
	out.ItemID, out.Count, out.Rare, out.Mailed = prize.itemID, prize.count, prize.rare, true
}

func (s *Service) takeChest(id int) (func(), bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	day, now, ready := s.today()
	at := id - chestIDBase
	if !ready || !day.ChestsOn(now, s.kingDown) || at < 0 || at >= chestCount || s.opened[at] {
		return nil, false
	}
	s.opened[at] = true
	opened := s.opened
	return func() {
		s.mu.Lock()
		delete(opened, at)
		s.mu.Unlock()
	}, true
}

func (s *Service) OpenChest(ctx context.Context, charID int64, id int) (*Payout, error) {
	defer s.Items.LockCharacter(charID)()
	putBack, ok := s.takeChest(id)
	if !ok {
		return nil, appitem.Refusal("Bảo rương này không còn nữa.")
	}
	key := s.dayKey()
	claimed, err := s.Store.ClaimChest(ctx, key, charID)
	if err != nil {
		putBack()
		return nil, s.fail("chest not claimed", charID, err)
	}
	if !claimed {
		putBack()
		return nil, appitem.Refusal("Mỗi người chỉ được mở 1 bảo rương.")
	}
	out, err := s.payChest(ctx, charID)
	if err != nil {
		putBack()
		if undoErr := s.Store.UnclaimChest(context.WithoutCancel(ctx), key, charID); undoErr != nil {
			s.Logger.Error("demon hall chest claim not given back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, err
	}
	return out, nil
}

func (s *Service) payChest(ctx context.Context, charID int64) (*Payout, error) {
	prize := s.draw(chestLoot)
	ledger, grant := s.Items.OpenLedger(charID), grantOf(prize)
	if err := ledger.Room(ctx, grant); err != nil {
		return nil, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi mở bảo rương.")
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		s.undo(ctx, charID, ledger)
		return nil, s.fail("chest item not given", charID, err)
	}
	out, err := s.credit(ctx, charID, chestExpPct, chestSilverPct)
	if err != nil {
		s.undo(ctx, charID, ledger)
		return nil, s.fail("chest not paid", charID, err)
	}
	out.Ledger, out.ItemID, out.Count, out.Rare = ledger, prize.itemID, prize.count, prize.rare
	return out, nil
}
