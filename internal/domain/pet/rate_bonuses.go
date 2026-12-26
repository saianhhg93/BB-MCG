// Rate props that item and passive-skill bonuses share. They keep their decimals: a rune adds as little as 0.03, and
// rounding the sum here would erase it. Prop 14 is Xuyên Phòng Ngự, so it goes to finalDefy; finalPraDef and
// finalPraMagDef are Giảm STVL Cuối and Giảm STMP Cuối (props 59 and 60).
package pet

import "mcgame-server/internal/domain/stats"

var petRateKeys = map[int]string{
	8:  "finalHit",
	9:  "finalDodge",
	10: "finalCounter",
	12: "finalCombo",
	13: "finalCritical",
	14: "finalDefy",
	15: "finalReduceHurt1",
	16: "finalReduceHurt2",
	17: "finalResiDizzy",
	18: "finalResiConfusion",
	19: "finalResiSleep",
	34: "finalRebornRate",
}

func (p *Pet) addRate(key string, value float64) {
	if value == 0 {
		return
	}
	p.Property[key] = stats.WholeOrFloat(petStatNumberValue(p.Property[key]) + value)
}

func (p *Pet) addScaledRate(key string, direct, scaled float64) {
	base := petStatNumberValue(p.Property[key]) + direct
	p.addRate(key, direct+float64(roundedIntValue(base*scaled/100)))
}

func petFloatPropertyKey(propID int) string {
	switch propID {
	case 8:
		return "finalHit"
	case 9:
		return "finalDodge"
	case 10:
		return "finalCounter"
	case 12:
		return "finalCombo"
	case 13:
		return "finalCritical"
	case 14:
		return "finalDefy"
	case 15:
		return "finalReduceHurt1"
	case 16:
		return "finalReduceHurt2"
	case 17, 43:
		return "finalResiDizzy"
	case 18, 44:
		return "finalResiConfusion"
	case 19, 45:
		return "finalResiSleep"
	case 26, 71:
		return "finalCriticalDamage"
	case 27:
		return "finalResiCritical"
	case 28:
		return "finalDebuffSuccRate"
	case 29, 61:
		return "finalResiDefy"
	case 30, 62:
		return "finalEnhPhyHurt"
	case 31, 63:
		return "finalEnhMagicHurt"
	case 32, 72:
		return "finalBreakReborn"
	case 34:
		return "finalRebornRate"
	case 46:
		return "finalResiPoison"
	case 49:
		return "finalResiLight"
	case 50:
		return "finalResiRage"
	case 52:
		return "finalConfusion"
	case 53:
		return "finalDizzy"
	case 54:
		return "finalPoison"
	case 55:
		return "finalRage"
	case 56:
		return "finalSleep"
	case 57:
		return "finalLight"
	case 58:
		return "finalDebuffResiRate"
	case 59:
		return "finalPraDef"
	case 60:
		return "finalPraMagDef"
	default:
		return ""
	}
}
