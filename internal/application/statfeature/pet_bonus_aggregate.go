// Character-scoped pet stat feature aggregation: pet_talent, pet_stone_inlay, active_pet (with full-series bonuses), contract_pet, and Hồn Khí bonuses for the fielded pet.
package statfeature

import (
	"context"
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

type petSeriesPropBonus struct {
	propType    int
	propNum     float64
	percentFlag int
}

var petHandbookSeriesProps = map[int][]petSeriesPropBonus{
	1: {{propType: 5, propNum: 480}, {propType: 13, propNum: 1}, {propType: 11, propNum: 240}},
	2: {{propType: 13, propNum: 1}, {propType: 4, propNum: 600}, {propType: 11, propNum: 240}},
	3: {{propType: 32, propNum: 1}, {propType: 5, propNum: 480}, {propType: 1, propNum: 2400}},
	4: {{propType: 11, propNum: 240}, {propType: 1, propNum: 2400}, {propType: 58, propNum: 1}},
	5: {{propType: 58, propNum: 1}, {propType: 1, propNum: 2400}, {propType: 11, propNum: 240}},
	6: {{propType: 58, propNum: 1}, {propType: 32, propNum: 1}, {propType: 1, propNum: 2400}},
	7: {{propType: 13, propNum: 2}, {propType: 5, propNum: 480}, {propType: 4, propNum: 600}},
	8: {{propType: 32, propNum: 2}, {propType: 5, propNum: 480}, {propType: 4, propNum: 600}},
}

func (s *Service) AggregateCharacterPetBonuses(ctx context.Context, charID int64, p *domainpet.Pet) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 {
		return bonuses
	}

	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return bonuses
	}
	featureStates := buildCharacterStateMap(states)

	s.applyCharPetTalentBonuses(&bonuses, featureStates[domainfeature.FeaturePetTalent])
	s.applyCharPetStoneInlayBonuses(&bonuses, p, featureStates[domainfeature.FeaturePetStoneInlay])
	s.applyCharActivePetHandbookBonuses(&bonuses, featureStates[domainfeature.FeatureActivePet])
	s.applyCharContractPetBonuses(ctx, charID, p, &bonuses, featureStates[domainfeature.FeatureContractPet])
	if isFieldedPet(p) {
		s.applyDecoPetBonus(&bonuses, featureStates[domainfeature.FeatureDecoHole])
		s.applyPetMedalBonus(&bonuses, featureStates[domainfeature.FeatureMedal])
	}
	s.applyCharWingPetFeatherBonuses(ctx, charID, &bonuses)

	return bonuses
}

func petTalentPowerRate(totalPower int) float64 {
	switch {
	case totalPower >= 850:
		return 10
	case totalPower >= 700:
		return 8
	case totalPower >= 400:
		return 6
	case totalPower >= 200:
		return 4
	case totalPower >= 100:
		return 2
	default:
		return 0
	}
}

func (s *Service) applyCharPetTalentBonuses(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}

	rawTotals := make(map[int]float64)
	addFromMap := func(m map[string]interface{}) int {
		power := 0
		for _, rawTID := range m {
			tid, ok := intValue(rawTID)
			if !ok || tid <= 0 {
				continue
			}
			tpl := s.gameDataManager.GetPetTalent(tid)
			if tpl == nil {
				continue
			}
			power += int(tpl.P)
			propType := int(tpl.PropType)
			if propType > 0 && tpl.PropVal != 0 {
				rawTotals[propType] += tpl.PropVal
			}
		}
		return power
	}

	addFromMap(stateValueAsMap(state, "tal"))
	totalPower := addFromMap(stateValueAsMap(state, "inTal"))
	rate := petTalentPowerRate(totalPower)
	mult := 1.0 + rate/100.0

	for propType, rawSum := range rawTotals {
		finalVal := (rawSum / 100.0) * mult
		applyNormalizedPetFeatureProp(bonuses, propType, finalVal)
	}
}

func (s *Service) applyCharPetStoneInlayBonuses(bonuses *domainpet.EquipmentStatBonuses, p *domainpet.Pet, state map[string]interface{}) {
	p.SetStoneSkills(nil)
	if bonuses == nil || p == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	skillCounts := map[int]int{}
	for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
		equID := p.EquipmentItemID(slot)
		if equID <= 0 {
			continue
		}
		equKey := strconv.FormatInt(equID, 10)
		inlaySlots := stateValueAsMap(state, equKey)
		for stoneSlot, rawStone := range inlaySlots {
			stoneID, skillID := petStoneInlayEntry(rawStone)
			if stoneID <= 0 {
				continue
			}
			if stoneSlot == petStoneEnergySlot && skillID > 0 {
				skillCounts[skillID]++
			}
			tpl := s.gameDataManager.GetPetStone(stoneID)
			if tpl == nil || tpl.PropType <= 0 || tpl.PropNum == 0 {
				continue
			}
			applyNormalizedPetFeatureProp(bonuses, int(tpl.PropType), tpl.PropNum)
		}
	}
	s.applyPetStoneSkills(bonuses, p, skillCounts)
}

func (s *Service) applyCharActivePetHandbookBonuses(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	activatedIDs := make(map[int]bool, len(state))
	for rawID, rawEntry := range state {
		hbID, err := strconv.Atoi(rawID)
		if err != nil || hbID <= 0 {
			continue
		}
		entry, ok := rawEntry.(map[string]interface{})
		if !ok {
			continue
		}
		if !isTruthyFlag(entry["actived"]) {
			continue
		}
		activatedIDs[hbID] = true
		tpl := s.gameDataManager.GetCreatureHandbook(hbID)
		if tpl == nil || tpl.PropType <= 0 || tpl.PropNum == 0 {
			continue
		}
		if int(tpl.PercentFlag) == 1 {
			bonuses.AddPercentFloat(int(tpl.PropType), tpl.PropNum)
		} else {
			applyNormalizedPetFeatureProp(bonuses, int(tpl.PropType), tpl.PropNum)
		}
	}

	seriesTotal := make(map[int]int)
	seriesActive := make(map[int]int)
	for _, tpl := range s.gameDataManager.GetAllCreatureHandbooks() {
		if tpl == nil {
			continue
		}
		classID := int(tpl.ClassID)
		if classID < 1 || classID > 8 {
			continue
		}
		seriesTotal[classID]++
		if activatedIDs[int(tpl.ID)] {
			seriesActive[classID]++
		}
	}

	for seriesID, total := range seriesTotal {
		if total <= 0 || seriesActive[seriesID] < total {
			continue
		}
		for _, bonus := range petHandbookSeriesProps[seriesID] {
			if bonus.percentFlag == 1 {
				bonuses.AddPercentFloat(bonus.propType, bonus.propNum)
			} else {
				applyNormalizedPetFeatureProp(bonuses, bonus.propType, bonus.propNum)
			}
		}
	}
}

func (s *Service) applyCharContractPetBonuses(ctx context.Context, charID int64, p *domainpet.Pet, bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || p == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	if !isPetEvolved(p) {
		return
	}

	classID := 0
	if s.charRepo != nil && ctx != nil {
		if char, err := s.charRepo.FindByID(ctx, charID); err == nil && char != nil {
			classID = char.ClassID
		}
	}

	tracks := [4]string{"hp", "speed", "physics", "magic"}
	for idx, key := range tracks {
		lvl, ok := intValue(state[key])
		if !ok || lvl <= 0 {
			continue
		}
		if lvl > 50 {
			lvl = 50
		}
		tpl := s.gameDataManager.GetPetContract(lvl)
		if tpl == nil {
			continue
		}
		propID, propNum, extraNum := contractTrackProp(tpl, idx+1)
		if propID <= 0 {
			continue
		}
		pct := propNum
		if classID == 5 {
			pct += extraNum
		}
		if pct > 0 {
			bonuses.AddPercentFloat(propID, pct)
		}
	}
}

func isPetEvolved(p *domainpet.Pet) bool {
	if p == nil {
		return false
	}
	if p.EvolutionLv > 0 {
		return true
	}
	if p.Property != nil {
		if envoMap, ok := p.Property["envoInfo"].(map[string]interface{}); ok {
			if envo, okEnvo := intValue(envoMap["envo"]); okEnvo && envo > 0 {
				return true
			}
		}
	}
	return false
}

func isTruthyFlag(raw interface{}) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	default:
		return false
	}
}

func applyNormalizedPetFeatureProp(bonuses *domainpet.EquipmentStatBonuses, propID int, value float64) {
	if bonuses == nil || propID <= 0 || value == 0 {
		return
	}
	switch propID {
	case 1, 2, 4, 5, 6, 7, 11:
		bonuses.AddFlatFloat(propID, value)
	default:
		bonuses.AddFeatureFloat(propID, value)
	}
}
