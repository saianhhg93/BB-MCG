// Pet equipment application logic validates pet gear rules, keeps stable pet equip slot groups, and syncs stat bonuses.
package pet

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type PetEquipMove struct {
	ItemID  int64
	FromSID int
	ToSID   int
}

type PetEquipOnResult struct {
	Pet       *domainpet.Pet
	Slot      int
	OldItemID int64
	NewItemID int64
	Moves     []PetEquipMove
}

type PetEquipOffResult struct {
	Pet    *domainpet.Pet
	Slot   int
	ItemID int64
	Move   PetEquipMove
}

func (s *Service) EquipPetItem(ctx context.Context, charID int64, petID int64, itemID int64) (*PetEquipOnResult, error) {
	if s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}

	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}

	item, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil || item.CharacterID != charID {
		return nil, pkgerrors.ErrItemNotOwned
	}
	if !item.IsEquipment() || item.SlotType != domainitem.SlotTypeBag {
		return nil, pkgerrors.ErrCannotEquip
	}
	if domainitem.IsExpiredAt(item, s.now().UnixMilli()) {
		return nil, newPetOperationError("Trang bị đã hết hạn!", pkgerrors.ErrItemExpired)
	}

	template := s.gameDataManager.GetEquipment(item.TemplateID)
	if err := petEquipRejection(p, template, s.petSkillClassID(p)); err != nil {
		return nil, err
	}

	slot := petEquipmentSlotFromTemplate(template)
	if slot == 0 {
		return nil, pkgerrors.ErrCannotEquip
	}

	group, groupAssigned, err := s.resolvePetEquipmentGroup(ctx, p)
	if err != nil {
		return nil, err
	}

	targetSlotIndex := petEquipmentInventorySlot(group, slot)
	targetSID := petEquipmentSID(targetSlotIndex)
	moveResult := &PetEquipOnResult{
		Pet:       p,
		Slot:      slot,
		NewItemID: item.ID,
		Moves: []PetEquipMove{
			{
				ItemID:  item.ID,
				FromSID: item.CalculateSID(),
				ToSID:   targetSID,
			},
		},
	}

	var displaced *domainitem.Item
	oldItemID := p.EquipmentItemID(slot)
	if oldItemID > 0 {
		moveResult.OldItemID = oldItemID
		displaced, err = s.itemRepo.FindByID(ctx, oldItemID)
		if err != nil && !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
			return nil, err
		}
		if displaced != nil && displaced.CharacterID == charID {
			moveResult.Moves = append(moveResult.Moves, PetEquipMove{
				ItemID:  displaced.ID,
				FromSID: displaced.CalculateSID(),
				ToSID:   item.CalculateSID(),
			})
		} else {
			displaced = nil
		}
	}

	itemSnapshot := snapshotPetEquipItem(item)
	var displacedSnapshot *petEquipItemSnapshot
	tempSlotIndex := 0
	if displaced != nil {
		snapshot := snapshotPetEquipItem(displaced)
		displacedSnapshot = &snapshot
		tempSlotIndex = -int(displaced.ID)
	}
	petSnapshot := clonePetSnapshot(p)

	if displaced != nil {
		if err := s.itemRepo.MoveItem(ctx, displaced.ID, domainitem.SlotTypeTempBag, tempSlotIndex); err != nil {
			return nil, err
		}
		displaced.MoveTo(domainitem.SlotTypeTempBag, tempSlotIndex)
	}

	if err := s.itemRepo.MoveItem(ctx, item.ID, domainitem.SlotTypePetEquipped, targetSlotIndex); err != nil {
		if displacedSnapshot != nil {
			_ = s.itemRepo.MoveItem(ctx, displacedSnapshot.ItemID, displacedSnapshot.SlotType, displacedSnapshot.SlotIndex)
			displaced.MoveTo(displacedSnapshot.SlotType, displacedSnapshot.SlotIndex)
		}
		return nil, err
	}
	item.MoveTo(domainitem.SlotTypePetEquipped, targetSlotIndex)

	if displaced != nil {
		if err := s.itemRepo.MoveItem(ctx, displaced.ID, domainitem.SlotTypeBag, itemSnapshot.SlotIndex); err != nil {
			_ = s.itemRepo.MoveItem(ctx, item.ID, itemSnapshot.SlotType, itemSnapshot.SlotIndex)
			item.MoveTo(itemSnapshot.SlotType, itemSnapshot.SlotIndex)
			_ = s.itemRepo.MoveItem(ctx, displaced.ID, displacedSnapshot.SlotType, displacedSnapshot.SlotIndex)
			displaced.MoveTo(displacedSnapshot.SlotType, displacedSnapshot.SlotIndex)
			return nil, err
		}
		displaced.MoveTo(domainitem.SlotTypeBag, itemSnapshot.SlotIndex)
	}

	p.SetEquipmentItemID(slot, item.ID)
	s.enrichPetPreservingVitals(ctx, p)

	if err := s.petRepo.Save(ctx, p); err != nil {
		if displacedSnapshot != nil {
			_ = s.itemRepo.MoveItem(ctx, displacedSnapshot.ItemID, displacedSnapshot.SlotType, displacedSnapshot.SlotIndex)
		}
		_ = s.itemRepo.MoveItem(ctx, itemSnapshot.ItemID, itemSnapshot.SlotType, itemSnapshot.SlotIndex)
		*p = *petSnapshot
		return nil, err
	}

	if groupAssigned {
		s.logger.Info("Assigned pet equipment group",
			zap.Int64("character_id", charID),
			zap.Int64("pet_id", petID),
			zap.Int("group", group))
	}

	s.logger.Info("Pet equipment equipped",
		zap.Int64("character_id", charID),
		zap.Int64("pet_id", petID),
		zap.Int64("item_id", itemID),
		zap.Int("slot", slot))

	return moveResult, nil
}

func (s *Service) UnequipPetItem(ctx context.Context, charID int64, petID int64, itemID int64) (*PetEquipOffResult, error) {
	if s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}

	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}

	slot := 0
	for candidate := 1; candidate <= domainpet.TotalPetEquipmentSlots; candidate++ {
		if p.EquipmentItemID(candidate) == itemID {
			slot = candidate
			break
		}
	}
	if slot == 0 {
		return nil, pkgerrors.ErrCannotUnequip
	}

	item, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil || item.CharacterID != charID || item.SlotType != domainitem.SlotTypePetEquipped {
		return nil, pkgerrors.ErrCannotUnequip
	}

	bagSlot, err := s.itemRepo.FindFirstEmptySlot(ctx, charID, domainitem.SlotTypeBag, s.petEquipBagLimit(ctx, charID))
	if err != nil {
		return nil, err
	}

	itemSnapshot := snapshotPetEquipItem(item)
	petSnapshot := clonePetSnapshot(p)
	move := PetEquipMove{
		ItemID:  item.ID,
		FromSID: item.CalculateSID(),
		ToSID:   2101 + bagSlot,
	}

	if err := s.itemRepo.MoveItem(ctx, item.ID, domainitem.SlotTypeBag, bagSlot); err != nil {
		return nil, err
	}
	item.MoveTo(domainitem.SlotTypeBag, bagSlot)

	p.SetEquipmentItemID(slot, 0)
	s.enrichPetPreservingVitals(ctx, p)

	if err := s.petRepo.Save(ctx, p); err != nil {
		_ = s.itemRepo.MoveItem(ctx, itemSnapshot.ItemID, itemSnapshot.SlotType, itemSnapshot.SlotIndex)
		item.MoveTo(itemSnapshot.SlotType, itemSnapshot.SlotIndex)
		*p = *petSnapshot
		return nil, err
	}

	s.logger.Info("Pet equipment unequipped",
		zap.Int64("character_id", charID),
		zap.Int64("pet_id", petID),
		zap.Int64("item_id", itemID),
		zap.Int("slot", slot))

	return &PetEquipOffResult{
		Pet:    p,
		Slot:   slot,
		ItemID: item.ID,
		Move:   move,
	}, nil
}

func (s *Service) syncPetEquipmentBonuses(ctx context.Context, p *domainpet.Pet) {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if p == nil || s == nil || s.itemRepo == nil || s.gameDataManager == nil {
		if p != nil {
			p.SetEquipmentBonuses(bonuses)
		}
		return
	}

	nowMs := s.now().UnixMilli()
	for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
		itemID := p.EquipmentItemID(slot)
		if itemID <= 0 {
			continue
		}

		item, err := s.itemRepo.FindByID(ctx, itemID)
		if err != nil || item == nil || item.CharacterID != p.CharacterID || domainitem.IsExpiredAt(item, nowMs) {
			continue
		}

		template := s.gameDataManager.GetEquipment(item.TemplateID)
		if template == nil {
			continue
		}

		addPetEquipmentItemBonuses(&bonuses, item, template)
		s.addPetSublimationBonus(&bonuses, item, template)
	}

	p.SetEquipmentBonuses(bonuses)
}

func (s *Service) movePetEquipmentToBag(ctx context.Context, p *domainpet.Pet) error {
	if p == nil || !p.HasEquippedItems() || s.itemRepo == nil {
		return nil
	}

	equippedCount := 0
	for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
		if p.EquipmentItemID(slot) > 0 {
			equippedCount++
		}
	}

	bagItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, p.CharacterID, domainitem.SlotTypeBag)
	if err != nil {
		return err
	}
	if (s.petEquipBagLimit(ctx, p.CharacterID) - len(bagItems)) < equippedCount {
		return pkgerrors.ErrInventoryFull
	}

	changed := false
	for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
		itemID := p.EquipmentItemID(slot)
		if itemID <= 0 {
			continue
		}

		item, err := s.itemRepo.FindByID(ctx, itemID)
		if err != nil {
			if pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
				p.SetEquipmentItemID(slot, 0)
				changed = true
				continue
			}
			return err
		}
		if item == nil || item.CharacterID != p.CharacterID {
			p.SetEquipmentItemID(slot, 0)
			changed = true
			continue
		}

		bagSlot, err := s.itemRepo.FindFirstEmptySlot(ctx, p.CharacterID, domainitem.SlotTypeBag, s.petEquipBagLimit(ctx, p.CharacterID))
		if err != nil {
			return err
		}
		if err := s.itemRepo.MoveItem(ctx, item.ID, domainitem.SlotTypeBag, bagSlot); err != nil {
			return err
		}
		p.SetEquipmentItemID(slot, 0)
		changed = true
	}

	if !changed {
		return nil
	}

	s.enrichPetPreservingVitals(ctx, p)

	return s.petRepo.Save(ctx, p)
}
