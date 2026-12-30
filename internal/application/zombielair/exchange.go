// Cổ Đồng exchange (character or active pet) and coin deduction helpers for Sào Huyệt Cương Thi.
package zombielair

import (
	"context"
	"errors"
	"sort"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"

	"go.uber.org/zap"
)

type ExchangeResult struct {
	Target     string
	CoinsUsed  int
	ExpGained  int64
	Char       *domainchar.Character
	LeveledUp  bool
	Pet        *domainpet.Pet
	PetLeveled bool
	Ledger     *appitem.Ledger
}

func (s *Service) CountValidCoins(ctx context.Context, charID int64) (int, error) {
	items, err := s.items.GetAllItems(ctx, charID)
	if err != nil {
		return 0, err
	}
	tpl := s.itemTpl(CoinItemID)
	nowMs := s.Now().UnixMilli()
	total := 0
	for _, it := range items {
		if it == nil || it.TemplateID != CoinItemID || it.StackCount <= 0 {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeQuestBag {
			continue
		}
		if expMs := appitem.ResolveItemExpiryMs(it, tpl); expMs > 0 && expMs <= nowMs {
			continue
		}
		total += it.StackCount
	}
	return total, nil
}

func (s *Service) takeCoinsLocked(ctx context.Context, charID int64, qty int) (*appitem.Ledger, int, error) {
	items, err := s.items.GetAllItems(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	tpl := s.itemTpl(CoinItemID)
	nowMs := s.Now().UnixMilli()
	var valid []*domainitem.Item
	total := 0
	for _, it := range items {
		if it == nil || it.TemplateID != CoinItemID || it.StackCount <= 0 {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeQuestBag {
			continue
		}
		if expMs := appitem.ResolveItemExpiryMs(it, tpl); expMs > 0 && expMs <= nowMs {
			continue
		}
		valid = append(valid, it)
		total += it.StackCount
	}
	if total < qty {
		return nil, total, ErrNoCoins
	}
	sort.Slice(valid, func(i, j int) bool {
		if valid[i].SlotType != valid[j].SlotType {
			return valid[i].SlotType == domainitem.SlotTypeBag
		}
		return valid[i].ID < valid[j].ID
	})
	ledger := s.items.OpenLedger(charID)
	left := qty
	for _, it := range valid {
		if left <= 0 {
			break
		}
		take := min(left, it.StackCount)
		if err := ledger.Take(ctx, it.ID, take); err != nil {
			_ = ledger.Undo(ctx)
			return nil, total, err
		}
		left -= take
	}
	return ledger, qty, nil
}

func (s *Service) TakeCoins(ctx context.Context, charID int64, qty int) (*appitem.Ledger, error) {
	if qty <= 0 {
		return nil, nil
	}
	defer s.items.LockCharacter(charID)()
	ledger, _, err := s.takeCoinsLocked(ctx, charID, qty)
	return ledger, err
}

func (s *Service) UndoLedger(ctx context.Context, charID int64, ledger *appitem.Ledger) {
	if ledger == nil {
		return
	}
	defer s.items.LockCharacter(charID)()
	if err := ledger.Undo(ctx); err != nil {
		s.logger.Error("zombie lair ledger undo failed", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) ExchangeCoins(ctx context.Context, charID int64, toPet bool, all bool) (*ExchangeResult, error) {
	if !s.IsOpen() {
		return nil, ErrEventClosed
	}
	if s.items == nil || s.chars == nil {
		return nil, errors.New("zombie lair exchange dependencies missing")
	}
	defer s.items.LockCharacter(charID)()
	char, err := s.chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.Join(errors.New("character not found"), err)
	}
	var pet *domainpet.Pet
	if toPet {
		if s.pets == nil {
			return nil, ErrNoActivePet
		}
		pet, err = s.pets.GetActivePet(ctx, charID)
		if err != nil || pet == nil {
			return nil, ErrNoActivePet
		}
	}
	avail, err := s.CountValidCoins(ctx, charID)
	if err != nil {
		return nil, err
	}
	if avail <= 0 {
		return nil, ErrNoCoins
	}
	qty := 1
	if all {
		qty = avail
	}
	ledger, taken, err := s.takeCoinsLocked(ctx, charID, qty)
	if err != nil {
		return nil, err
	}
	exp := CoinExchangeExp(char.Level, taken)
	res := &ExchangeResult{CoinsUsed: taken, ExpGained: exp, Ledger: ledger}
	if toPet {
		res.Target = "pet"
		updatedPet, leveled, pErr := s.pets.GainExperience(ctx, charID, pet.ID, exp)
		if pErr != nil || updatedPet == nil {
			if uErr := ledger.Undo(ctx); uErr != nil {
				s.logger.Error("zombie lair coin rollback after pet exp error failed", zap.Int64("char_id", charID), zap.Error(uErr))
			}
			if pErr == nil {
				pErr = errors.New("pet exp update returned nil")
			}
			return nil, pErr
		}
		res.Pet = updatedPet
		res.PetLeveled = leveled
		return res, nil
	}
	res.Target = "char"
	cloned := char.Clone()
	leveled := cloned.GainExperience(exp)
	if err := s.chars.Update(ctx, cloned); err != nil {
		if uErr := ledger.Undo(ctx); uErr != nil {
			s.logger.Error("zombie lair coin rollback after char update error failed", zap.Int64("char_id", charID), zap.Error(uErr))
		}
		return nil, err
	}
	res.Char = cloned
	res.LeveledUp = leveled
	return res, nil
}
