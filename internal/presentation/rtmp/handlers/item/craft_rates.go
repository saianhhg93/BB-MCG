// Open-sourced by BaoLT

// Quality rates of the "Trang bị" tab: from material levels, or from the recipe plans of the template.
package item

import (
	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func selectCraftResultTier(plans []interface {
	GetRate() float64
	GetTier() int
}, roll float64) (int, bool, bool) {
	hasPlans := len(plans) > 0

	if !hasPlans {
		return 0, true, false
	}

	previewRates, ok := craftPreviewRatesFromPlanAdapters(plans)
	if !ok {
		return 0, false, true
	}

	previewIndex, success, _ := selectCraftPreviewIndexWithFailure(previewRates, roll)
	if !success {
		return 0, false, true
	}

	return craftResultColorCodeFromPreviewIndex(previewIndex), true, true
}

type recipePlanRollAdapter struct {
	rate float64
	tier int
}

type craftPreviewRates [4]int

func (p recipePlanRollAdapter) GetRate() float64 {
	return p.rate
}

func (p recipePlanRollAdapter) GetTier() int {
	return p.tier
}

func recipePlansForRoll(plans []*gamedatamodels.RecipePlanTemplate) []interface {
	GetRate() float64
	GetTier() int
} {
	adapted := make([]interface {
		GetRate() float64
		GetTier() int
	}, 0, len(plans))
	for _, plan := range plans {
		if plan == nil {
			continue
		}
		adapted = append(adapted, recipePlanRollAdapter{
			rate: plan.Rate,
			tier: int(plan.St),
		})
	}
	return adapted
}

func craftPreviewRatesForMaterialLevelWithOrange(level int, lv5OrangeRate int) (craftPreviewRates, bool) {
	if lv5OrangeRate < 0 {
		lv5OrangeRate = 0
	}
	if lv5OrangeRate > 100 {
		lv5OrangeRate = 100
	}
	switch level {
	case 2:
		return craftPreviewRates{100, 0, 0, 0}, true
	case 3:
		return craftPreviewRates{0, 100, 0, 0}, true
	case 4:
		return craftPreviewRates{0, 0, 100, 0}, true
	case 5:
		return craftPreviewRates{0, 0, 100 - lv5OrangeRate, lv5OrangeRate}, true
	case 6:
		return craftPreviewRates{0, 0, 0, 100}, true
	default:
		return craftPreviewRates{}, false
	}
}

func craftPreviewRatesForMaterialLevel(level int) (craftPreviewRates, bool) {
	return craftPreviewRatesForMaterialLevelWithOrange(level, 5)
}

func normalizeCraftPreviewRates(weighted craftPreviewRates, divisor int) craftPreviewRates {
	if divisor <= 0 {
		return craftPreviewRates{}
	}

	normalized := craftPreviewRates{}
	remainders := craftPreviewRates{}
	total := 0
	for idx, rate := range weighted {
		normalized[idx] = rate / divisor
		remainders[idx] = rate % divisor
		total += normalized[idx]
	}

	for total < 100 {
		bestIdx := -1
		bestRemainder := -1
		bestWeight := -1
		for idx, remainder := range remainders {
			if remainder < 0 {
				continue
			}
			if remainder > bestRemainder || (remainder == bestRemainder && weighted[idx] > bestWeight) {
				bestIdx = idx
				bestRemainder = remainder
				bestWeight = weighted[idx]
			}
		}
		if bestIdx < 0 || bestRemainder <= 0 {
			break
		}
		normalized[bestIdx]++
		remainders[bestIdx] = -1
		total++
	}

	return normalized
}

func craftPreviewRatesToDTO(rates craftPreviewRates) map[string]interface{} {
	return map[string]interface{}{
		"makePer1": rates[0],
		"makePer2": rates[1],
		"makePer3": rates[2],
		"makePer4": rates[3],
	}
}

func craftPreviewRatesFromPlanAdapters(plans []interface {
	GetRate() float64
	GetTier() int
}) (craftPreviewRates, bool) {
	rates := craftPreviewRates{}
	hasRates := false

	for _, plan := range plans {
		resultColorCode := normalizeCraftPlanResultColorCode(plan.GetTier())
		previewIndex := craftPreviewIndexFromResultColorCode(resultColorCode)
		if previewIndex <= 0 {
			continue
		}

		rate := int(plan.GetRate())
		if rate <= 0 {
			continue
		}

		rates[previewIndex-1] += rate
		hasRates = true
	}

	return rates, hasRates
}

func craftPreviewRatesFromRecipePlans(plans []*gamedatamodels.RecipePlanTemplate) (craftPreviewRates, bool) {
	rates := craftPreviewRates{}
	hasRates := false

	for _, plan := range plans {
		if plan == nil {
			continue
		}

		resultColorCode := normalizeCraftPlanResultColorCode(int(plan.St))
		previewIndex := craftPreviewIndexFromResultColorCode(resultColorCode)
		if previewIndex <= 0 {
			continue
		}

		rate := int(plan.Rate)
		if rate <= 0 {
			continue
		}

		rates[previewIndex-1] += rate
		hasRates = true
	}

	return rates, hasRates
}

func craftPreviewIndexFromResultColorCode(colorCode int) int {
	colorCode = domainitem.NormalizeEquipmentColorCode(colorCode)
	if colorCode < 2 || colorCode > 5 {
		return 0
	}

	return colorCode - 1
}

func craftResultColorCodeFromPreviewIndex(index int) int {
	if index < 1 || index > 4 {
		return 0
	}

	return index + 1
}

func normalizeCraftPlanResultColorCode(tier int) int {
	if tier >= 2 && tier <= 5 {
		return tier
	}
	if tier == 1 {
		return 2
	}

	return 0
}
