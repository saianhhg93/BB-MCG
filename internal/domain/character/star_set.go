// The shining set of both clients (starType, CHARACTORPANEL_S[26], H5 STAR_BONUS): percent HP, attack and magic attack when
// every ordinary gear piece has at least 8, 9 or 10 stars.
package character

const (
	StarSetMin = 8
	StarSetMax = 10
)

func StarSetBonuses(starType int) (hpPct, attackPct, magicAttackPct int) {
	switch starType {
	case 8:
		return 10, 5, 5
	case 9:
		return 20, 10, 10
	case 10:
		return 30, 15, 15
	default:
		return 0, 0, 0
	}
}
