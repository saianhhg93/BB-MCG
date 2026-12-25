// Open-sourced by BaoLT
// Growth, quality and refinement tables of divine artifacts, copied from the client (GamePredef.as: MW_HP_GROW_MAP,
// MW_SPEED_GROW_MAP, SUB_MW_*_GROW_MAP, ARTIFACT_QUALITY, SPIRITUALITY_COST, ACTIVATE_MW_PRO).
// spiritTotal is read as the points spent to reach a level: "Hoán chuyển" shows 10% and "Phân giải" returns 40% of the
// entry of the current level, so one step costs the difference of two entries.

package magicweapon

import "math"

var mwHPGrowMap = []float64{
	1, 1.4, 2.9, 4.8, 7.3, 11.2, 15.2, 19.7, 27.4, 34.1,
	40.7, 47.4, 55, 62.6, 70.2, 77.8, 85.4, 93, 100.6, 108.2, 115.8,
}

var mwSpeedGrowMap = []float64{
	1, 1.5, 2, 3.6, 6.2, 8.9, 11.8, 13.3, 16.2, 19.3,
	22.6, 25.8, 29.3, 32, 34.7, 38, 41.3, 44.6, 47.9, 51.2, 54.5,
}

const (
	PropTypeHP           = 1
	PropTypeMP           = 2
	PropTypeAttack       = 4
	PropTypeMagicAttack  = 5
	PropTypeDefence      = 6
	PropTypeMagicDefence = 7
	PropTypeHit          = 8
	PropTypeDodge        = 9
	PropTypeSpeed        = 11
	PropTypeCritical     = 13
	PropTypeResiCritical = 27
)

func MainGrowMultiplier(propType, upgradeNum int) float64 {
	if upgradeNum < 0 {
		upgradeNum = 0
	}
	switch propType {
	case PropTypeHP:
		if upgradeNum >= len(mwHPGrowMap) {
			upgradeNum = len(mwHPGrowMap) - 1
		}
		return mwHPGrowMap[upgradeNum]
	case PropTypeSpeed:
		if upgradeNum >= len(mwSpeedGrowMap) {
			upgradeNum = len(mwSpeedGrowMap) - 1
		}
		return mwSpeedGrowMap[upgradeNum]
	}
	return 1
}

var subMWGrowPercent = []float64{0, 4, 12, 24}

func SubGrowPercent(upgradeNum int) float64 {
	if upgradeNum < 0 {
		upgradeNum = 0
	}
	if upgradeNum >= len(subMWGrowPercent) {
		upgradeNum = len(subMWGrowPercent) - 1
	}
	return subMWGrowPercent[upgradeNum]
}

const (
	StageEightMin  = 0.9
	StageEightMax  = 2.0
	StageMaxLevel  = 50
	MaxUpgrade     = 20
	ResetTierCount = 7
	SuccinctSlots  = 3
	SuccinctRounds = 10
)

var qualityRatio = [...][2]float64{{0.3, 0.3}, {0.3, 0.3}, {0.3, 0.4}, {0.4, 0.5}, {0.5, 0.6}, {0.6, 0.7}, {0.7, 0.8}, {0.8, 0.9}, {0.9, 1}}

func QualityRatioRange(quality int) (float64, float64) {
	quality = min(max(quality, 0), len(qualityRatio)-1)
	return qualityRatio[quality][0], qualityRatio[quality][1]
}

func ScaledMainProp(templateValue, ratio float64) int {
	return int(math.Floor(templateValue*ratio + 1e-9))
}

func Tier(value, templateValue float64) int {
	if templateValue <= 0 || value <= 0 {
		return 0
	}
	if value >= templateValue*StageEightMax {
		return 8
	}
	for tier := 1; tier < ResetTierCount; tier++ {
		if _, top := QualityRatioRange(tier); value <= templateValue*top+1e-9 {
			return tier
		}
	}
	return ResetTierCount
}

var spiritTotal = [...]int64{
	0, 400000, 792000, 1440000, 2470000, 4032000, 6300000, 9472000, 13770000, 19440000, 26752000,
	36000000, 47502000, 61600000, 78660000, 99072000, 111360000, 124416000, 138240000, 152832000, 168192000,
}

func SpiritSpent(level int) int64 {
	return spiritTotal[min(max(level, 0), MaxUpgrade)]
}

func SpiritToNext(level int) int64 {
	if level < 0 || level >= MaxUpgrade {
		return 0
	}
	return spiritTotal[level+1] - spiritTotal[level]
}

func TransferCost(targetLevel int) int64 { return SpiritSpent(targetLevel) / 10 }

func ResolveRefund(level int) int64 { return SpiritSpent(level) * 40 / 100 }

type ActivateMWProRange struct {
	PropType int
	ValMax   float64
	ValMin   float64
	Top0     float64
	Top1     float64
	Top2     float64
	Top3     float64
}

var activateMWPro = map[int]ActivateMWProRange{
	1:  {PropType: 1, ValMax: 12000, ValMin: 1200, Top0: 2680, Top1: 4926, Top2: 11999, Top3: 12000},
	2:  {PropType: 2, ValMax: 500, ValMin: 50, Top0: 112, Top1: 205, Top2: 499, Top3: 500},
	4:  {PropType: 4, ValMax: 3000, ValMin: 300, Top0: 670, Top1: 1232, Top2: 2999, Top3: 3000},
	5:  {PropType: 5, ValMax: 2400, ValMin: 240, Top0: 536, Top1: 985, Top2: 2399, Top3: 2400},
	6:  {PropType: 6, ValMax: 10000, ValMin: 1000, Top0: 2233, Top1: 4105, Top2: 9999, Top3: 10000},
	7:  {PropType: 7, ValMax: 10000, ValMin: 1000, Top0: 2233, Top1: 4105, Top2: 9999, Top3: 10000},
	8:  {PropType: 8, ValMax: 5, ValMin: 0.5, Top0: 1.1, Top1: 2.1, Top2: 4.9, Top3: 5},
	9:  {PropType: 9, ValMax: 5, ValMin: 0.5, Top0: 1.1, Top1: 2.1, Top2: 4.9, Top3: 5},
	11: {PropType: 11, ValMax: 1200, ValMin: 120, Top0: 268, Top1: 493, Top2: 1199, Top3: 1200},
	13: {PropType: 13, ValMax: 4, ValMin: 0.4, Top0: 0.9, Top1: 1.6, Top2: 3.9, Top3: 4},
	27: {PropType: 27, ValMax: 4, ValMin: 0.4, Top0: 0.9, Top1: 1.6, Top2: 3.9, Top3: 4},
}

func ActivatePropRange(propType int) (ActivateMWProRange, bool) {
	r, ok := activateMWPro[propType]
	return r, ok
}

func (r ActivateMWProRange) Decimal() bool { return r.ValMax < 100 }

func (r ActivateMWProRange) Maxed(value float64) bool { return value >= r.ValMax-1e-9 }

var activatePropTypes = [...]int{1, 2, 4, 5, 6, 7, 8, 9, 11, 13, 27}

func ActivatePropTypes() []int { return activatePropTypes[:] }

func DisplayColorAt(level int) int {
	switch {
	case level >= 13:
		return 4
	case level >= 10:
		return 3
	case level >= 7:
		return 2
	case level >= 4:
		return 1
	default:
		return 0
	}
}
