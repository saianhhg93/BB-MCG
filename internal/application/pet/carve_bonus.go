// Carving (Khắc Văn) stat bonuses: every upgraded icon adds its TBL_CARVE prop and the master level adds one
// TBL_CARVE_MASTER row. They apply to duelling pets only, as stated by the panel rules.
package pet

import (
	"context"
	"math"
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

func (s *Service) carveBonuses(ctx context.Context, charID int64) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s.statFeatureRepo == nil || s.gameDataManager == nil {
		return bonuses
	}
	states, err := s.statFeatureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return bonuses
	}
	for _, st := range states {
		if st == nil || st.FeatureKey != domainfeature.FeaturePetPVE {
			continue
		}
		state := decodePPVEState(st.State)
		for _, raw := range normalizePPVEParts(state.P) {
			part, _ := raw.(map[string]interface{})
			for icon := 0; icon < ppveIconCount; icon++ {
				if tpl := s.gameDataManager.GetCarve(ppveAnyInt(part[strconv.Itoa(icon)])); tpl != nil {
					addCarveProp(&bonuses, int(tpl.P), tpl.Pv)
				}
			}
		}
		if master := s.gameDataManager.GetCarveMaster(state.MasterLevel); master != nil {
			addCarveProp(&bonuses, int(master.P1), master.Pv1)
			addCarveProp(&bonuses, int(master.P2), master.Pv2)
			addCarveProp(&bonuses, int(master.P3), master.Pv3)
			addCarveProp(&bonuses, int(master.P4), master.Pv4)
			addCarveProp(&bonuses, int(master.P5), master.Pv5)
		}
	}
	return bonuses
}

func addCarveProp(bonuses *domainpet.EquipmentStatBonuses, prop int, value float64) {
	switch prop {
	case 1, 2, 4, 5, 6, 7, 11:
		bonuses.AddFlat(prop, int(math.Round(value)))
	default:
		bonuses.AddFeatureFloat(prop, value)
	}
}
