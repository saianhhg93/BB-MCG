// Open-sourced by BaoLT

// Slot-targeted item creation helpers keep replacement flows aligned with the client slot contract.
package item

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) AddItemWithBindAndColorAtSlot(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, stackCount int, isBound bool, colorCode int, slotType domainitem.SlotType, slotIndex int) (*domainitem.Item, error) {
	colorCode = s.resolveItemColorCode(templateID, itemType, colorCode)

	existing, err := s.itemRepo.FindBySlot(ctx, charID, slotType, slotIndex)
	if err != nil && !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, pkgerrors.ErrSlotOccupied
	}

	it := domainitem.NewItem(charID, templateID, itemType, slotType, slotIndex)
	it.StackCount = stackCount
	it.IsBound = isBound
	it.ColorCode = colorCode

	if itemType == domainitem.ItemTypeEquipment && s.gameDataRec != nil {
		if equipTpl := s.gameDataRec.GetEquipment(templateID); equipTpl != nil {
			s.populateEquipmentProperties(it, equipTpl)
		}
	} else if s.gameDataRec != nil {
		s.populateItemProperties(it, s.gameDataRec.GetItem(templateID))
	}

	if err := s.itemRepo.Create(ctx, it); err != nil {
		return nil, err
	}

	if s.questService != nil {
		_, _ = s.questService.OnItemCollected(ctx, charID, templateID, stackCount)
	}

	return it, nil
}

func (s *Service) RestoreConsumedStack(ctx context.Context, charID int64, snapshot *domainitem.Item, count int, wasDeleted bool) error {
	if s == nil || s.itemRepo == nil || count <= 0 || snapshot == nil {
		return nil
	}
	if !wasDeleted && snapshot.ID > 0 {
		existing, err := s.itemRepo.FindByID(ctx, snapshot.ID)
		if err == nil && existing != nil && existing.CharacterID == charID {
			existing.StackCount += count
			return s.itemRepo.Update(ctx, existing)
		}
	}
	_, err := s.AddItemWithBindAndColorAtSlot(ctx, charID, snapshot.TemplateID, snapshot.ItemType, count, snapshot.IsBound, snapshot.ColorCode, snapshot.SlotType, snapshot.SlotIndex)
	if pkgerrors.Is(err, pkgerrors.ErrSlotOccupied) {
		_, err = s.AddItemWithBindAndColor(ctx, charID, snapshot.TemplateID, snapshot.ItemType, count, snapshot.IsBound, snapshot.ColorCode)
	}
	return err
}
