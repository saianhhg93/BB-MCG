package item

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type bagRewardSpec struct {
	TemplateID int
	ItemType   domainitem.ItemType
	Count      int
	IsBound    bool
	ColorCode  int
}

type bagRewardKey struct {
	TemplateID int
	ItemType   domainitem.ItemType
	IsBound    bool
	ColorCode  int
	MaxStack   int
}

func (s *Service) ensureBagCapacityForRewards(ctx context.Context, charID int64, rewards []bagRewardSpec) error {
	return s.ensureSlotCapacityForRewards(ctx, charID, domainitem.SlotTypeBag, rewards)
}

func (s *Service) ensureSlotCapacityForRewards(ctx context.Context, charID int64, slotType domainitem.SlotType, rewards []bagRewardSpec) error {
	if len(rewards) == 0 {
		return nil
	}

	inventory, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, slotType)
	if err != nil {
		return err
	}

	maxSlots := s.getMaxSlots(ctx, charID, slotType)
	remainingSlots := maxSlots - len(inventory)
	if remainingSlots < 0 {
		return pkgerrors.ErrInventoryFull
	}

	rewardCounts := make(map[bagRewardKey]int)
	for _, reward := range rewards {
		if reward.Count <= 0 {
			continue
		}
		key := s.slotRewardKey(slotType, reward)
		rewardCounts[key] += reward.Count
	}

	if len(rewardCounts) == 0 {
		return nil
	}

	existingFill := make(map[bagRewardKey]int)
	for _, inventoryItem := range inventory {
		key := s.inventorySlotRewardKey(slotType, inventoryItem)
		if _, ok := rewardCounts[key]; !ok {
			continue
		}
		if key.MaxStack <= 1 || inventoryItem.StackCount >= key.MaxStack {
			continue
		}
		existingFill[key] += key.MaxStack - inventoryItem.StackCount
	}

	newSlotsNeeded := 0
	for key, totalCount := range rewardCounts {
		fillCapacity := existingFill[key]
		if fillCapacity > totalCount {
			fillCapacity = totalCount
		}

		remainingCount := totalCount - fillCapacity
		if remainingCount <= 0 {
			continue
		}

		newSlotsNeeded += (remainingCount + key.MaxStack - 1) / key.MaxStack
		if newSlotsNeeded > remainingSlots {
			return pkgerrors.ErrInventoryFull
		}
	}

	return nil
}

func (s *Service) slotRewardKey(slotType domainitem.SlotType, reward bagRewardSpec) bagRewardKey {
	if slotType != domainitem.SlotTypeBag {
		return bagRewardKey{
			TemplateID: reward.TemplateID,
			ItemType:   reward.ItemType,
			IsBound:    reward.IsBound,
			ColorCode:  0,
			MaxStack:   s.slotMaxStack(reward.TemplateID, reward.ItemType),
		}
	}
	return s.bagRewardKey(reward)
}

func (s *Service) inventorySlotRewardKey(slotType domainitem.SlotType, inventoryItem *domainitem.Item) bagRewardKey {
	if slotType != domainitem.SlotTypeBag {
		colorCode := 0
		if inventoryItem.ColorCode != 0 {
			colorCode = inventoryItem.ColorCode
		}
		return bagRewardKey{
			TemplateID: inventoryItem.TemplateID,
			ItemType:   inventoryItem.ItemType,
			IsBound:    inventoryItem.IsBound,
			ColorCode:  colorCode,
			MaxStack:   s.slotMaxStack(inventoryItem.TemplateID, inventoryItem.ItemType),
		}
	}
	return bagRewardKey{
		TemplateID: inventoryItem.TemplateID,
		ItemType:   inventoryItem.ItemType,
		IsBound:    inventoryItem.IsBound,
		ColorCode:  s.resolveItemColorCode(inventoryItem.TemplateID, inventoryItem.ItemType, inventoryItem.ColorCode),
		MaxStack:   s.rewardMaxStack(inventoryItem.TemplateID, inventoryItem.ItemType),
	}
}

func (s *Service) slotMaxStack(templateID int, itemType domainitem.ItemType) int {
	maxStack := 1
	if s.gameDataRec != nil {
		if itemType == domainitem.ItemTypeEquipment {
			if eq := s.gameDataRec.GetEquipment(templateID); eq != nil {
				maxStack = int(eq.StackMax)
			}
		} else if tpl := s.gameDataRec.GetItem(templateID); tpl != nil {
			maxStack = int(tpl.StackMax)
		}
	}
	if maxStack <= 0 {
		return 1
	}
	return maxStack
}

func (s *Service) bagRewardKey(reward bagRewardSpec) bagRewardKey {
	colorCode := s.resolveItemColorCode(reward.TemplateID, reward.ItemType, reward.ColorCode)
	maxStack := s.rewardMaxStack(reward.TemplateID, reward.ItemType)
	if maxStack <= 0 {
		maxStack = 1
	}

	return bagRewardKey{
		TemplateID: reward.TemplateID,
		ItemType:   reward.ItemType,
		IsBound:    reward.IsBound,
		ColorCode:  colorCode,
		MaxStack:   maxStack,
	}
}

func (s *Service) rewardMaxStack(templateID int, itemType domainitem.ItemType) int {
	if s.gameDataRec == nil {
		return 1
	}

	if itemType == domainitem.ItemTypeEquipment {
		if equipTpl := s.gameDataRec.GetEquipment(templateID); equipTpl != nil {
			maxStack := int(equipTpl.StackMax)
			if equipTpl.SingleFlag > 0 || maxStack <= 0 {
				return 1
			}
			return maxStack
		}
		return 1
	}

	if itemTpl := s.gameDataRec.GetItem(templateID); itemTpl != nil {
		maxStack := int(itemTpl.StackMax)
		if itemTpl.SingleFlag > 0 || maxStack <= 0 {
			return 1
		}
		return maxStack
	}

	return 1
}

func (s *Service) EnsureBagRoom(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, count int, isBound bool) error {
	return s.ensureBagCapacityForRewards(ctx, charID, []bagRewardSpec{{TemplateID: templateID, ItemType: itemType, Count: count, IsBound: isBound}})
}

func (s *Service) EnsureSlotRoom(ctx context.Context, charID int64, slotType domainitem.SlotType, grants ...BagGrant) error {
	specs := make([]bagRewardSpec, 0, len(grants))
	for _, g := range grants {
		specs = append(specs, bagRewardSpec(g))
	}
	return s.ensureSlotCapacityForRewards(ctx, charID, slotType, specs)
}
