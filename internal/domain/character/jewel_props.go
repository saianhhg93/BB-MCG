// Jewel property ids (prop_type of the type 503 stones, GamePredef.JEWEL_PROP_* of both clients) to character stats.
// The same scale serves the stones in the gear and the stones in the Durras stele. 1..5 are the base attributes, 6 is luck
// and 7..14 are resistances. Fire (11) and ice (12) resistance have no character property in either client.
package character

const (
	JewelStrength = 1 + iota
	JewelAgility
	JewelStamina
	JewelIntelligence
	JewelSpirit
	JewelLuck
	JewelResiDizzy
	JewelResiConfusion
	JewelResiSleep
	JewelResiPoison
	JewelResiFire
	JewelResiIce
	JewelResiLight
	JewelResiRage
)

const finalAddLuck = 28

var jewelStats = map[int]int{
	JewelStrength:      PropStrength,
	JewelAgility:       PropAgility,
	JewelStamina:       PropStamina,
	JewelIntelligence:  PropIntelligence,
	JewelSpirit:        PropSpirit,
	JewelResiDizzy:     PropResiDizzy,
	JewelResiConfusion: PropResiConfusion,
	JewelResiSleep:     PropResiSleep,
	JewelResiPoison:    PropResiPoison,
	JewelResiLight:     PropResiLight,
	JewelResiRage:      PropResiRage,
}

func ApplyJewelBonus(bonuses *EquipmentStatBonuses, jewelProp, value int) {
	if bonuses == nil || value == 0 {
		return
	}
	if jewelProp == JewelLuck {
		bonuses.AddFinal(finalAddLuck, float64(value))
		return
	}
	stat := jewelStats[jewelProp]
	switch {
	case stat == 0:
	case UsesFloatBonus(stat):
		bonuses.AddFloat(stat, float64(value))
	default:
		bonuses.AddFlat(stat, value)
	}
}
