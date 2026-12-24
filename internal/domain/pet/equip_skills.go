// Pet skills enhanced by the pet's own gear: base skill id mapped to its purple (◆) or orange (★) version.
//
// The map is derived on every enrich from the gear in slots 7 and 8. The pet keeps learning, upgrading and storing the
// base skill; only what clients see and what battle runs is the enhanced version, so taking the gear off undoes it.
package pet

const (
	AttributeOneEquipSlot = 7
	AttributeTwoEquipSlot = 8
)

func (p *Pet) SetEquipSkills(skills map[int]int) {
	if p != nil {
		p.equipSkills = skills
	}
}

func (p *Pet) EquipSkill(baseSkillID int) int {
	if p == nil {
		return 0
	}
	return p.equipSkills[baseSkillID]
}

func (p *Pet) EquipSkills() map[int]int {
	if p == nil || len(p.equipSkills) == 0 {
		return nil
	}
	copied := make(map[int]int, len(p.equipSkills))
	for base, enhanced := range p.equipSkills {
		copied[base] = enhanced
	}
	return copied
}

func (p *Pet) EffectiveSkillID(skillID int) int {
	if enhanced := p.EquipSkill(skillID); enhanced > 0 {
		return enhanced
	}
	return skillID
}

func (p *Pet) DisplaySkillID(skillID int) int {
	return SWFSafeSkillID(p.EffectiveSkillID(skillID))
}

func (p *Pet) BattleSkillIDs() map[int]int {
	known := map[int]int{}
	if p == nil {
		return known
	}
	learned := p.LearnedSkillSlots()
	for _, skill := range learned {
		effective := p.EffectiveSkillID(skill.ID)
		known[skill.ID] = effective
		known[effective] = effective
	}
	for _, skill := range learned {
		effective := p.EffectiveSkillID(skill.ID)
		for _, id := range []int{SWFSafeSkillID(effective), SWFSafeSkillID(skill.ID), p.StoneSkill(effective)} {
			if _, taken := known[id]; !taken && id > 0 {
				known[id] = effective
			}
		}
	}
	return known
}

func EnhancesSkills(equipSlot int) bool {
	return equipSlot == AttributeOneEquipSlot || equipSlot == AttributeTwoEquipSlot
}
