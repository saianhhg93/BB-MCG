// Stats of the Mệnh Hồn gems inlaid in a pet: every gem adds its TBL_PET_SOUL prop_type / prop_val. HP, MP, attack,
// defence and speed are flat points, the other properties are percent points; Hỗn Độn (61) is stored in hundredths
// and Bính Chướng (70) is the debuff resistance the pet panel numbers 58.
package pet

import (
	"math"

	domainpet "mcgame-server/internal/domain/pet"
)

const (
	soulPropResiDefy      = 61
	soulPropDebuffResist  = 70
	panelPropDebuffResist = 58
)

func (s *Service) petSoulBonuses(p *domainpet.Pet) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s.gameDataManager == nil || p == nil || p.SoulInfo == nil {
		return bonuses
	}
	slots, ok := p.SoulInfo["data"].(map[string]interface{})
	if !ok {
		return bonuses
	}
	for _, raw := range slots {
		slot, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		template := s.gameDataManager.GetPetSoul(contractInt(slot["sid"]))
		if template == nil {
			continue
		}
		addSoulBonus(&bonuses, int(template.PropType), template.PropVal)
	}
	return bonuses
}

func addSoulBonus(bonuses *domainpet.EquipmentStatBonuses, propID int, value float64) {
	switch propID {
	case 1, 2, 4, 5, 6, 7, 11:
		bonuses.AddFlat(propID, int(math.Round(value)))
	case soulPropResiDefy:
		bonuses.AddFeatureFloat(propID, value/100)
	case soulPropDebuffResist:
		bonuses.AddFeatureFloat(panelPropDebuffResist, value)
	default:
		bonuses.AddFeatureFloat(propID, value)
	}
}
