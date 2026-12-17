// Monster Heart (Ma Vật Tâm) character stat bonus calculation for socketed hearts and activated combinations.
package statfeature

import (
	"math"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
)

func applyScaledFeaturePropBonus(bonuses *domainchar.EquipmentStatBonuses, propID int, value float64) {
	if bonuses == nil || propID <= 0 || value == 0 {
		return
	}
	if propID == 13 {
		bonuses.AddFinal(13, value)
		return
	}
	statProp := domainchar.NormalizeCharacterPropType(propID)
	if statProp == 0 {
		return
	}
	if domainchar.UsesFloatBonus(statProp) {
		bonuses.AddFloat(statProp, value)
		return
	}
	bonuses.AddFlat(statProp, int(math.Round(value)))
}

func scaleMonsterHeartRaw(propID int, raw float64) float64 {
	switch propID {
	case 59, 60, 62, 63, 71:
		return raw / 100.0
	default:
		return raw / 10000.0
	}
}

func (s *Service) applyMonsterHeartBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}

	data := stateValueAsMap(state, "data")
	if len(data) == 0 {
		return
	}
	hadActHole := stateValueAsMap(data, "hadActHole")
	hadActCombine := stateValueAsMap(data, "hadActCombine")
	heartBoxLev := stateValueAsMap(data, "heartBoxLev")

	for box := 1; box <= 5; box++ {
		boxKey := strconv.Itoa(box)
		boxLev := 1
		if v, ok := intValue(heartBoxLev[boxKey]); ok {
			if v > boxLev {
				boxLev = v
			}
			if boxLev > 6 {
				boxLev = 6
			}
		}

		boxMult := 1.0
		if contain := s.gameDataManager.GetCreaturehContain(box*10 + boxLev); contain != nil && contain.Num > 0 {
			boxMult = contain.Num / 10000.0
		}

		holesMap := stateValueAsMap(hadActHole, boxKey)
		for _, rawHeartID := range holesMap {
			heartID, ok := intValue(rawHeartID)
			if !ok || heartID <= 0 {
				continue
			}
			tpl := s.gameDataManager.GetCreaturehHeart(heartID)
			if tpl == nil {
				continue
			}
			propID := int(tpl.PropType)
			scaled := scaleMonsterHeartRaw(propID, tpl.Propnum*boxMult)
			applyScaledFeaturePropBonus(bonuses, propID, scaled)
		}

		combineMap := stateValueAsMap(hadActCombine, boxKey)
		for rawBaseID, rawEntry := range combineMap {
			baseID, err := strconv.Atoi(rawBaseID)
			if err != nil || baseID <= 0 {
				continue
			}
			entry, ok := rawEntry.(map[string]interface{})
			if !ok {
				continue
			}
			color, _ := intValue(entry["color"])
			talent, okTalent := intValue(entry["talent"])
			talentMult := 1.0
			if okTalent && talent > 0 {
				talentMult = float64(talent) / 10000.0
			}
			comb := s.gameDataManager.GetCreaturehCombine(baseID*10 + color)
			if comb == nil {
				continue
			}
			pairs := [3]struct {
				pt float64
				pn float64
			}{
				{comb.PropType1, comb.PNum1},
				{comb.PropType2, comb.PNum2},
				{comb.PropType3, comb.PNum3},
			}
			for _, p := range pairs {
				pt := int(p.pt)
				if pt <= 0 || p.pn <= 0 {
					continue
				}
				rawVal := math.Ceil(talentMult * boxMult * p.pn)
				scaled := scaleMonsterHeartRaw(pt, rawVal)
				applyScaledFeaturePropBonus(bonuses, pt, scaled)
			}
		}
	}
}
