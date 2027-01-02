// Equipment Sublimation (flag.sublimeId) and QiLing/ChongZhu (flag2) character stat aggregation.
package item

import (
	"encoding/json"
	"math"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

func isAttackEquipPosition(pos int) bool {
	switch pos {
	case 3, 6, 7, 8, 9, 11, 50, 51, 52, 56:
		return true
	default:
		return false
	}
}

func (s *Service) aggregateAdvancedEquipStats(eq *domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	if eq == nil || bonuses == nil || len(eq.Properties) == 0 || s.gameDataRec == nil {
		return
	}

	if rawFlag, ok := eq.Properties["flag"].(string); ok && strings.Contains(rawFlag, "sublimeId") {
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(rawFlag), &parsed); err == nil {
			if subID := equipPropertyInt(parsed, "sublimeId"); subID > 0 {
				if sub := s.gameDataRec.GetSublimation(subID); sub != nil {
					pos := 0
					if tpl := s.GetEquipmentTemplate(eq.TemplateID); tpl != nil {
						pos = int(tpl.Position)
					}
					if isAttackEquipPosition(pos) {
						addSublimationPropBonus(bonuses, int(sub.Prop1), sub.PropNum1)
						addSublimationPropBonus(bonuses, int(sub.Prop2), sub.PropNum2)
					} else {
						addSublimationPropBonus(bonuses, int(sub.Prop3), sub.PropNum3)
						addSublimationPropBonus(bonuses, int(sub.Prop4), sub.PropNum4)
					}
				}
			}
		}
	}

	if rawFlag2, ok := eq.Properties["flag2"].(string); ok && strings.Contains(rawFlag2, "t") {
		var slots map[string]map[string]interface{}
		if err := json.Unmarshal([]byte(rawFlag2), &slots); err == nil {
			for _, slot := range slots {
				if slot == nil {
					continue
				}
				propID := equipPropertyInt(slot, "t")
				val, hasV := floatFromAny(slot["v"])
				if propID <= 0 || !hasV || val == 0 {
					continue
				}
				statProp := character.NormalizeCharacterPropType(propID)
				if statProp == 0 {
					continue
				}
				if propID == 8 || propID == 9 {
					whole := math.Trunc(val)
					bonuses.AddFlat(statProp, int(whole))
					bonuses.AddFinal(propID, val-whole)
					continue
				}
				if propID == 13 {
					bonuses.AddFinal(propID, val)
					continue
				}
				if character.UsesFloatBonus(statProp) {
					switch propID {
					case 59, 60, 62, 63:
						bonuses.AddFloat(statProp, val*100.0)
					default:
						bonuses.AddFloat(statProp, val)
					}
					continue
				}
				bonuses.AddFlatFloat(statProp, val)
			}
		}
	}
}

func addSublimationPropBonus(bonuses *character.EquipmentStatBonuses, rawProp int, value float64) {
	if bonuses == nil || rawProp <= 0 || value == 0 {
		return
	}
	statProp := character.EquipmentPropToStat(rawProp)
	if statProp == 0 {
		return
	}
	if character.EquipmentPropUsesPercent(rawProp) {
		bonuses.AddPercentFloat(statProp, value)
		return
	}
	if character.UsesFloatBonus(statProp) {
		bonuses.AddFloat(statProp, value)
		return
	}
	bonuses.AddFlatFloat(statProp, value)
}

func floatFromAny(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}
