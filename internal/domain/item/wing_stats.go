// Wing stat rolls shared by every path that creates or upgrades a wing (gift box, shop, craft, GM
// send, fusion, prefix wash). A wing keeps its template property order and stores one concrete
// number per line, because the client prints a range whenever the item still carries a quality.
package item

import "math"

const (
	WingKind              = 13
	WingMaxColor          = 4
	WingMaxBindPercent    = 21
	wingBindMinColor      = 2
	wingDefaultBindBase   = 6
	wingQualityStepsColor = 5
)

type WingBaseStats struct {
	MainProp1, MainProp2, Prop1, Prop2             int
	MainPropNum1, MainPropNum2, PropNum1, PropNum2 int
	BindPropNum                                    int
}

type WingRoller func(n int) int

func ClampWingColor(color int) int {
	return min(max(color, 0), WingMaxColor)
}

func WingColorFromQuality(quality int) int {
	if quality <= 0 {
		return 0
	}
	return ClampWingColor((quality + wingQualityStepsColor - 1) / wingQualityStepsColor)
}

func WingQualityMultiplierRange(color int) (float64, float64) {
	switch ClampWingColor(color) {
	case 4:
		return 2.3, 3.5
	case 3:
		return 1.6, 2.1
	case 2:
		return 1.3, 1.5
	case 1:
		return 1.05, 1.25
	default:
		return 1.0, 1.0
	}
}

func WingStatRange(base, color int, advance float64) (int, int) {
	if base <= 0 {
		return 0, 0
	}
	if advance <= 0 {
		advance = 1
	}
	low, high := WingQualityMultiplierRange(color)
	return int(math.Round(float64(base) * low * advance)), int(math.Round(float64(base) * high * advance))
}

func WingBindMax(bindPropNum, color int) int {
	if bindPropNum <= 0 {
		bindPropNum = wingDefaultBindBase
	}
	_, high := WingQualityMultiplierRange(color)
	return min(max(int(math.Round(float64(bindPropNum)*high)), 1), WingMaxBindPercent)
}

func RollWingStats(base WingBaseStats, color int, advance float64, roll WingRoller) map[string]interface{} {
	pick := func(value int) int {
		low, high := WingStatRange(value, color, advance)
		if high <= low {
			return low
		}
		return low + roll(high-low+1)
	}
	bind1, bind2 := RollWingBind(base.BindPropNum, color, roll)
	return map[string]interface{}{
		"mainProp1": base.MainProp1, "mainPropNum1": pick(base.MainPropNum1),
		"mainProp2": base.MainProp2, "mainPropNum2": pick(base.MainPropNum2),
		"prop1": base.Prop1, "propNum1": pick(base.PropNum1),
		"prop2": base.Prop2, "propNum2": pick(base.PropNum2),
		"bindMainPropNum1": bind1, "bindMainPropNum2": bind2,
	}
}

func RollWingBind(bindPropNum, color int, roll WingRoller) (int, int) {
	if ClampWingColor(color) < wingBindMinColor {
		return 0, 0
	}
	limit := WingBindMax(bindPropNum, color)
	first, second := roll(limit+1), roll(limit+1)
	if first == 0 && second == 0 {
		first = 1 + roll(limit)
	}
	return first, second
}

func StripWingQualityKeys(properties map[string]interface{}) {
	delete(properties, "q")
	delete(properties, "quality")
}
