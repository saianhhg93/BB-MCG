// Lookups of wings, feathers and materials. Wings come back as copies, so an operation that fails never
// leaves half of its changes on the stored item.
package wing

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) resolveWingItem(ctx context.Context, charID, wingID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	if s.itemRepo == nil || s.gameData == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	it, err := s.itemRepo.FindByID(ctx, wingID)
	if err != nil || it == nil || it.CharacterID != charID {
		return nil, nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameData.GetEquipment(it.TemplateID)
	if !isWingTpl(tpl) || (it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeEquipped) {
		return nil, nil, pkgerrors.ErrInvalidInput
	}
	return cloneWing(it), tpl, nil
}

func (s *Service) findEquippedWing(ctx context.Context, charID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	if s.itemRepo == nil || s.gameData == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	equipped, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeEquipped)
	if err != nil {
		return nil, nil, err
	}
	for _, it := range equipped {
		if it == nil {
			continue
		}
		tpl := s.gameData.GetEquipment(it.TemplateID)
		if isWingTpl(tpl) || (it.SlotIndex == wingPosition && tpl != nil && int(tpl.Position) == wingPosition) {
			return cloneWing(it), tpl, nil
		}
	}
	return nil, nil, pkgerrors.ErrItemNotFound
}

func (s *Service) resolveItemRef(ctx context.Context, charID, idx int64, fromTempBag bool) (*domainitem.Item, error) {
	if s.itemRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if fromTempBag {
		tempItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeTempBag)
		if err != nil {
			return nil, err
		}
		for _, it := range tempItems {
			if it != nil && it.SlotIndex == int(idx) {
				return it, nil
			}
		}
		for _, it := range tempItems {
			if it != nil && it.ID == idx {
				return it, nil
			}
		}
		return nil, pkgerrors.ErrItemNotFound
	}
	it, err := s.itemRepo.FindByID(ctx, idx)
	if err != nil || it == nil || it.CharacterID != charID || it.SlotType != domainitem.SlotTypeBag {
		return nil, pkgerrors.ErrItemNotFound
	}
	return it, nil
}

func (s *Service) countBagItemByTID(ctx context.Context, charID int64, tid int) int {
	if s.itemRepo == nil {
		return 0
	}
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
	if err != nil {
		return 0
	}
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	return total
}

func (s *Service) buildWingDTO(it *domainitem.Item) map[string]interface{} {
	if s.itemService == nil || it == nil {
		return map[string]interface{}{}
	}
	return s.itemService.BuildClientItemDTO(it)
}

func (s *Service) ClientDTO(it *domainitem.Item) map[string]interface{} {
	return s.buildWingDTO(it)
}
