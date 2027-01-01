// Equipped wing pet feather stat aggregation (even slots t2,t4,t6,t8,t10).
package statfeature

import (
	"context"
	"strconv"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
)

func (s *Service) applyCharWingPetFeatherBonuses(ctx context.Context, charID int64, bonuses *domainpet.EquipmentStatBonuses) {
	if s == nil || s.itemRepo == nil || s.gameDataManager == nil || bonuses == nil || charID <= 0 {
		return
	}
	equipped, err := s.itemRepo.FindEquipped(ctx, charID)
	if err != nil {
		return
	}
	nowMs := s.now().UnixMilli()
	for _, eq := range equipped {
		if eq == nil || eq.Properties == nil || domainitem.IsExpiredAt(eq, nowMs) {
			continue
		}
		isWing := eq.SlotIndex == 22
		if !isWing {
			if tpl := s.gameDataManager.GetEquipment(eq.TemplateID); tpl != nil && int(tpl.Kind) == 13 {
				isWing = true
			}
		}
		if !isWing {
			continue
		}
		for hole := 2; hole <= 10; hole += 2 {
			tid, _ := intValue(eq.Properties["t"+strconv.Itoa(hole)])
			if tid <= 0 {
				continue
			}
			tpl := s.gameDataManager.GetItem(tid)
			if tpl == nil {
				continue
			}
			applyFeatherStatPairToPet(bonuses, int(tpl.I1), int(tpl.N1))
			applyFeatherStatPairToPet(bonuses, int(tpl.I2), int(tpl.N2))
			applyFeatherStatPairToPet(bonuses, int(tpl.I3), int(tpl.N3))
		}
	}
}

func applyFeatherStatPairToPet(bonuses *domainpet.EquipmentStatBonuses, propID, val int) {
	if bonuses == nil || propID <= 0 || val <= 0 {
		return
	}
	switch propID {
	case 1:
		bonuses.AddFlat(4, val)
	case 2:
		bonuses.AddFlat(5, val)
	case 3:
		bonuses.AddFlat(8, val)
	case 4:
		bonuses.AddFeatureFloat(13, float64(val))
	case 5:
		bonuses.AddFlat(6, val)
		bonuses.AddFlat(7, val)
	case 6:
		bonuses.AddFeatureFloat(31, float64(val))
	case 7:
		bonuses.AddFlat(1, val)
	case 8:
		bonuses.AddFlat(2, val)
	case 9:
		bonuses.AddFlat(11, val)
	case 10:
		bonuses.AddFeatureFloat(34, float64(val))
	case 11:
		bonuses.AddFeatureFloat(52, float64(val))
	case 12:
		bonuses.AddFeatureFloat(53, float64(val))
	case 13:
		bonuses.AddFeatureFloat(54, float64(val))
	case 14:
		bonuses.AddFeatureFloat(55, float64(val))
	case 15:
		bonuses.AddFeatureFloat(56, float64(val))
	case 16:
		bonuses.AddFeatureFloat(57, float64(val))
	case 17:
		bonuses.AddFeatureFloat(18, float64(val))
	case 18:
		bonuses.AddFeatureFloat(17, float64(val))
	case 19:
		bonuses.AddFeatureFloat(20, float64(val))
	case 20:
		bonuses.AddFeatureFloat(30, float64(val))
	case 21:
		bonuses.AddFeatureFloat(19, float64(val))
	case 22:
		bonuses.AddFeatureFloat(23, float64(val))
	}
}
