// Bank and temporary bag operations: sorting bank slots, moving items between bag and bank, and claiming temp bag items.
package item

import (
	"context"
	"errors"
	"sort"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
)

type MoveItemResult struct {
	Item   *item.Item
	OldSID int
	NewSID int
}

func (s *Service) SortBank(ctx context.Context, charID int64) ([]*item.Item, error) {
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, item.SlotTypeBank)
	if err != nil {
		return nil, err
	}

	items, err = s.mergeBagSortItems(ctx, items)
	if err != nil {
		return nil, err
	}

	const tempOffset = 10000
	for _, it := range items {
		newTempIndex := it.SlotIndex + tempOffset
		if err := s.itemRepo.MoveItem(ctx, it.ID, item.SlotTypeBank, newTempIndex); err != nil {
			return nil, err
		}
		it.SlotIndex = newTempIndex
	}

	for i, it := range items {
		if err := s.itemRepo.MoveItem(ctx, it.ID, item.SlotTypeBank, i); err != nil {
			return nil, err
		}
		it.SlotIndex = i
	}

	return items, nil
}

func (s *Service) MoveBetweenBagAndBank(ctx context.Context, charID int64, fromSID int, targetType int) (*MoveItemResult, error) {
	srcType, srcIndex := item.ParseSID(fromSID)
	srcItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, srcType)
	if err != nil {
		return nil, err
	}
	var target *item.Item
	for _, it := range srcItems {
		if it != nil && it.SlotIndex == srcIndex {
			target = it
			break
		}
	}
	if target == nil {
		return nil, errors.New("source item not found")
	}

	destSlotType := item.SlotType(targetType)
	if targetType != int(item.SlotTypeBank) {
		destSlotType = s.defaultBagSlotTypeForItem(target.ItemType)
	}
	if srcType == item.SlotTypeBank && targetType == int(item.SlotTypeBank) {
		destSlotType = s.defaultBagSlotTypeForItem(target.ItemType)
	}

	destMaxSlots := item.DefaultBagSlots
	switch destSlotType {
	case item.SlotTypeBank:
		destMaxSlots = item.DefaultBankSlots
		if char, err := s.loadChar(ctx, charID); err == nil && char != nil && char.BankSlots > 0 {
			destMaxSlots = char.BankSlots
		}
	case item.SlotTypeQuestBag:
		destMaxSlots = item.DefaultQuestBagSlots
	case item.SlotTypePetItemBag:
		destMaxSlots = item.DefaultPetItemBagSlots
	default:
		if char, err := s.loadChar(ctx, charID); err == nil && char != nil && char.BagSlots > 0 {
			destMaxSlots = char.BagSlots
		}
	}

	destItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, destSlotType)
	if err != nil {
		return nil, err
	}
	freeIdx, ok := firstFreeSlotIndex(destItems, destMaxSlots)
	if !ok {
		return nil, errors.New("destination inventory full")
	}

	oldSID := target.CalculateSID()
	if err := s.itemRepo.MoveItem(ctx, target.ID, destSlotType, freeIdx); err != nil {
		return nil, err
	}
	target.MoveTo(destSlotType, freeIdx)
	return &MoveItemResult{
		Item:   target,
		OldSID: oldSID,
		NewSID: target.CalculateSID(),
	}, nil
}

func (s *Service) MoveTempItemToBag(ctx context.Context, charID int64, tempSlotIndex int) (*MoveItemResult, error) {
	tempItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, item.SlotTypeTempBag)
	if err != nil {
		return nil, err
	}
	var target *item.Item
	for _, it := range tempItems {
		if it != nil && it.SlotIndex == tempSlotIndex {
			target = it
			break
		}
	}
	if target == nil {
		return nil, errors.New("temp bag item not found")
	}

	destSlotType := s.defaultBagSlotTypeForItem(target.ItemType)
	maxSlots := s.bagMaxSlots(ctx, charID, destSlotType)
	destItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, destSlotType)
	if err != nil {
		return nil, err
	}
	freeIdx, ok := firstFreeSlotIndex(destItems, maxSlots)
	if !ok {
		return nil, errors.New("bag full")
	}

	oldSID := target.CalculateSID()
	if err := s.itemRepo.MoveItem(ctx, target.ID, destSlotType, freeIdx); err != nil {
		return nil, err
	}
	target.MoveTo(destSlotType, freeIdx)
	return &MoveItemResult{
		Item:   target,
		OldSID: oldSID,
		NewSID: target.CalculateSID(),
	}, nil
}

func (s *Service) MoveAllTempItemsToBag(ctx context.Context, charID int64) ([]*MoveItemResult, error) {
	tempItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, item.SlotTypeTempBag)
	if err != nil {
		return nil, err
	}
	normal := make([]*item.Item, 0, len(tempItems))
	for _, it := range tempItems {
		if it != nil && it.SlotIndex < 100 {
			normal = append(normal, it)
		}
	}
	sort.Slice(normal, func(i, j int) bool {
		return normal[i].SlotIndex < normal[j].SlotIndex
	})

	moved := make([]*MoveItemResult, 0, len(normal))
	for _, it := range normal {
		res, moveErr := s.MoveTempItemToBag(ctx, charID, it.SlotIndex)
		if moveErr != nil {
			if len(moved) > 0 {
				return moved, nil
			}
			return nil, moveErr
		}
		moved = append(moved, res)
	}
	return moved, nil
}

func (s *Service) defaultBagSlotTypeForItem(t item.ItemType) item.SlotType {
	if t == item.ItemTypeQuest {
		return item.SlotTypeQuestBag
	}
	return item.SlotTypeBag
}

func (s *Service) bagMaxSlots(ctx context.Context, charID int64, st item.SlotType) int {
	switch st {
	case item.SlotTypeQuestBag:
		return item.DefaultQuestBagSlots
	case item.SlotTypePetItemBag:
		return item.DefaultPetItemBagSlots
	default:
		if char, err := s.loadChar(ctx, charID); err == nil && char != nil && char.BagSlots > 0 {
			return char.BagSlots
		}
		return item.DefaultBagSlots
	}
}

func (s *Service) loadChar(ctx context.Context, charID int64) (*character.Character, error) {
	if s.charRepo == nil {
		return nil, nil
	}
	return s.charRepo.FindByID(ctx, charID)
}

func firstFreeSlotIndex(items []*item.Item, maxSlots int) (int, bool) {
	used := make(map[int]struct{}, len(items))
	for _, it := range items {
		if it != nil {
			used[it.SlotIndex] = struct{}{}
		}
	}
	for i := 0; i < maxSlots; i++ {
		if _, exists := used[i]; !exists {
			return i, true
		}
	}
	return -1, false
}

func (s *Service) UpdateItemProperties(ctx context.Context, it *item.Item, props map[string]interface{}) error {
	if it == nil {
		return nil
	}
	if it.Properties == nil {
		it.Properties = make(map[string]interface{})
	}
	for k, v := range props {
		it.Properties[k] = v
	}
	return s.itemRepo.Update(ctx, it)
}
