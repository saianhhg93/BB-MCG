// Open-sourced by BaoLT

// Level (1 to 6) of a crafting material and what it means for the piece that is made from it.
package item

import (
	"strconv"
	"strings"

	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func craftEquipmentLevel(equipTemplate *gamedatamodels.EquiptTemplateTemplate) int {
	if equipTemplate == nil {
		return 0
	}

	if level := int(equipTemplate.ReqLevel); level > 0 {
		return level
	}

	if level := int(equipTemplate.ItemLevel); level > 0 {
		return level
	}

	return 0
}

func defaultCraftPreviewTier(equipTemplate *gamedatamodels.EquiptTemplateTemplate) int {
	if equipTemplate == nil {
		return 1
	}

	tier := domainitem.NormalizeEquipmentColorCode(int(equipTemplate.ColorCode))
	if tier > 0 {
		return tier
	}

	tier = domainitem.NormalizeEquipmentColorCode(int(equipTemplate.Color))
	if tier > 0 {
		return tier
	}

	return 1
}

func craftDisplayInt(value interface{}) int {
	switch typed := value.(type) {
	case nil:
		return 0
	case int:
		return typed
	case int8:
		return int(typed)
	case int16:
		return int(typed)
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case float32:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err != nil {
			return 0
		}
		return parsed
	default:
		return 0
	}
}

func craftMaterialTier(it *domainitem.Item) int {
	if it == nil {
		return 0
	}

	tier := domainitem.NormalizeEquipmentColorCode(it.ColorCode)
	if tier > 0 {
		return tier
	}

	if it.Properties == nil {
		return 0
	}

	tier = domainitem.NormalizeEquipmentColorCode(craftDisplayInt(it.Properties["color"]))
	if tier > 0 {
		return tier
	}

	quality := craftDisplayInt(it.Properties["q"])
	if quality <= 0 {
		quality = craftDisplayInt(it.Properties["quality"])
	}

	return domainitem.EquipmentColorCodeFromQuality(quality)
}

func craftMaterialLevel(gameData interface {
	GetItem(id int) *gamedatamodels.ItemTemplateTemplate
}, it *domainitem.Item) int {
	if it == nil {
		return 0
	}

	if it.Properties != nil {
		if level := craftDisplayInt(it.Properties["level"]); level > 0 {
			return level
		}
		if level := craftDisplayInt(it.Properties["itemLevel"]); level > 0 {
			return level
		}
	}

	if gameData != nil {
		template := gameData.GetItem(it.TemplateID)
		if template != nil {
			if level := int(template.Level); level > 0 {
				return level
			}

			if level := int(template.ItemLevel); level > 0 {
				return level
			}

			if level := craftMaterialLevelFromColorCode(int(template.ColorCode)); level > 0 {
				return level
			}

			if level := craftMaterialLevelFromColorCode(int(template.Color)); level > 0 {
				return level
			}
		}
	}

	if level := craftMaterialLevelFromColorCode(it.ColorCode); level > 0 {
		return level
	}

	if it.Properties != nil {
		if level := craftMaterialLevelFromColorCode(craftDisplayInt(it.Properties["color"])); level > 0 {
			return level
		}
		if level := craftMaterialLevelFromColorCode(craftDisplayInt(it.Properties["colorCode"])); level > 0 {
			return level
		}
	}

	return 0
}

func craftMaterialLevelFromColorCode(colorCode int) int {
	colorCode = domainitem.NormalizeEquipmentColorCode(colorCode)
	if colorCode <= 0 {
		return 0
	}

	return colorCode + 1
}

func resolveCustomCraftPreviewRatesWithOrange(gameData interface {
	GetItem(id int) *gamedatamodels.ItemTemplateTemplate
}, selections []craftMaterialSelection, equipTemplate *gamedatamodels.EquiptTemplateTemplate, lv5OrangeRate int) (craftPreviewRates, bool, bool) {
	if len(selections) == 0 {
		return craftPreviewRates{}, false, false
	}

	equipmentLevel := craftEquipmentLevel(equipTemplate)
	lowestLevel := 0
	for _, selection := range selections {
		level := craftMaterialLevel(gameData, selection.item)
		_, ok := craftPreviewRatesForMaterialLevelWithOrange(level, lv5OrangeRate)
		if !ok {
			return craftPreviewRates{}, false, false
		}
		if level >= 6 && equipmentLevel > 0 && equipmentLevel <= 60 {
			return craftPreviewRates{}, false, true
		}
		if lowestLevel == 0 || level < lowestLevel {
			lowestLevel = level
		}
	}

	if lowestLevel == 0 {
		return craftPreviewRates{}, false, false
	}

	rates, ok := craftPreviewRatesForMaterialLevelWithOrange(lowestLevel, lv5OrangeRate)
	if !ok {
		return craftPreviewRates{}, false, false
	}

	return rates, true, false
}

func resolveCustomCraftPreviewRates(gameData interface {
	GetItem(id int) *gamedatamodels.ItemTemplateTemplate
}, selections []craftMaterialSelection, equipTemplate *gamedatamodels.EquiptTemplateTemplate) (craftPreviewRates, bool, bool) {
	return resolveCustomCraftPreviewRatesWithOrange(gameData, selections, equipTemplate, 5)
}

func fallbackCraftTier(selections []craftMaterialSelection, equipTemplate *gamedatamodels.EquiptTemplateTemplate) int {
	if len(selections) == 0 {
		return defaultCraftPreviewTier(equipTemplate)
	}

	materialTier := 0
	for _, selection := range selections {
		tier := craftMaterialTier(selection.item)
		if tier <= 0 {
			return defaultCraftPreviewTier(equipTemplate)
		}
		if materialTier == 0 || tier < materialTier {
			materialTier = tier
		}
	}

	if materialTier > 0 {
		return materialTier
	}

	return defaultCraftPreviewTier(equipTemplate)
}
