// Functional character stat bonus aggregation and application.
// Keeps feature-local prop ids separate from semantic server stat keys.
package character

import "math"

const (
	PropMaxHP = 1001 + iota
	PropMaxMP
	PropMaxSP
	PropAttack
	PropMagicAttack
	PropDefense
	PropMagicDef
	PropHit
	PropDodge
	PropCounter
	PropSpeed
	PropCombo
	PropCritical
	PropDefy
	PropStrength
	PropAgility
	PropStamina
	PropIntelligence
	PropSpirit
	PropRebornRate
	PropResiCritical
	PropDebuffHit
	PropDebuffResist
	PropResiDefy
	PropFinalPhysReduce
	PropFinalMagicReduce
	PropFinalPhysBonus
	PropFinalMagicBonus
	PropCriticalDamage
	PropBreakReborn
	PropResiDizzy
	PropResiConfusion
	PropResiSleep
	PropResiPoison
	PropResiLight
	PropResiRage
	PropDizzy
	PropConfusion
	PropSleep
	PropPoison
	PropLight
	PropRage
	PropReduceHurt1
	PropReduceHurt2
)

const (
	ActivePropAttack      = 1
	ActivePropMagicAttack = 2
	ActivePropCritical    = 3
	ActivePropDefy        = 4
	ActivePropReduceHurt1 = 5
	ActivePropReduceHurt2 = 6
	ActivePropReduceAll   = 7
	ActivePropHP          = 8
)

type EquipmentStatBonuses struct {
	Flat         map[int]int
	FlatFloat    map[int]float64
	Percent      map[int]int
	PercentFloat map[int]float64
	Float        map[int]float64
	FinalAdds    map[int]float64
}

func NewEquipmentStatBonuses() EquipmentStatBonuses {
	return EquipmentStatBonuses{
		Flat:         make(map[int]int),
		FlatFloat:    make(map[int]float64),
		Percent:      make(map[int]int),
		PercentFloat: make(map[int]float64),
		Float:        make(map[int]float64),
		FinalAdds:    make(map[int]float64),
	}
}

func (b *EquipmentStatBonuses) AddFlat(propType, value int) {
	if propType <= 0 || value == 0 {
		return
	}
	if b.Flat == nil {
		b.Flat = make(map[int]int)
	}
	b.Flat[propType] += value
}

func splitWholeAndFrac(value float64) (int, float64) {
	if rounded := math.Round(value); math.Abs(value-rounded) < 1e-9 {
		return int(rounded), 0
	}
	whole := math.Trunc(value)
	return int(whole), value - whole
}

func (b *EquipmentStatBonuses) AddFlatFloat(propType int, value float64) {
	if propType <= 0 || value == 0 {
		return
	}
	whole, frac := splitWholeAndFrac(value)
	if whole != 0 {
		b.AddFlat(propType, whole)
	}
	if frac == 0 {
		return
	}
	if b.FlatFloat == nil {
		b.FlatFloat = make(map[int]float64)
	}
	b.FlatFloat[propType] += frac
}

func (b *EquipmentStatBonuses) AddPercent(propType, value int) {
	if propType <= 0 || value == 0 {
		return
	}
	if b.Percent == nil {
		b.Percent = make(map[int]int)
	}
	b.Percent[propType] += value
}

func (b *EquipmentStatBonuses) AddPercentFloat(propType int, value float64) {
	if propType <= 0 || value == 0 {
		return
	}
	whole, frac := splitWholeAndFrac(value)
	if whole != 0 {
		b.AddPercent(propType, whole)
	}
	if frac == 0 {
		return
	}
	if b.PercentFloat == nil {
		b.PercentFloat = make(map[int]float64)
	}
	b.PercentFloat[propType] += frac
}

func (b *EquipmentStatBonuses) AddFloat(propType int, value float64) {
	if propType <= 0 || value == 0 {
		return
	}
	b.Float[propType] += value
}

func (b *EquipmentStatBonuses) AddFinal(rawPropID int, value float64) {
	if rawPropID <= 0 || value == 0 || IsSemanticPropKey(rawPropID) {
		return
	}
	b.FinalAdds[rawPropID] += value
}

func IsSemanticPropKey(propType int) bool {
	return propType >= PropMaxHP
}

func EquipmentPropToStat(propType int) int {
	switch propType {
	case 1:
		return PropMaxHP
	case 2:
		return PropMaxMP
	case 3:
		return PropMaxSP
	case 4:
		return PropAttack
	case 5:
		return PropMagicAttack
	case 6:
		return PropDefense
	case 7:
		return PropMagicDef
	case 8:
		return PropHit
	case 9:
		return PropDodge
	case 10:
		return PropCounter
	case 11:
		return PropSpeed
	case 12:
		return PropCombo
	case 13:
		return PropCritical
	case 14:
		return PropDefy
	case 20:
		return PropStrength
	case 21:
		return PropStamina
	case 22:
		return PropIntelligence
	case 23:
		return PropSpirit
	case 24:
		return PropMaxHP
	case 25:
		return PropMaxMP
	case 26:
		return PropRebornRate
	case 27:
		return PropResiCritical
	case 28:
		return PropDebuffResist
	case 29:
		return PropResiDefy
	default:
		return 0
	}
}

func EquipmentPropUsesPercent(propType int) bool {
	switch propType {
	case 24, 25:
		return true
	default:
		return false
	}
}

func CommonFeaturePropToStat(propType int) int {
	switch propType {
	case 1:
		return PropMaxHP
	case 2:
		return PropMaxMP
	case 3:
		return PropMaxSP
	case 4:
		return PropAttack
	case 5:
		return PropMagicAttack
	case 6:
		return PropDefense
	case 7:
		return PropMagicDef
	case 8:
		return PropHit
	case 9:
		return PropDodge
	case 10:
		return PropCounter
	case 11:
		return PropSpeed
	case 12:
		return PropCombo
	case 13:
		return PropCritical
	case 14:
		return PropDefy
	case 17:
		return PropResiDizzy
	case 18:
		return PropResiConfusion
	case 19:
		return PropResiSleep
	case 20:
		return PropResiPoison
	case 23:
		return PropResiLight
	case 30:
		return PropResiRage
	case 31:
		return PropResiCritical
	case 32:
		return PropDebuffHit
	case 34:
		return PropRebornRate
	case 43:
		return PropResiDizzy
	case 44:
		return PropResiConfusion
	case 45:
		return PropResiSleep
	case 46:
		return PropResiPoison
	case 49:
		return PropResiLight
	case 50:
		return PropResiRage
	case 51:
		return PropResiCritical
	case 52:
		return PropConfusion
	case 53:
		return PropDizzy
	case 54:
		return PropPoison
	case 55:
		return PropRage
	case 56:
		return PropSleep
	case 57:
		return PropLight
	case 58:
		return PropDebuffResist
	case 59:
		return PropFinalPhysReduce
	case 60:
		return PropFinalMagicReduce
	case 61:
		return PropResiDefy
	case 62:
		return PropFinalPhysBonus
	case 63:
		return PropFinalMagicBonus
	case 71:
		return PropCriticalDamage
	case 72:
		return PropBreakReborn
	default:
		return 0
	}
}

func IsPercentScalableProp(propType int) bool {
	switch propType {
	case PropMaxHP, PropMaxMP, PropMaxSP, PropAttack, PropMagicAttack, PropDefense, PropMagicDef, PropSpeed:
		return true
	default:
		return false
	}
}

func ActivePropToStatPropType(activeProp int) int {
	switch activeProp {
	case ActivePropAttack:
		return PropAttack
	case ActivePropMagicAttack:
		return PropMagicAttack
	case ActivePropCritical:
		return PropCritical
	case ActivePropDefy:
		return PropDefy
	case ActivePropReduceHurt1:
		return PropFinalPhysReduce
	case ActivePropReduceHurt2:
		return PropFinalMagicReduce
	case ActivePropReduceAll:
		return PropFinalPhysReduce
	case ActivePropHP:
		return PropMaxHP
	default:
		return 0
	}
}

func ApplyActivePropBonus(bonuses *EquipmentStatBonuses, activeProp, value int) {
	if bonuses == nil || value == 0 {
		return
	}

	switch activeProp {
	case ActivePropAttack:
		bonuses.AddPercent(PropAttack, value)
	case ActivePropMagicAttack:
		bonuses.AddPercent(PropMagicAttack, value)
	case ActivePropHP:
		bonuses.AddPercent(PropMaxHP, value)
	case ActivePropCritical:
		bonuses.AddFinal(13, float64(value))
	case ActivePropDefy:
		bonuses.AddFloat(PropDefy, float64(value))
	case ActivePropReduceHurt1:
		bonuses.AddFloat(PropReduceHurt1, float64(value))
	case ActivePropReduceHurt2:
		bonuses.AddFloat(PropReduceHurt2, float64(value))
	case ActivePropReduceAll:
		bonuses.AddFloat(PropReduceHurt1, float64(value))
		bonuses.AddFloat(PropReduceHurt2, float64(value))
	}
}

func NormalizeCharacterPropType(propType int) int {
	if IsSemanticPropKey(propType) {
		return propType
	}
	return CommonFeaturePropToStat(propType)
}

func UsesFloatBonus(propType int) bool {
	switch propType {
	case PropDefy, PropResiCritical, PropDebuffHit, PropDebuffResist, PropResiDefy,
		PropFinalPhysReduce, PropFinalMagicReduce, PropFinalPhysBonus, PropFinalMagicBonus,
		PropReduceHurt1, PropReduceHurt2, PropRebornRate,
		PropCriticalDamage, PropBreakReborn, PropResiDizzy, PropResiConfusion, PropResiSleep,
		PropResiPoison, PropResiLight, PropResiRage, PropDizzy, PropConfusion, PropSleep,
		PropPoison, PropLight, PropRage:
		return true
	default:
		return false
	}
}

func NormalizeRatePropValue(_ int, rawValue float64) float64 {
	return rawValue
}

func (c *Character) ApplyEquipmentBonuses(bonuses EquipmentStatBonuses) {
	if len(bonuses.Flat) == 0 && len(bonuses.FlatFloat) == 0 && len(bonuses.Percent) == 0 && len(bonuses.PercentFloat) == 0 && len(bonuses.Float) == 0 && len(bonuses.FinalAdds) == 0 {
		return
	}

	flatSum := func(propType int) float64 {
		return float64(bonuses.Flat[propType]) + bonuses.FlatFloat[propType]
	}
	pctSum := func(propType int) float64 {
		return float64(bonuses.Percent[propType]) + bonuses.PercentFloat[propType]
	}

	dStr := int(math.Round(flatSum(PropStrength)))
	dAgi := int(math.Round(flatSum(PropAgility)))
	dSta := int(math.Round(flatSum(PropStamina)))
	dInt := int(math.Round(flatSum(PropIntelligence)))
	dSpi := int(math.Round(flatSum(PropSpirit)))
	if dStr != 0 || dAgi != 0 || dSta != 0 || dInt != 0 || dSpi != 0 {
		c.Strength += dStr
		c.Agility += dAgi
		c.Stamina += dSta
		c.Intelligence += dInt
		c.Spirit += dSpi
		c.RecalculateStats()
	}

	baseHit := c.Hit
	baseDodge := c.Dodge
	baseCritical := c.Critical
	hitExtra := flatSum(PropHit)
	dodgeExtra := flatSum(PropDodge)
	critExtra := flatSum(PropCritical)
	exactHit := float64(baseHit) + hitExtra + bonuses.FinalAdds[8]
	exactDodge := float64(baseDodge) + dodgeExtra + bonuses.FinalAdds[9]
	exactCritical := float64(baseCritical) + critExtra + bonuses.FinalAdds[13]
	c.Hit = int(math.Trunc(exactHit))
	c.Dodge = int(math.Trunc(exactDodge))
	c.FinalCounter += flatSum(PropCounter)
	c.FinalCombo += flatSum(PropCombo)
	c.Critical = baseCritical + int(math.Round(critExtra))
	c.FinalRebornRate += flatSum(PropRebornRate)

	critDmgBonus := bonuses.Float[PropCriticalDamage] + flatSum(PropCriticalDamage)
	for propType, value := range bonuses.Flat {
		if propType >= PropStrength && propType <= PropSpirit {
			continue
		}
		if propType == PropHit || propType == PropDodge || propType == PropCounter || propType == PropCombo || propType == PropCritical || propType == PropRebornRate || propType == PropCriticalDamage {
			continue
		}
		if propType == PropMaxHP || propType == PropMaxMP || propType == PropMaxSP || propType == PropAttack || propType == PropMagicAttack || propType == PropDefense || propType == PropMagicDef || propType == PropSpeed {
			continue
		}
		c.addFlatBonus(propType, value)
	}
	for propType, value := range bonuses.FlatFloat {
		if propType >= PropStrength && propType <= PropSpirit {
			continue
		}
		if propType == PropHit || propType == PropDodge || propType == PropCounter || propType == PropCombo || propType == PropCritical || propType == PropRebornRate || propType == PropCriticalDamage {
			continue
		}
		if propType == PropMaxHP || propType == PropMaxMP || propType == PropMaxSP || propType == PropAttack || propType == PropMagicAttack || propType == PropDefense || propType == PropMagicDef || propType == PropSpeed {
			continue
		}
		if UsesFloatBonus(propType) {
			c.addFloatBonus(propType, value)
		}
	}

	applyFlatAndPct := func(base int, propType int) int {
		if bonuses.PercentFloat[propType] == 0 && bonuses.FlatFloat[propType] == 0 {
			withFlat := base + bonuses.Flat[propType]
			if pct := bonuses.Percent[propType]; pct != 0 {
				return applyPct(withFlat, pct)
			}
			return withFlat
		}
		combined := float64(base) + flatSum(propType)
		if pct := pctSum(propType); pct != 0 {
			return int(math.Round(combined * (1.0 + pct/100.0)))
		}
		return int(math.Round(combined))
	}
	c.MaxHP = applyFlatAndPct(c.MaxHP, PropMaxHP)
	c.MaxMP = applyFlatAndPct(c.MaxMP, PropMaxMP)
	c.MaxSP = applyFlatAndPct(c.MaxSP, PropMaxSP)
	c.Attack = applyFlatAndPct(c.Attack, PropAttack)
	c.MagicAttack = applyFlatAndPct(c.MagicAttack, PropMagicAttack)
	c.Defense = applyFlatAndPct(c.Defense, PropDefense)
	c.MagicDefense = applyFlatAndPct(c.MagicDefense, PropMagicDef)
	c.Speed = applyFlatAndPct(c.Speed, PropSpeed)

	for propType, value := range bonuses.Float {
		if propType == PropCriticalDamage {
			continue
		}
		c.addFloatBonus(propType, value)
	}

	baseCritBonus := float64(CriticalDamageBonus(c.CriticalDmg))
	exactCritBonus := baseCritBonus + critDmgBonus + bonuses.FinalAdds[71]
	c.CriticalDmg = BaseCriticalDamagePercent + int(math.Round(exactCritBonus))

	c.syncFinalFields()
	c.FinalCriticalDamage = exactCritBonus
	c.FinalHit = exactHit
	c.FinalDodge = exactDodge
	c.FinalCritical = exactCritical
	applyFinalAdds(c, bonuses)
	if c.MaxHP > 0 && c.CurrentHP > c.MaxHP {
		c.CurrentHP = c.MaxHP
	}
}

func applyFinalAdds(c *Character, bonuses EquipmentStatBonuses) {
	for rawPropID, value := range bonuses.FinalAdds {
		switch rawPropID {
		case 8, 9, 13, 71:
			continue
		case 14:
			c.FinalDefy += value
		case finalAddLuck:
			c.FinalLuck += int(math.Round(value))
		case 31:
			c.FinalResiCritical += value
		case 34:
			c.FinalRebornRate += value
		case 61:
			c.FinalResiDefy += value
		}
	}
}

func (c *Character) addFlatBonus(propType, value int) {
	switch propType {
	case PropMaxHP:
		c.MaxHP += value
	case PropMaxMP:
		c.MaxMP += value
	case PropMaxSP:
		c.MaxSP += value
	case PropAttack:
		c.Attack += value
	case PropMagicAttack:
		c.MagicAttack += value
	case PropDefense:
		c.Defense += value
	case PropMagicDef:
		c.MagicDefense += value
	case PropHit:
		c.Hit += value
	case PropDodge:
		c.Dodge += value
	case PropCounter:
		c.FinalCounter += float64(value)
	case PropSpeed:
		c.Speed += value
	case PropCombo:
		c.FinalCombo += float64(value)
	case PropCritical:
		c.Critical += value
	case PropRebornRate:
		c.FinalRebornRate += float64(value)
	default:
		if UsesFloatBonus(propType) {
			c.addFloatBonus(propType, float64(value))
		}
	}
}

func (c *Character) addFloatBonus(propType int, value float64) {
	switch propType {
	case PropDefy:
		c.FinalDefy += value
	case PropResiCritical:
		c.FinalResiCritical += value
	case PropDebuffHit:
		c.FinalDebuffSuccRate += value
	case PropDebuffResist:
		c.FinalDebuffResiRate += value
	case PropFinalPhysReduce:
		c.FinalPraDef += value
	case PropFinalMagicReduce:
		c.FinalPraMagDef += value
	case PropResiDefy:
		c.FinalResiDefy += value
	case PropFinalPhysBonus:
		c.FinalEnhPhyHurt += value
	case PropFinalMagicBonus:
		c.FinalEnhMagicHurt += value
	case PropCriticalDamage:
		c.FinalCriticalDamage += value
		c.CriticalDmg = BaseCriticalDamagePercent + int(math.Round(c.FinalCriticalDamage))
	case PropBreakReborn:
		c.FinalBreakReborn += value
	case PropResiDizzy:
		c.FinalResiDizzy += value
	case PropResiConfusion:
		c.FinalResiConfusion += value
	case PropResiSleep:
		c.FinalResiSleep += value
	case PropResiPoison:
		c.FinalResiPoison += value
	case PropResiLight:
		c.FinalResiLight += value
	case PropResiRage:
		c.FinalResiRage += value
	case PropDizzy:
		c.FinalDizzy += value
	case PropConfusion:
		c.FinalConfusion += value
	case PropSleep:
		c.FinalSleep += value
	case PropPoison:
		c.FinalPoison += value
	case PropLight:
		c.FinalLight += value
	case PropRage:
		c.FinalRage += value
	case PropReduceHurt1:
		c.FinalReduceHurt1 += value
	case PropReduceHurt2:
		c.FinalReduceHurt2 += value
	case PropRebornRate:
		c.FinalRebornRate += value
	}
}

func (c *Character) syncFinalFields() {
	c.FinalStrength = c.Strength + c.AptStrength
	c.FinalAgility = c.Agility + c.AptAgility
	c.FinalStamina = c.Stamina + c.AptStamina
	c.FinalIntelligence = c.Intelligence + c.AptIntelligence
	c.FinalEnergy = c.Spirit + c.AptEnergy

	c.FinalHp = float64(c.MaxHP)
	c.FinalMp = c.MaxMP
	c.FinalSp = c.MaxSP
	c.FinalAttack = float64(c.Attack)
	c.FinalMAttack = float64(c.MagicAttack)
	c.FinalDefence = float64(c.Defense)
	c.FinalMDefence = float64(c.MagicDefense)
	c.FinalHit = float64(c.Hit)
	c.FinalDodge = float64(c.Dodge)
	c.FinalCritical = float64(c.Critical)
	c.FinalCriticalDamage = float64(CriticalDamageBonus(c.CriticalDmg))
	c.FinalSpeed = float64(c.Speed)
}

func MakerSetBonuses(qualityType int) (hpPct, attackPct, magicAttackPct int) {
	switch qualityType {
	case 10:
		return 10, 2, 2
	case 11:
		return 10, 5, 5
	case 15:
		return 16, 8, 8
	case 16:
		return 30, 15, 15
	case 20:
		return 40, 20, 20
	default:
		return 0, 0, 0
	}
}

func applyPct(base, pct int) int {
	return base + (base * pct / 100)
}
