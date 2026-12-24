// Current color and quality of a piece, whichever of the stored forms (color code, q, quality, display color) it has.
package item

import domainitem "mcgame-server/internal/domain/item"

func changePrefixCurrentColorCode(it *domainitem.Item) int {
	if it == nil {
		return 0
	}

	if colorCode := domainitem.NormalizeEquipmentColorCode(it.ColorCode); colorCode > 0 {
		return colorCode
	}

	if it.Properties != nil {
		if quality := craftDisplayInt(it.Properties["q"]); quality > 0 {
			return domainitem.EquipmentColorCodeFromQuality(quality)
		}
		if quality := craftDisplayInt(it.Properties["quality"]); quality > 0 {
			return domainitem.EquipmentColorCodeFromQuality(quality)
		}
		if colorCode := domainitem.EquipmentColorCodeFromDisplayColor(craftDisplayInt(it.Properties["color"])); colorCode > 0 {
			return colorCode
		}
		if colorCode := domainitem.NormalizeEquipmentColorCode(craftDisplayInt(it.Properties["colorCode"])); colorCode > 0 {
			return colorCode
		}
	}

	return 0
}

func changePrefixCurrentQuality(it *domainitem.Item, colorCode int) int {
	if it == nil {
		return 0
	}

	if it.Properties != nil {
		if quality := craftDisplayInt(it.Properties["q"]); quality > 0 {
			return quality
		}
		if quality := craftDisplayInt(it.Properties["quality"]); quality > 0 {
			return quality
		}
	}

	prefixType := domainitem.ResolveEquipmentPrefixType(nil, colorCode)
	if it.Properties != nil {
		prefixType = domainitem.ResolveEquipmentPrefixType(it.Properties["preNameType"], colorCode)
	}
	if prefixType <= 0 {
		prefixType = 1
	}

	return ((colorCode - 1) * 5) + prefixType
}
