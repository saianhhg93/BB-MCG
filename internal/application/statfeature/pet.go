// Open-sourced by BaoLT

// Pet stat feature aggregation applies equipped talent and stone state to the pet stat sheet.
package statfeature

import (
	"context"
	"math"
	"strconv"
	"time"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

func (s *Service) AggregatePetBonuses(ctx context.Context, petID int64) (domainpet.EquipmentStatBonuses, domainpet.SkillStatBonuses) {
	equipmentBonuses := domainpet.NewEquipmentStatBonuses()
	skillBonuses := domainpet.NewSkillStatBonuses()

	if s == nil || s.repo == nil || s.gameDataManager == nil {
		return equipmentBonuses, skillBonuses
	}

	featureStates, err := s.loadPetState(ctx, petID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to aggregate pet stat feature bonuses",
				zap.Int64("pet_id", petID),
				zap.Error(err))
		}
		return equipmentBonuses, skillBonuses
	}

	s.applyPetTalentBonuses(&skillBonuses, featureStates[domainfeature.FeaturePetTalent])
	s.applyPetStoneBonuses(&skillBonuses, featureStates[domainfeature.FeaturePetStone])

	return equipmentBonuses, skillBonuses
}

func (s *Service) AggregatePetPRSBonuses(ctx context.Context, charID int64) domainpet.EquipmentStatBonuses {
	bonuses := domainpet.NewEquipmentStatBonuses()
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 {
		return bonuses
	}
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to load character PRS state for pet bonuses",
				zap.Int64("character_id", charID),
				zap.Error(err))
		}
		return bonuses
	}
	var prsState map[string]interface{}
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeaturePRS {
			prsState = st.State
			break
		}
	}
	if len(prsState) == 0 {
		return bonuses
	}

	tid := 0
	if v, ok := intValue(prsState["tid"]); ok && v > 0 {
		tid = v
	} else if str, ok := stringValue(prsState["tid"]); ok {
		if parsed, err := strconv.Atoi(str); err == nil && parsed > 0 {
			tid = parsed
		}
	}
	if tid > 0 {
		if curTree := s.gameDataManager.GetPrsTree(tid); curTree != nil {
			curLevel := int(curTree.Level)
			for _, tpl := range s.gameDataManager.GetAllPrsTrees() {
				if tpl == nil || int(tpl.Level) > curLevel {
					continue
				}
				applyPRSPetTemplate(
					&bonuses,
					[8]float64{tpl.PT1, tpl.PT2, tpl.PT3, tpl.PT4, tpl.PT5, tpl.PT6, tpl.PT7, tpl.PT8},
					[8]float64{tpl.PN1, tpl.PN2, tpl.PN3, tpl.PN4, tpl.PN5, tpl.PN6, tpl.PN7, tpl.PN8},
				)
			}
		}
	}

	seenShows := make(map[int]struct{})
	applyShowID := func(showID int) {
		if showID <= 0 {
			return
		}
		if _, dup := seenShows[showID]; dup {
			return
		}
		seenShows[showID] = struct{}{}
		tpl := s.gameDataManager.GetPrsShow(showID)
		if tpl == nil {
			return
		}
		applyPRSPetTemplate(
			&bonuses,
			[8]float64{tpl.PT1, tpl.PT2, tpl.PT3, tpl.PT4, tpl.PT5, tpl.PT6, tpl.PT7, tpl.PT8},
			[8]float64{tpl.PN1, tpl.PN2, tpl.PN3, tpl.PN4, tpl.PN5, tpl.PN6, tpl.PN7, tpl.PN8},
		)
	}

	for _, rawShowID := range stateValueAsMap(prsState, "actArr") {
		if showID, ok := intValue(rawShowID); ok {
			applyShowID(showID)
		}
	}

	nowMs := time.Now().UnixMilli()
	for rawKey, rawExp := range stateValueAsMap(prsState, "actLimitObj") {
		showID, err := strconv.Atoi(rawKey)
		if err != nil || showID <= 0 {
			continue
		}
		expMs, ok := floatValue(rawExp)
		if !ok || int64(expMs) <= nowMs {
			continue
		}
		applyShowID(showID)
	}

	return bonuses
}

func applyPRSPetTemplate(bonuses *domainpet.EquipmentStatBonuses, propTypes [8]float64, propNums [8]float64) {
	for i := 0; i < 8; i++ {
		propID := int(propTypes[i])
		if propID <= 0 || propNums[i] == 0 {
			continue
		}
		applyPRSPetPropBonus(bonuses, propID, propNums[i])
	}
}

func applyPRSPetPropBonus(bonuses *domainpet.EquipmentStatBonuses, propID int, value float64) {
	switch propID {
	case 1, 2, 4, 5, 6, 7, 8, 9, 11, 12, 13, 34:
		bonuses.AddFlat(propID, int(math.Round(value)))
	case 14:
		bonuses.AddFloat(14, value)
	case 31:
		bonuses.AddFloat(27, value)
	case 59:
		bonuses.AddFlat(15, int(math.Round(value)))
	case 60:
		bonuses.AddFlat(16, int(math.Round(value)))
	case 61:
		bonuses.AddFloat(29, value)
	case 62:
		bonuses.AddFloat(30, value)
	case 63:
		bonuses.AddFloat(31, value)
	}
}

func (s *Service) applyPetTalentBonuses(bonuses *domainpet.SkillStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for _, id := range extractEquippedTemplateIDs(state) {
		template := s.gameDataManager.GetPetTalent(id)
		if template == nil {
			continue
		}
		applyPetSkillBonus(bonuses, int(template.PropType), template.PropVal)
	}
}

func (s *Service) applyPetStoneBonuses(bonuses *domainpet.SkillStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	for _, id := range extractEquippedTemplateIDs(state) {
		template := s.gameDataManager.GetPetStone(id)
		if template == nil {
			continue
		}
		applyPetSkillBonus(bonuses, int(template.PropType), template.PropNum)
	}
}

func extractEquippedTemplateIDs(state map[string]interface{}) []int {
	if len(state) == 0 {
		return nil
	}

	dedup := make(map[int]struct{})
	addID := func(id int) {
		if id > 0 {
			dedup[id] = struct{}{}
		}
	}

	wanted := map[string]struct{}{
		"id":          {},
		"tid":         {},
		"templateId":  {},
		"template_id": {},
		"stoneId":     {},
		"stone_id":    {},
		"talentId":    {},
		"talent_id":   {},
	}

	for _, key := range []string{"slots", "pan", "equipped", "selected"} {
		for _, id := range collectNamedIDs(state[key], wanted) {
			addID(id)
		}
		for _, id := range collectMapValueIDs(state[key]) {
			addID(id)
		}
	}

	for _, key := range []string{"ids", "stoneIds", "stone_ids", "talentIds", "talent_ids"} {
		for _, id := range collectNamedIDs(map[string]interface{}{key: state[key]}, map[string]struct{}{key: struct{}{}}) {
			addID(id)
		}
	}

	for _, key := range []string{"id", "tid", "templateId", "template_id"} {
		if id, ok := intValue(state[key]); ok {
			addID(id)
		}
	}

	result := make([]int, 0, len(dedup))
	for id := range dedup {
		result = append(result, id)
	}

	return result
}

func applyPetSkillBonus(bonuses *domainpet.SkillStatBonuses, propID int, rawValue float64) {
	if bonuses == nil || propID <= 0 || rawValue == 0 {
		return
	}

	value := normalizeRawPropValue(propID, rawValue)
	switch propID {
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 25, 34:
		bonuses.AddDirect(propID, value)
	}
}
