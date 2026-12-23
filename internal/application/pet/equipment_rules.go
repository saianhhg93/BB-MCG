// Pet equipment rules: which pet may wear an item, and the inventory group (8 slots each) backing a pet's gear.
// Groups are derived from the items actually worn, so a pet that takes everything off frees its group.
package pet

import (
	"context"
	"fmt"
	"slices"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	petEquipmentPositionStart = 50
	petEquipmentPositionEnd   = 57
)

func (s *Service) IsPetEquipmentItem(it *domainitem.Item) bool {
	return s != nil && s.gameDataManager != nil && it != nil && it.IsEquipment() &&
		isPetEquipmentTemplate(s.gameDataManager.GetEquipment(it.TemplateID))
}

func petEquipRejection(p *domainpet.Pet, template *models.EquiptTemplateTemplate, petClassID int) error {
	if p == nil || !isPetEquipmentTemplate(template) {
		return newPetOperationError("Đây không phải trang bị pet!", pkgerrors.ErrCannotEquip)
	}
	if reqLevel := int(template.ReqLevel); reqLevel > 0 && p.Level < reqLevel {
		return newPetOperationError(fmt.Sprintf("Pet cần đạt cấp %d để mặc trang bị này!", reqLevel), pkgerrors.ErrCannotEquip)
	}
	if classes := template.ParsePipeDelimitedInts(template.ReqClass); len(classes) > 0 && !slices.Contains(classes, petClassID) {
		return newPetOperationError("Trang bị không phù hợp với hệ của pet!", pkgerrors.ErrCannotEquip)
	}
	if templates := template.ParsePipeDelimitedInts(template.ReqClassID); len(templates) > 0 && !slices.Contains(templates, p.TemplateID) {
		return newPetOperationError("Trang bị này dành riêng cho loại pet khác!", pkgerrors.ErrCannotEquip)
	}
	return nil
}

func (s *Service) resolvePetEquipmentGroup(ctx context.Context, p *domainpet.Pet) (int, bool, error) {
	if p == nil {
		return 0, false, pkgerrors.ErrNotFound
	}
	current, hasGroup := p.EquipmentGroup()
	if inferred, ok := s.inferPetEquipmentGroup(ctx, p); ok {
		p.SetEquipmentGroup(inferred)
		return inferred, !hasGroup || current != inferred, nil
	}

	used, err := s.usedPetEquipmentGroups(ctx, p)
	if err != nil {
		return 0, false, err
	}
	if hasGroup && !used[current] {
		return current, false, nil
	}
	for group := 0; group < domainpet.MaxPetEquipmentGroups; group++ {
		if !used[group] {
			p.SetEquipmentGroup(group)
			return group, true, nil
		}
	}
	return 0, false, newPetOperationError(
		fmt.Sprintf("Chỉ có thể mặc trang bị cho tối đa %d pet!", domainpet.MaxPetEquipmentGroups), pkgerrors.ErrInventoryFull)
}

func (s *Service) usedPetEquipmentGroups(ctx context.Context, p *domainpet.Pet) (map[int]bool, error) {
	worn, err := s.itemRepo.FindByCharacterAndSlotType(ctx, p.CharacterID, domainitem.SlotTypePetEquipped)
	if err != nil {
		return nil, err
	}
	used := make(map[int]bool, len(worn))
	for _, it := range worn {
		if it != nil && it.SlotIndex >= 0 {
			used[it.SlotIndex/domainpet.TotalPetEquipmentSlots] = true
		}
	}
	return used, nil
}

func isPetEquipmentTemplate(template *models.EquiptTemplateTemplate) bool {
	if template == nil {
		return false
	}
	position := int(template.Position)
	return int(template.Kind) == 9 && position >= petEquipmentPositionStart && position <= petEquipmentPositionEnd
}

func petEquipmentSlotFromTemplate(template *models.EquiptTemplateTemplate) int {
	if template == nil {
		return 0
	}
	position := int(template.Position)
	if position < petEquipmentPositionStart || position > petEquipmentPositionEnd {
		return 0
	}
	return position - petEquipmentPositionStart + 1
}

func petEquipmentInventorySlot(group int, slot int) int {
	return (group * domainpet.TotalPetEquipmentSlots) + (slot - 1)
}

func petEquipmentSID(slotIndex int) int {
	return 1001 + slotIndex
}

func (s *Service) inferPetEquipmentGroup(ctx context.Context, p *domainpet.Pet) (int, bool) {
	if p == nil || s == nil || s.itemRepo == nil {
		return 0, false
	}

	for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
		itemID := p.EquipmentItemID(slot)
		if itemID <= 0 {
			continue
		}

		item, err := s.itemRepo.FindByID(ctx, itemID)
		if err != nil || item == nil || item.SlotType != domainitem.SlotTypePetEquipped || item.SlotIndex < 0 {
			continue
		}

		group := item.SlotIndex / domainpet.TotalPetEquipmentSlots
		if group >= 0 && group < domainpet.MaxPetEquipmentGroups {
			return group, true
		}
	}

	return 0, false
}

func (s *Service) petEquipBagLimit(ctx context.Context, charID int64) int {
	if s.charRepo != nil {
		if char, err := s.charRepo.FindByID(ctx, charID); err == nil && char != nil && char.BagSlotNum > 0 {
			return char.MaxBagSlots()
		}
	}
	return domainitem.DefaultBagSlots
}

type petEquipItemSnapshot struct {
	ItemID    int64
	SlotType  domainitem.SlotType
	SlotIndex int
}

func snapshotPetEquipItem(item *domainitem.Item) petEquipItemSnapshot {
	return petEquipItemSnapshot{
		ItemID:    item.ID,
		SlotType:  item.SlotType,
		SlotIndex: item.SlotIndex,
	}
}
