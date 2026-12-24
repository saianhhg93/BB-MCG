// Final-damage, resistance and debuff props of passive skills (Thánh Thú Bảo Hộ and similar): whole percent points
// added to the same properties the pet's gear uses. Skill props 31 and 32 are numbered 27 and 28 there.
package pet

var skillFinalPropIDs = map[int]int{31: 27, 32: 28, 59: 59, 60: 60, 61: 61, 62: 62, 63: 63}

func IsSkillFinalProp(propID int) bool {
	return skillFinalPropIDs[propID] > 0
}

func (p *Pet) applySkillFinalBonuses() {
	for skillProp, propID := range skillFinalPropIDs {
		if value := p.skillBonuses.Direct[skillProp]; value != 0 {
			key := petFloatPropertyKey(propID)
			p.Property[key] = petStatNumberValue(p.Property[key]) + value
		}
	}
}
