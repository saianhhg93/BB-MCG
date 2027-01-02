// Adds one feature prop to the character bonuses. Flat and percent feature bonuses preserve fractional remainders
// through AddFlatFloat and AddPercentFloat until final aggregation; Hit and Dodge (props 8 and 9) accumulate through
// FinalAdds[8]/[9] so whole points and fractional decimals stay separated.
package statfeature

import (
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
	switch statProp {
	case domainchar.PropHit:
		bonuses.AddFinal(8, value)
	case domainchar.PropDodge:
		bonuses.AddFinal(9, value)
	default:
		bonuses.AddFlatFloat(statProp, value)
	}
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
		bonuses.AddPercentFloat(statProp, value)
		return
	}

	switch statProp {
	case domainchar.PropMaxHP, domainchar.PropMaxMP, domainchar.PropMaxSP,
		domainchar.PropAttack, domainchar.PropMagicAttack, domainchar.PropDefense,
		domainchar.PropMagicDef, domainchar.PropSpeed:
		bonuses.AddPercentFloat(statProp, value)
	case domainchar.PropCritical, domainchar.PropDefy:
		bonuses.AddFlatFloat(statProp, value)
	default:
		if domainchar.UsesFloatBonus(statProp) {
			bonuses.AddFloat(statProp, value)
			return
		}
		bonuses.AddFlatFloat(statProp, value)
	}
}
