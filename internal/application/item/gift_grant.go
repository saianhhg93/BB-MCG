// Bag capacity check, multi-stack reward granting, rollback, and table-29 item type resolution for giftcodes.
package item

import (
	"context"
	"fmt"
	"math"
	"strings"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type BagRewardSpec struct {
	TemplateID int
	ItemType   domainitem.ItemType
	Count      int
	IsBound    bool
	ColorCode  int
}

type GrantedStack struct {
	Item          *domainitem.Item
	AddedQty      int
	Created       bool
	PreviousStack int
}

func (s *Service) EnsureBagCapacityForRewards(ctx context.Context, charID int64, specs []BagRewardSpec) error {
	if len(specs) == 0 {
		return nil
	}
	converted := make([]bagRewardSpec, 0, len(specs))
	for _, sp := range specs {
		converted = append(converted, bagRewardSpec{
			TemplateID: sp.TemplateID,
			ItemType:   sp.ItemType,
			Count:      sp.Count,
			IsBound:    sp.IsBound,
			ColorCode:  sp.ColorCode,
		})
	}
	return s.ensureBagCapacityForRewards(ctx, charID, converted)
}

func (s *Service) ResolveTable29ItemType(templateID int) (domainitem.ItemType, bool) {
	if s == nil || s.gameDataRec == nil {
		return 0, false
	}
	tpl := s.gameDataRec.GetItem(templateID)
	if tpl == nil {
		return 0, false
	}
	kind := max(0, int(math.Trunc(tpl.Kind)))
	itemSubType := max(0, int(math.Trunc(tpl.Type)))
	switch {
	case kind == 6:
		return domainitem.ItemTypeMaterial, true
	case kind == 3 || itemSubType == 508 || itemSubType == 509:
		return domainitem.ItemTypeQuest, true
	default:
		return domainitem.ItemTypeConsumable, true
	}
}

func (s *Service) GrantRewardItemStacks(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, count int, isBound bool) ([]GrantedStack, error) {
	if count <= 0 {
		return nil, nil
	}
	colorCode := s.resolveItemColorCode(templateID, itemType, 0)
	maxStack := s.rewardMaxStack(templateID, itemType)
	if maxStack <= 0 {
		maxStack = 1
	}

	remaining := count
	var granted []GrantedStack

	if maxStack > 1 {
		inventory, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
		if err != nil {
			return granted, err
		}
		for _, it := range inventory {
			if remaining <= 0 {
				break
			}
			if it.TemplateID != templateID || it.ItemType != itemType || it.StackCount >= maxStack || it.IsBound != isBound || it.ColorCode != colorCode {
				continue
			}
			space := maxStack - it.StackCount
			addQty := remaining
			if addQty > space {
				addQty = space
			}
			prev := it.StackCount
			it.StackCount += addQty
			if err := s.itemRepo.UpdateStack(ctx, it.ID, it.StackCount); err != nil {
				it.StackCount = prev
				return granted, err
			}
			granted = append(granted, GrantedStack{
				Item:          it.Clone(),
				AddedQty:      addQty,
				Created:       false,
				PreviousStack: prev,
			})
			remaining -= addQty
		}
	}

	maxBag := s.getMaxSlots(ctx, charID, domainitem.SlotTypeBag)
	for remaining > 0 {
		addQty := remaining
		if addQty > maxStack {
			addQty = maxStack
		}
		var created *domainitem.Item
		var createErr error
		for attempt := 0; attempt < 3; attempt++ {
			emptySlot, err := s.itemRepo.FindFirstEmptySlot(ctx, charID, domainitem.SlotTypeBag, maxBag)
			if err != nil {
				return granted, err
			}
			it := domainitem.NewItem(charID, templateID, itemType, domainitem.SlotTypeBag, emptySlot)
			it.StackCount = addQty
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
				if strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "duplicate key") {
					continue
				}
				createErr = err
				break
			}
			created = it
			createErr = nil
			break
		}
		if createErr != nil {
			return granted, createErr
		}
		if created == nil {
			return granted, pkgerrors.ErrInventoryFull
		}
		granted = append(granted, GrantedStack{
			Item:     created.Clone(),
			AddedQty: addQty,
			Created:  true,
		})
		remaining -= addQty
	}

	return granted, nil
}

func (s *Service) NotifyItemCollected(ctx context.Context, charID int64, templateID, count int) {
	if s == nil || s.questService == nil || count <= 0 {
		return
	}
	_, _ = s.questService.OnItemCollected(ctx, charID, templateID, count)
}

func (s *Service) RollbackGrantedStacks(ctx context.Context, charID int64, stacks []GrantedStack) error {
	var firstErr error
	for i := len(stacks) - 1; i >= 0; i-- {
		st := stacks[i]
		if st.Item == nil || st.Item.ID <= 0 {
			continue
		}
		if st.Created {
			if err := s.itemRepo.Delete(ctx, st.Item.ID); err != nil {
				if s.logger != nil {
					s.logger.Error("RollbackGrantedStacks: failed to delete created item",
						zap.Int64("character_id", charID),
						zap.Int64("item_id", st.Item.ID),
						zap.Error(err))
				}
				if firstErr == nil {
					firstErr = fmt.Errorf("delete item %d: %w", st.Item.ID, err)
				}
			}
			continue
		}
		if err := s.itemRepo.UpdateStack(ctx, st.Item.ID, st.PreviousStack); err != nil {
			if s.logger != nil {
				s.logger.Error("RollbackGrantedStacks: failed to restore stack count",
					zap.Int64("character_id", charID),
					zap.Int64("item_id", st.Item.ID),
					zap.Int("previous_stack", st.PreviousStack),
					zap.Error(err))
			}
			if firstErr == nil {
				firstErr = fmt.Errorf("restore item %d stack to %d: %w", st.Item.ID, st.PreviousStack, err)
			}
		}
	}
	return firstErr
}
