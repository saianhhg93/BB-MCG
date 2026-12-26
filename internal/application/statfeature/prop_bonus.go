// Adds one feature prop to the character bonuses. Points are whole numbers; Chính Xác and Né (props 8 and 9) keep their
// decimals through FinalAdds, because the clients print them with decimals and a rune gives less than one point.
package statfeature

import (
	"math"

	domainchar "mcgame-server/internal/domain/character"
)

func normalizeRawPropValue(propID int, rawValue float64) float64 {
	if statProp := domainchar.NormalizeCharacterPropType(propID); statProp != 0 {
		return domainchar.NormalizeRatePropValue(statProp, rawValue)
	}
	if propID == 34 && rawValue > 0 && rawValue < 1 {
		return rawValue * 100
	}
	return rawValue
}

func applyCharacterPropBonus(bonuses *domainchar.EquipmentStatBonuses, propID int, rawValue float64) {
	if bonuses == nil || propID <= 0 || rawValue == 0 {
		return
	}

	statProp := domainchar.NormalizeCharacterPropType(propID)
	if statProp == 0 {
		return
	}

	value := normalizeRawPropValue(statProp, rawValue)
	switch {
	case domainchar.UsesFloatBonus(statProp):
		bonuses.AddFloat(statProp, value)
	default:
		addFlatKeepingDecimals(bonuses, statProp, value)
	}
}

func addFlatKeepingDecimals(bonuses *domainchar.EquipmentStatBonuses, statProp int, value float64) {
	rawPropID := 0
	switch statProp {
	case domainchar.PropHit:
		rawPropID = 8
	case domainchar.PropDodge:
		rawPropID = 9
	default:
		bonuses.AddFlat(statProp, int(math.Round(value)))
		return
	}
	whole := math.Trunc(value)
	bonuses.AddFlat(statProp, int(whole))
	bonuses.AddFinal(rawPropID, value-whole)
}

func applyPercentCharacterPropBonus(bonuses *domainchar.EquipmentStatBonuses, propID int, rawValue float64) {
	if bonuses == nil || rawValue == 0 {
		return
	}

	statProp := domainchar.NormalizeCharacterPropType(propID)
	if statProp == 0 {
		return
	}

	value := normalizeRawPropValue(statProp, rawValue)
	if domainchar.IsPercentScalableProp(statProp) {
		bonuses.AddPercent(statProp, int(math.Round(value)))
		return
	}

	switch statProp {
	case domainchar.PropMaxHP, domainchar.PropMaxMP, domainchar.PropMaxSP,
		domainchar.PropAttack, domainchar.PropMagicAttack, domainchar.PropDefense,
		domainchar.PropMagicDef, domainchar.PropSpeed:
		bonuses.AddPercent(statProp, int(math.Round(value)))
	case domainchar.PropCritical, domainchar.PropDefy:
		bonuses.AddFlat(statProp, int(math.Round(value)))
	default:
		if domainchar.UsesFloatBonus(statProp) {
			bonuses.AddFloat(statProp, value)
			return
		}
		bonuses.AddFlat(statProp, int(math.Round(value)))
	}
}
