// Client element advantage table (7x7: 0 neutral, 1 Light, 2 Dark, 3 Wind, 4 Earth, 5 Water, 6 Fire),
// two-step combat multiplier, and sublimation element increase/reduction application.
package combat

import (
	domainelement "mcgame-server/internal/domain/element"
	"mcgame-server/internal/domain/skill"
)

var elementAdvantageTable = [7][7]float64{
	{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
	{1.0, 1.0, 1.3, 0.9, 0.9, 0.9, 0.9},
	{1.0, 0.7, 1.0, 1.1, 1.1, 1.1, 1.1},
	{1.0, 1.1, 0.9, 1.0, 1.2, 1.0, 0.8},
	{1.0, 1.1, 0.9, 0.8, 1.0, 1.2, 1.0},
	{1.0, 1.1, 0.9, 1.0, 0.8, 1.0, 1.2},
	{1.0, 1.1, 0.9, 1.2, 1.0, 0.8, 1.0},
}

func NormalizeElementID(id int) int {
	return domainelement.NormalizeClientElementID(id)
}

func ElementAdvantageMultiplier(attackerElement, defenderElement int) float64 {
	atk := NormalizeElementID(attackerElement)
	def := NormalizeElementID(defenderElement)
	return elementAdvantageTable[atk][def]
}

func ComputeCombatElementMultiplier(attacker, defender *Participant, sk *skill.SkillTemplate) float64 {
	atkElem := 0
	if attacker != nil {
		atkElem = NormalizeElementID(attacker.Element)
	}
	defElem := 0
	if defender != nil {
		defElem = NormalizeElementID(defender.Element)
	}
	skillElem := 0
	if sk != nil && sk.SkillType == skill.SkillTypeMagic {
		skillElem = NormalizeElementID(sk.Element)
	}

	step1 := 1.0
	if skillElem > 0 {
		step1 = ElementAdvantageMultiplier(skillElem, defElem)
	}

	inc := 0.0
	if defElem > 0 && attacker != nil {
		inc = attacker.SublimeElemBonus[defElem]
	}

	attackElem := skillElem
	if attackElem == 0 {
		attackElem = atkElem
	}
	red := 0.0
	if attackElem > 0 && defender != nil {
		red = clampFloat(defender.SublimeElemReduce[attackElem], 0, MaxReduceHurtPercent)
	}

	sublimeMod := (1.0 + inc) * (1.0 - red)
	step2 := ElementAdvantageMultiplier(atkElem, defElem)
	return step1 * sublimeMod * step2
}
