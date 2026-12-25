// Runes given by bag items (award type 119, the client's TBL_DECO_RUNE). The rune kind picks the bag: character runes and
// pet runes are kept apart in the client.
package rune

import "context"

func (s *Service) runeBagType(runeID int) (int, error) {
	if s.gameData == nil {
		return 0, ErrRuneNoGameData
	}
	tpl := s.gameData.GetDecoRune(runeID)
	if tpl == nil {
		return 0, ErrRuneNotInBag
	}
	if tpl.Kind == runeKindPet {
		return BagTypePet, nil
	}
	return BagTypeCha, nil
}

func (s *Service) CheckRuneRoom(ctx context.Context, charID int64, runeID int) error {
	bagType, err := s.runeBagType(runeID)
	if err != nil {
		return err
	}
	bag, err := s.GetRuneBag(ctx, charID)
	if err != nil {
		return err
	}
	target := *bagByType(&bag, bagType)
	for _, slot := range target {
		if slot.R == runeID {
			return nil
		}
	}
	if firstFreeBagPos(target) < 0 {
		return ErrBagFull
	}
	return nil
}

func (s *Service) GrantRune(ctx context.Context, charID int64, runeID, count int) (map[string]interface{}, error) {
	bagType, err := s.runeBagType(runeID)
	if err != nil {
		return nil, err
	}
	bag, err := s.AddRuneToBag(ctx, charID, bagType, runeID, count)
	if err != nil {
		return nil, err
	}
	return RuneBagToWire(bag), nil
}

func (s *Service) DecoInfo(ctx context.Context, charID int64) (map[string]interface{}, error) {
	if s.slotWriter == nil {
		return nil, ErrRuneNoSlotWriter
	}
	return s.slotWriter.DecoInfoWire(ctx, charID)
}
