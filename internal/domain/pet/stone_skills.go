// Pet skills empowered by refined energy stones: base skill id mapped to its stone version, derived on every enrich.
package pet

func (p *Pet) SetStoneSkills(skills map[int]int) {
	if p != nil {
		p.stoneSkills = skills
	}
}

func (p *Pet) StoneSkill(baseSkillID int) int {
	if p == nil {
		return 0
	}
	return p.stoneSkills[baseSkillID]
}

func (p *Pet) StoneSkills() map[int]int {
	if p == nil || len(p.stoneSkills) == 0 {
		return nil
	}
	copied := make(map[int]int, len(p.stoneSkills))
	for base, empowered := range p.stoneSkills {
		copied[base] = empowered
	}
	return copied
}

func (p *Pet) HasSkill(skillID int) bool {
	for slot := 1; skillID > 0 && slot <= TotalPetSkillSlots; slot++ {
		if p.SkillSlotValue(slot) == skillID {
			return true
		}
	}
	return false
}
