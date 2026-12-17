// Active Pet Handbook (active_pet) and Contract Pet (contract_pet) character stat bonus calculation.
package statfeature

import (
	"context"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
)

func (s *Service) applyPetRelatedFeatureBonuses(
	ctx context.Context,
	charID int64,
	bonuses *domainchar.EquipmentStatBonuses,
	featureStates map[string]map[string]interface{},
) {
	s.applyActivePetBonus(bonuses, featureStates[domainfeature.FeatureActivePet])
	s.applyContractPetBonus(ctx, charID, bonuses, featureStates[domainfeature.FeatureContractPet])
}

func (s *Service) applyActivePetBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for rawID, rawEntry := range state {
		hbID, err := strconv.Atoi(rawID)
		if err != nil || hbID <= 0 {
			continue
		}
		entry, ok := rawEntry.(map[string]interface{})
		if !ok {
			continue
		}
		actived := false
		switch v := entry["actived"].(type) {
		case bool:
			actived = v
		case int:
			actived = v != 0
		case int64:
			actived = v != 0
		case float64:
			actived = v != 0
		}
		if !actived {
			continue
		}
		tpl := s.gameDataManager.GetCreatureHandbook(hbID)
		if tpl == nil || tpl.PropType <= 0 || tpl.PropNum == 0 {
			continue
		}
		if int(tpl.PercentFlag) == 1 {
			applyPercentCharacterPropBonus(bonuses, int(tpl.PropType), tpl.PropNum)
		} else {
			applyCharacterPropBonus(bonuses, int(tpl.PropType), tpl.PropNum)
		}
	}
}

func (s *Service) applyContractPetBonus(ctx context.Context, charID int64, bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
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
			applyPercentCharacterPropBonus(bonuses, propID, pct)
		}
	}
}

func contractTrackProp(tpl *models.PetContractTemplate, slot int) (int, float64, float64) {
	if tpl == nil {
		return 0, 0, 0
	}
	switch slot {
	case 1:
		return int(tpl.Prop1), tpl.PropNum1, tpl.ExtraNum1
	case 2:
		return int(tpl.Prop2), tpl.PropNum2, tpl.ExtraNum2
	case 3:
		return int(tpl.Prop3), tpl.PropNum3, tpl.ExtraNum3
	case 4:
		return int(tpl.Prop4), tpl.PropNum4, tpl.ExtraNum4
	default:
		return 0, 0, 0
	}
}
