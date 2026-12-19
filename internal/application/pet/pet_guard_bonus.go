// Pet Guard (Chiến Thú Hộ Vệ) stat bonus computation matching Flash PetGuardPanel/PetGuardInSidePanel formulas.
package pet

import (
	"context"
	"math"
	"strconv"

	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
)

var (
	petGuardGrowRateNum    = [5]float64{1.1, 1.3, 1.6, 2.0, 2.5}
	petGuardInnerPerColor  = [5]float64{0.0016, 0.08, 0.4, 2.0, 10.0}
	petGuardOuterFormBonus = map[int]float64{1: 0, 2: 3, 3: 8, 4: 15, 5: 25}
)

func colorByGrowRate(growRate float64) int {
	for i, threshold := range petGuardGrowRateNum {
		if growRate <= threshold {
			return i
		}
	}
	return 4
}

func (s *Service) computePetGuardBonusesForPet(ctx context.Context, target *domainpet.Pet) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s == nil || target == nil || target.ID <= 0 || target.CharacterID <= 0 || s.charRepo == nil || s.gameDataManager == nil {
		return bonuses
	}
	char, err := s.charRepo.FindByID(ctx, target.CharacterID)
	if err != nil || char == nil || char.PetGuardData == nil {
		return bonuses
	}
	var allPets []*domainpet.Pet
	if s.petRepo != nil {
		allPets, _ = s.petRepo.FindByCharacterID(ctx, target.CharacterID)
	}
	return computePetGuardBonuses(s, char, target, allPets)
}

func computePetGuardBonuses(s *Service, char *character.Character, targetPet *domainpet.Pet, allPets []*domainpet.Pet) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s == nil || char == nil || targetPet == nil || s.gameDataManager == nil {
		return bonuses
	}

	state := normalizePetGuardState(char.PetGuardData)
	matchedSlot := -1
	for sid := 0; sid <= 4; sid++ {
		if state.PetData[strconv.Itoa(sid)] == targetPet.ID {
			matchedSlot = sid
			break
		}
	}
	if matchedSlot < 0 {
		return bonuses
	}

	petByID := make(map[int64]*domainpet.Pet, len(allPets)+1)
	for _, candidate := range allPets {
		if candidate != nil {
			petByID[candidate.ID] = candidate
		}
	}
	petByID[targetPet.ID] = targetPet

	innerBonus := func(sid int) float64 {
		total := 0.0
		for j := 1; j <= 5; j++ {
			id := state.PetData[strconv.Itoa(sid*10+j)]
			if id <= 0 {
				continue
			}
			p := petByID[id]
			if p == nil {
				continue
			}
			color := colorByGrowRate(p.GrowRate)
			total += petGuardInnerPerColor[color]
		}
		return total
	}

	warPetPer := func(sid int) float64 {
		id := state.PetData[strconv.Itoa(sid)]
		if id <= 0 {
			return 0
		}
		p := petByID[id]
		if p == nil {
			return 0
		}
		return float64(colorByGrowRate(p.GrowRate) + 1)
	}

	applyGrid := func(sid int, includeOuter bool) {
		lev := state.LvData[strconv.Itoa(sid)]
		if lev <= 0 {
			lev = 1
		}
		row := s.gameDataManager.FindPetGuardByLevSid(lev, sid)
		if row == nil {
			return
		}
		mult := 1.0 + innerBonus(sid)/100.0
		if includeOuter {
			formPer := petGuardOuterFormBonus[state.LvData["0"]]
			mult *= 1.0 + formPer/100.0
			mult *= 1.0 + warPetPer(sid)/100.0
		}
		props := [4]int{int(row.Prop1), int(row.Prop2), int(row.Prop3), int(row.Prop4)}
		vals := [4]float64{row.PropVal1, row.PropVal2, row.PropVal3, row.PropVal4}
		for i := 0; i < 4; i++ {
			if props[i] <= 0 || vals[i] == 0 {
				continue
			}
			applyPetGuardPropBonus(&bonuses, props[i], (vals[i]/10000.0)*mult)
		}
	}

	if matchedSlot == 0 {
		for sid := 1; sid <= 4; sid++ {
			applyGrid(sid, true)
		}
		return bonuses
	}

	applyGrid(matchedSlot, false)
	return bonuses
}

func applyPetGuardPropBonus(bonuses *domainpet.EquipmentStatBonuses, propID int, value float64) {
	if bonuses == nil || propID <= 0 || value == 0 {
		return
	}
	switch propID {
	case 1, 2, 4, 5, 6, 7, 11:
		bonuses.AddFlat(propID, int(math.Round(value)))
	case 59, 60, 62, 63, 71:
		bonuses.AddFeatureFloat(propID, value*100.0)
	case 13, 14, 31, 61, 72:
		bonuses.AddFeatureFloat(propID, value)
	}
}
