// Stone Seal upgrades: stoneSealBore opens a hole, stoneSealSuccinct raises the seal level. Pay modes and prices are
// those of StoneSealBoreCanvas.as:
//
//	bore  payMode 1 = gold (boreGoldCost),     payMode 2 = dust + 1 diamond (boreDustCost, boreDiamondColor)
//	succ. payMode 1 = gold (succinctGoldCost), payMode 3 = dust (succinctDustCost)
//
// Bore prices are indexed by the number of bored holes, level prices by the current level. Everything is checked
// before anything is taken.
package stoneseal

import (
	"context"
	"fmt"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

func (s *Service) Bore(ctx context.Context, charID int64, equipSid, sealIndex, payMode int, materialItemID int64) (*Result, error) {
	if err := validate(equipSid, sealIndex); err != nil {
		return nil, err
	}
	defer s.lockCharacter(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry := state.entry(equipSid)
	if _, bored := entry.Data[sealIndex]; bored {
		return nil, ErrHoleAlreadyBored
	}
	bored := len(entry.Data)
	entry.put(sealIndex, EmptyHole, false)
	switch payMode {
	case PayModeGold:
		return s.payAndCommit(ctx, charID, state, costAt(boreGoldCost, bored), 0, 0)
	case PayModeBoreDust:
		diamond, err := s.findDiamond(ctx, charID, materialItemID, costAt(boreDiamondColor, bored))
		if err != nil {
			return nil, err
		}
		return s.payAndCommit(ctx, charID, state, 0, costAt(boreDustCost, bored), diamond.ID)
	default:
		return nil, fmt.Errorf("stoneseal: bore payMode %d không hỗ trợ", payMode)
	}
}

func (s *Service) Succinct(ctx context.Context, charID int64, equipSid, payMode int) (*Result, error) {
	if err := validate(equipSid, MinSealIndex); err != nil {
		return nil, err
	}
	defer s.lockCharacter(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry := state.entry(equipSid)
	level := entry.Lvl
	if level >= MaxSealLevel {
		return nil, ErrMaxSealLevel
	}
	entry.Lvl++
	switch payMode {
	case PayModeGold:
		return s.payAndCommit(ctx, charID, state, costAt(succinctGoldCost, level), 0, 0)
	case PayModeSuccDust:
		return s.payAndCommit(ctx, charID, state, 0, costAt(succinctDustCost, level), 0)
	default:
		return nil, fmt.Errorf("stoneseal: succinct payMode %d không hỗ trợ", payMode)
	}
}

func (s *Service) payAndCommit(ctx context.Context, charID int64, state *State, gold, dust int, diamondID int64) (*Result, error) {
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.Gold < int64(gold) {
		return nil, ErrInsufficientGold
	}
	if char.StoneSealPoint < dust {
		return nil, ErrInsufficientDust
	}
	ledger := s.items.OpenLedger(charID)
	if diamondID > 0 {
		if err := ledger.Take(ctx, diamondID, 1); err != nil {
			return nil, fmt.Errorf("stoneseal: consume diamond: %w", err)
		}
	}
	char.Gold -= int64(gold)
	char.StoneSealPoint -= dust
	if err := s.charRepo.Update(ctx, char); err != nil {
		s.undo(ctx, charID, ledger)
		return &Result{Ledger: ledger}, fmt.Errorf("stoneseal: pay: %w", err)
	}
	result, err := s.commit(ctx, charID, state, ledger)
	if err != nil {
		char.Gold += int64(gold)
		char.StoneSealPoint += dust
		if refundErr := s.charRepo.Update(ctx, char); refundErr != nil {
			err = fmt.Errorf("%w; refund: %w", err, refundErr)
		}
	}
	return result, err
}

func (s *Service) loadChar(ctx context.Context, charID int64) (*domainchar.Character, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("stoneseal: load character: %w", err)
	}
	if char == nil {
		return nil, ErrCharacterMissing
	}
	return char, nil
}

func (s *Service) findDiamond(ctx context.Context, charID, itemID int64, color int) (*domainitem.Item, error) {
	diamond, err := s.items.GetItemByID(ctx, charID, itemID)
	if err != nil || diamond == nil || diamond.SlotType != domainitem.SlotTypeBag {
		return nil, ErrItemNotFound
	}
	if diamond.TemplateID != boreDiamondTemplate || diamond.ColorCode != color {
		return nil, ErrNotDiamond
	}
	return diamond, nil
}
