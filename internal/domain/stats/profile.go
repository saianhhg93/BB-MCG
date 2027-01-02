package stats

import "math"

const (
	CoeffHPFromStamina          = 8.50
	CoeffMPFromIntelligence     = 4.07
	CoeffMPFromEnergy           = 5.75
	FixedMaxSP                  = 150
	CoeffAttackFromStrength     = 1.90
	CoeffAttackFromAgility      = 0.50
	CoeffMagicAttackFromInt     = 2.00
	CoeffMagicAttackFromEnergy  = 0.60
	CoeffDefenseFromStamina     = 2.57
	CoeffDefenseFromAgility     = 0.85
	CoeffMagicDefenseFromInt    = 2.71
	CoeffMagicDefenseFromEnergy = 4.60
	CoeffHitFromStrength        = 0.08
	CoeffHitFromAgility         = 0.05
	CoeffDodgeFromAgility       = 0.11
	CoeffSpeedFromAgility       = 1.70
	CoeffCriticalFromAgility    = 0.10
	DefaultGrowthScale          = 0.8

	CreatureHPLevelExponent     = 2
	CreatureHPLevelDivisor      = 450.0
	CreatureHPLevelLinearStep   = 0.20
	CreatureMPLevelDivisor      = 40.0
	CreatureDamageLevelExponent = 1
	CreatureDamageLevelDivisor  = 10.0
	CreatureCombatStatPivot     = 1500.0
	CreatureLifeBaseline        = 3500.0
	CreatureLifeScaleCoeff      = 0.30
	CreatureLifeScaleCap        = 5.5
	CreatureDefScaleBase        = 300.0
	CreatureDefScalePerLevel    = 5.0
	CreatureDefScaleAtkFactor   = 0.75
)

type refAttackPoint struct {
	level int
	atk   float64
}

var creatureDefenseRefAttackTable = []refAttackPoint{
	{1, 300},
	{30, 2130},
	{50, 3550},
	{70, 5550},
	{90, 8500},
	{110, 12300},
	{130, 16300},
	{150, 19500},
	{160, 21700},
	{170, 22500},
}

func CreatureDefenseRefAttack(level int) float64 {
	if level <= creatureDefenseRefAttackTable[0].level {
		return creatureDefenseRefAttackTable[0].atk
	}
	for i := 1; i < len(creatureDefenseRefAttackTable); i++ {
		prev := creatureDefenseRefAttackTable[i-1]
		cur := creatureDefenseRefAttackTable[i]
		if level <= cur.level {
			t := float64(level-prev.level) / float64(cur.level-prev.level)
			return prev.atk + (cur.atk-prev.atk)*t
		}
	}
	n := len(creatureDefenseRefAttackTable)
	prev := creatureDefenseRefAttackTable[n-2]
	last := creatureDefenseRefAttackTable[n-1]
	slope := (last.atk - prev.atk) / float64(last.level-prev.level)
	return last.atk + slope*float64(level-last.level)
}

func ScaleCreatureDefense(oldDef int, level int) int {
	if oldDef <= 0 {
		return 0
	}
	refAtk := CreatureDefenseRefAttack(level)
	defScale := max(CreatureDefScaleBase+float64(level)*CreatureDefScalePerLevel, refAtk*CreatureDefScaleAtkFactor)
	scaled := int(math.Round(refAtk * float64(oldDef) / (defScale + float64(oldDef))))
	if scaled < 1 {
		return 1
	}
	return scaled
}

func CreatureHPLevelMultiplier(level int) float64 {
	if level <= 10 {
		return 1.0
	}
	delta := float64(level - 10)
	return 1.0 + delta*CreatureHPLevelLinearStep + (delta*delta)/CreatureHPLevelDivisor
}

func CreatureMPLevelMultiplier(level int) float64 {
	if level <= 10 {
		return 1.0
	}
	return 1.0 + float64(level-10)/CreatureMPLevelDivisor
}

func CreatureDamageLevelMultiplier(level int) float64 {
	if level <= 10 {
		return 1.0
	}
	m := math.Pow(float64(level), CreatureDamageLevelExponent) / CreatureDamageLevelDivisor
	if m < 1.0 {
		return 1.0
	}
	return m
}

func ScaleCreatureCombatStat(base int, level int) int {
	if base <= 0 || level <= 10 {
		return base
	}
	rawMult := CreatureDamageLevelMultiplier(level)
	effMult := 1.0 + (rawMult-1.0)*(CreatureCombatStatPivot/(CreatureCombatStatPivot+float64(base)))
	scaled := int(float64(base) * effMult)
	if scaled < 1 {
		return 1
	}
	return scaled
}

type Profile struct {
	SeedHP, SeedMP     int
	SeedHit, SeedSpeed int

	Strength, Agility, Stamina, Intelligence, Energy                float64
	AptStrength, AptAgility, AptStamina, AptIntelligence, AptEnergy float64

	GrowthScale float64

	PropHit, PropDodge, PropSpeed, PropCritical float64
}

type Result struct {
	MaxHP, MaxMP, MaxSP         int
	Attack, Defense             int
	MagicAttack, MagicDefense   int
	Hit, Dodge, Speed, Critical int
}

func BuildBaseStats(p Profile) Result {
	scale := p.GrowthScale
	if scale <= 0 {
		scale = DefaultGrowthScale
	}

	effStr := (p.Strength + p.Strength*p.AptStrength/1000.0) * scale
	effAgi := (p.Agility + p.Agility*p.AptAgility/1000.0) * scale
	effStam := (p.Stamina + p.Stamina*p.AptStamina/1000.0) * scale
	effInt := (p.Intelligence + p.Intelligence*p.AptIntelligence/1000.0) * scale
	effEng := (p.Energy + p.Energy*p.AptEnergy/1000.0) * scale

	maxHP := p.SeedHP + int(effStam*CoeffHPFromStamina)
	maxMP := p.SeedMP + int(effInt*CoeffMPFromIntelligence) + int(effEng*CoeffMPFromEnergy)
	maxSP := FixedMaxSP

	attack := int(effStr*CoeffAttackFromStrength) + int(effAgi*CoeffAttackFromAgility)
	defense := int(effStam*CoeffDefenseFromStamina) + int(effAgi*CoeffDefenseFromAgility)
	magicAttack := int(effInt*CoeffMagicAttackFromInt) + int(effEng*CoeffMagicAttackFromEnergy)
	magicDefense := int(effInt*CoeffMagicDefenseFromInt) + int(effEng*CoeffMagicDefenseFromEnergy)

	hit := p.SeedHit + int(effStr*CoeffHitFromStrength) + int(effAgi*CoeffHitFromAgility) + int(p.PropHit)
	dodge := int(effAgi*CoeffDodgeFromAgility) + int(p.PropDodge)
	speed := p.SeedSpeed + int(effAgi*CoeffSpeedFromAgility) + int(p.PropSpeed)
	critical := int(effAgi*CoeffCriticalFromAgility) + int(p.PropCritical)

	return Result{
		MaxHP:        maxHP,
		MaxMP:        maxMP,
		MaxSP:        maxSP,
		Attack:       attack,
		Defense:      defense,
		MagicAttack:  magicAttack,
		MagicDefense: magicDefense,
		Hit:          hit,
		Dodge:        dodge,
		Speed:        speed,
		Critical:     critical,
	}
}

func ApplyLifePercent(maxHP int, lifePercent float64) int {
	if maxHP <= 0 {
		return maxHP
	}
	if lifePercent <= 0 {
		return maxHP
	}
	scaled := int(float64(maxHP) * lifePercent / 10000.0)
	if scaled < 1 {
		return 1
	}
	return scaled
}

func ApplyCreatureLifeMultiplier(maxHP int, life float64) int {
	if maxHP <= 0 || life <= 0 || life <= CreatureLifeBaseline {
		return maxHP
	}
	mult := 1.0 + math.Sqrt(life/CreatureLifeBaseline-1.0)*CreatureLifeScaleCoeff
	if mult > CreatureLifeScaleCap {
		mult = CreatureLifeScaleCap
	}
	scaled := int(float64(maxHP) * mult)
	if scaled < 1 {
		return 1
	}
	return scaled
}
