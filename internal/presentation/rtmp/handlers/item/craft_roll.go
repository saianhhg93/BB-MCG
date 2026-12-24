// Open-sourced by BaoLT

// Rolls of the "Trang bị" tab: which quality bucket is hit and which prefix the piece gets inside it.
package item

func selectCraftPreviewIndex(rates craftPreviewRates, roll float64) int {
	if roll < 0 {
		roll = 0
	}
	if roll >= 1 {
		roll = 0.999999999999
	}

	position := roll * 100
	for idx, rate := range rates {
		if rate <= 0 {
			continue
		}
		if position < float64(rate) {
			return idx + 1
		}
		position -= float64(rate)
	}

	for idx := len(rates) - 1; idx >= 0; idx-- {
		if rates[idx] > 0 {
			return idx + 1
		}
	}

	return 0
}

func selectCraftPreviewIndexWithFailure(rates craftPreviewRates, roll float64) (int, bool, bool) {
	totalRate := 0
	for _, rate := range rates {
		if rate > 0 {
			totalRate += rate
		}
	}

	if totalRate <= 0 {
		return 0, false, false
	}

	if roll < 0 {
		roll = 0
	}
	if roll >= 1 {
		roll = 0.999999999999
	}

	selectionPool := totalRate
	if selectionPool < 100 {
		selectionPool = 100
	}

	position := roll * float64(selectionPool)
	if failureWeight := selectionPool - totalRate; failureWeight > 0 {
		if position < float64(failureWeight) {
			return 0, false, true
		}
		position -= float64(failureWeight)
	}

	for idx, rate := range rates {
		if rate <= 0 {
			continue
		}
		if position < float64(rate) {
			return idx + 1, true, true
		}
		position -= float64(rate)
	}

	for idx := len(rates) - 1; idx >= 0; idx-- {
		if rates[idx] > 0 {
			return idx + 1, true, true
		}
	}

	return 0, false, true
}

func highestCraftPreviewIndex(rates craftPreviewRates) int {
	for idx := len(rates) - 1; idx >= 0; idx-- {
		if rates[idx] > 0 {
			return idx + 1
		}
	}

	return 0
}

func craftPrefixTypeForPreviewSelection(selectedPreviewIndex int, rates craftPreviewRates, roll float64) int {
	if selectedPreviewIndex < 1 || selectedPreviewIndex > len(rates) {
		return 0
	}

	highestPreviewIndex := highestCraftPreviewIndex(rates)
	if highestPreviewIndex == 0 {
		return 0
	}

	if selectedPreviewIndex != highestPreviewIndex {
		return 5
	}

	if roll < 0 {
		roll = 0
	}
	if roll >= 1 {
		roll = 0.999999999999
	}

	return int(roll*5) + 1
}

func craftQualityFromPreviewIndexAndPrefix(previewIndex int, prefixType int) int {
	if previewIndex < 1 || previewIndex > 4 {
		return 0
	}
	if prefixType < 1 || prefixType > 5 {
		return 0
	}

	return (previewIndex * 5) + prefixType
}

func craftQualityFromPreviewSelection(selectedPreviewIndex int, rates craftPreviewRates, roll float64) int {
	prefixType := craftPrefixTypeForPreviewSelection(selectedPreviewIndex, rates, roll)
	if prefixType <= 0 {
		return 0
	}

	return craftQualityFromPreviewIndexAndPrefix(selectedPreviewIndex, prefixType)
}
