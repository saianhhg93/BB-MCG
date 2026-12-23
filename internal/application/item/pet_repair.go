// Repair of worn pet equipment (repairPetEqu / repairPetEquAll on Flash). Price and rules are those of character gear.
package item

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) RepairPetEquipment(ctx context.Context, charID int64, p *domainpet.Pet, itemRef int64) (*RepairResult, error) {
	if s.charRepo == nil || p == nil || p.CharacterID != charID {
		return nil, pkgerrors.ErrNotFound
	}
	worn, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypePetEquipped)
	if err != nil {
		return nil, err
	}
	group, hasGroup := p.EquipmentGroup()
	var damaged []*domainitem.Item
	cost := int64(0)
	for _, it := range worn {
		if it == nil || !hasGroup || it.SlotIndex/domainpet.TotalPetEquipmentSlots != group || !it.NeedsRepair() {
			continue
		}
		if itemRef > 0 && it.ID != itemRef && int64(it.TemplateID) != itemRef {
			continue
		}
		damaged = append(damaged, it)
		cost += s.repairCost(it)
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.Money < cost {
		return nil, pkgerrors.ErrInsufficientFunds
	}
	if cost == 0 {
		return &RepairResult{NewMoney: char.Money}, nil
	}
	char.Money -= cost
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	for _, it := range damaged {
		it.Repair()
		if err := s.itemRepo.Update(ctx, it); err != nil {
			return nil, err
		}
	}
	return &RepairResult{Cost: cost, NewMoney: char.Money}, nil
}
