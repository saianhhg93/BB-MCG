// Pet equipment stat bonuses, computed the way the client equipment tooltip shows them: main stats scale with the
// item star, and bind stats are a percentage of the main stat that only counts once the item is bound.
package pet

import (
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

var petEquipmentStarMultipliers = [...]float64{1, 1.1, 1.21, 1.33, 1.46, 1.61, 1.77, 1.94, 2.14, 2.36, 2.6}

func petEquipmentStarMultiplier(stars int) float64 {
	return petEquipmentStarMultipliers[min(max(stars, 0), len(petEquipmentStarMultipliers)-1)]
}

func addPetEquipmentItemBonuses(bonuses *domainpet.EquipmentStatBonuses, item *domainitem.Item, template *models.EquiptTemplateTemplate) {
	if bonuses == nil || item == nil || template == nil {
		return
	}

	starMul := petEquipmentStarMultiplier(item.StarLevel)
	for _, key := range petEquStatKeys {
		propID, value, _ := petEquStoredStat(item, template, key)
		if key == "propNum1" || key == "propNum2" {
			addPetEquipmentPropBonus(bonuses, propID, value)
			continue
		}
		mainValue := int(float64(value)*starMul + 1e-9)
		addPetEquipmentPropBonus(bonuses, propID, mainValue)
		if bind := petEquipmentItemPropValue(item.Properties, petEquBindKeys[key]); item.IsBound && bind > 0 {
			addPetEquipmentPropBonus(bonuses, propID, mainValue*bind/100)
		}
	}
}

var petEquBindKeys = map[string]string{"mainPropNum1": "bindMainPropNum1", "mainPropNum2": "bindMainPropNum2"}

func addPetEquipmentPropBonus(bonuses *domainpet.EquipmentStatBonuses, rawProp, value int) {
	if bonuses == nil || rawProp <= 0 || value == 0 {
		return
	}

	if statProp, ok := petEquipmentPercentPropToStat(rawProp); ok {
		bonuses.AddPercent(statProp, value)
		return
	}

	if statProp, ok := petEquipmentFloatPropToStat(rawProp); ok {
		bonuses.AddFloat(statProp, float64(value))
		return
	}

	bonuses.AddFlat(rawProp, value)
}

func petEquipmentPercentPropToStat(rawProp int) (int, bool) {
	switch rawProp {
	case 24:
		return 1, true
	case 25:
		return 2, true
	default:
		return 0, false
	}
}

func petEquipmentFloatPropToStat(rawProp int) (int, bool) {
	switch rawProp {
	case 14, 26, 27, 28, 29, 30, 31, 32:
		return rawProp, true
	default:
		return 0, false
	}
}

func petEquipmentItemPropValue(props map[string]interface{}, key string) int {
	if props == nil {
		return 0
	}
	value, ok := props[key]
	if !ok {
		return 0
	}
	switch typed := value.(type) {
	case int:
		return typed
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case float32:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, ok := parsePetSkillRequirementPart(typed)
		if !ok {
			return 0
		}
		return parsed
	default:
		return 0
	}
}
