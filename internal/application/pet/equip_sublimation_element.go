// Aggregates sublimation element damage bonus/reduction percentages from equipped pet gear.
package pet

import (
	"context"

	domainelement "mcgame-server/internal/domain/element"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
)

func (s *Service) AggregatePetSublimationElementMods(ctx context.Context, p *domainpet.Pet) ([7]float64, [7]float64) {
	var bonus [7]float64
	var reduce [7]float64
	if s == nil || s.itemRepo == nil || s.gameDataManager == nil || p == nil {
		return bonus, reduce
	}
	nowMs := s.now().UnixMilli()
	for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
		itemID := p.EquipmentItemID(slot)
		if itemID <= 0 {
			continue
		}
		eq, err := s.itemRepo.FindByID(ctx, itemID)
		if err != nil || eq == nil || eq.SlotType != domainitem.SlotTypePetEquipped || domainitem.IsExpiredAt(eq, nowMs) {
			continue
		}
		flagMap := parsePetFlagMap(eq.Properties["flag"])
		subID := petEquipPropInt(flagMap, "sublimeId")
		if subID <= 0 {
			continue
		}
		elem := domainelement.NormalizeClientElementID(petEquipPropInt(flagMap, "sublimeElement"))
		if elem <= 0 {
			continue
		}
		tier := s.gameDataManager.GetSublimationPet(subID)
		if tier == nil || tier.ElementNum <= 0 {
			continue
		}
		pos := 0
		if tpl := s.gameDataManager.GetEquipment(eq.TemplateID); tpl != nil {
			pos = int(tpl.Position)
		}
		if isPetAttackEquipPos(pos) {
			bonus[elem] += tier.ElementNum
		} else {
			reduce[elem] += tier.ElementNum
		}
	}
	return bonus, reduce
}
