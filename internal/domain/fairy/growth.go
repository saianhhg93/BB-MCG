// Fairy (Tiểu Tinh Linh) level tables and the attribute formula of both clients (FairyLogic.as, FairyDetailCanvas.as and
// the H5 fairyDetailBonuses). The thresholds are cumulative and a level starts at its threshold, so a new fairy holds
// StartExp and StartGrowExp: the clients read 0 as level 1 as well, but then draw the bar below zero (-1/49, -500/1000).
//
// bonus = round(quality% * satiety * (base + (level-1) * (growth + 0.2*growLevel)))
//   - quality is one step per ten grow levels (20, 25, 30, 35, 40 percent);
//   - satiety is stored times 100 and counts in full from 75 on.
package fairy

import "math"

const (
	MaxLevel     = 20
	MaxGrowLevel = 50
	StartExp     = 1
	StartGrowExp = 500
	MaxSatiety   = 10000

	fullEffectSatiety = 75
	growPerLevel      = 0.2
)

var (
	LevelExp = []int64{
		1, 50, 250, 700, 1500, 2750, 4550, 7000, 10200, 14250,
		19250, 25300, 32500, 40950, 50750, 62000, 74800, 89250, 105450, 123500,
	}

	GrowExp = []int64{
		500, 1500, 3500, 7000, 12500, 20500, 31500, 46000, 64500, 87500,
		115500, 149000, 188500, 234500, 287500, 348000, 416500, 493500, 579500, 675000,
		780500, 896500, 1023500, 1162000, 1312500, 1475500, 1651500, 1841000, 2044500, 2262500,
		2495500, 2744000, 3008500, 3289500, 3587500, 3903000, 4236500, 4588500, 4959500, 5350000,
		5760500, 6191500, 6643500, 7117000, 7612500, 8130500, 8671500, 9236000, 9824500, 10437500,
	}

	qualityEffect = []float64{20, 25, 30, 35, 40}
)

func levelOf(exp int64, table []int64) int {
	if exp <= 0 {
		return 1
	}
	for i, threshold := range table {
		if exp < threshold {
			return i
		}
	}
	return len(table)
}

func Level(exp int64) int { return levelOf(exp, LevelExp) }

func GrowLevel(growExp int64) int { return levelOf(growExp, GrowExp) }

func NormalizeExp(exp int64) int64 {
	return min(max(exp, StartExp), LevelExp[len(LevelExp)-1])
}

func NormalizeGrowExp(growExp int64) int64 {
	return min(max(growExp, StartGrowExp), GrowExp[len(GrowExp)-1])
}

func NormalizeSatiety(satiety int) int {
	return min(max(satiety, 0), MaxSatiety)
}

func Conversion(growExp int64, satiety int) float64 {
	band := min(max(GrowLevel(growExp)-1, 0)/10, len(qualityEffect)-1)
	missing := max(fullEffectSatiety-math.Round(float64(satiety)/100), 0)
	return qualityEffect[band] / 100 * (1 - missing/fullEffectSatiety)
}

func AttributeBonus(base, growth float64, exp, growExp int64, satiety int) int {
	raised := base + float64(Level(exp)-1)*(growth+growPerLevel*float64(GrowLevel(growExp)))
	return int(math.Floor(Conversion(growExp, satiety)*raised + 0.5))
}
