// Medal (Ấn Chương) login blob normalization and stat bonus aggregation for characters and fielded pets.
package statfeature

import (
	"encoding/json"

	domainchar "mcgame-server/internal/domain/character"
	domainmedal "mcgame-server/internal/domain/medal"
	domainpet "mcgame-server/internal/domain/pet"
)

func isMedalPercentBaseProp(propID int) bool {
	switch propID {
	case 1, 2, 4, 5, 6, 7, 11:
		return true
	default:
		return false
	}
}

func buildNormalizedMedalInfoJSON(state map[string]interface{}, lookup domainmedal.Lookup) (string, int) {
	st := domainmedal.StateFromMap(state)
	if lookup != nil {
		domainmedal.NormalizeState(st, lookup)
	}
	obj := map[string]interface{}{
		"medalExp":  st.Exp,
		"medalBag":  st.BagToWire(),
		"petBuff":   map[string]interface{}{"t": st.PetBuffT},
		"charBuff":  map[string]interface{}{"t": st.CharBuffT},
		"checkFlag": st.CheckFlag,
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return "{}", st.Exp
	}
	return string(b), st.Exp
}

func (s *Service) applyCharacterMedalBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for _, tid := range domainmedal.ActiveEquippedMedalIDs(state, domainmedal.CharBaseSlot, s.gameDataManager) {
		template := s.gameDataManager.GetMedal(tid)
		if template == nil {
			continue
		}
		propID := int(template.PropType)
		scaled := template.PropVal / 100.0
		if scaled == 0 || propID <= 0 {
			continue
		}
		if int(template.Preflag) == 1 && isMedalPercentBaseProp(propID) {
			applyPercentCharacterPropBonus(bonuses, propID, scaled)
			continue
		}
		if propID == 13 {
			bonuses.AddFinal(13, scaled)
			continue
		}
		applyScaledFeaturePropBonus(bonuses, propID, scaled)
	}
}

func (s *Service) applyPetMedalBonus(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for _, tid := range domainmedal.ActiveEquippedMedalIDs(state, domainmedal.PetBaseSlot, s.gameDataManager) {
		template := s.gameDataManager.GetMedal(tid)
		if template == nil {
			continue
		}
		propID := int(template.PropType)
		scaled := template.PropVal / 100.0
		if scaled == 0 || propID <= 0 {
			continue
		}
		if int(template.Preflag) == 1 && isMedalPercentBaseProp(propID) {
			bonuses.AddPercentFloat(propID, scaled)
			continue
		}
		applyNormalizedPetFeatureProp(bonuses, propID, scaled)
	}
}
