// What the guarding fairy gives its owner: the five attributes the "Hiệu quả" panel shows and its passive skills
// (TBL_SKILL kind 2), whose numbers are the prop columns of their buff row (percent of the owner's own stat).
// Active skills are cast in battle instead, see combat/fairy_skills.go.
package statfeature

import (
	domainchar "mcgame-server/internal/domain/character"
	domainfairy "mcgame-server/internal/domain/fairy"
)

const passiveSkillKind = 2

func (s *Service) applyFairyBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 {
		return
	}
	guard := domainfairy.GuardOf(state)
	if guard == nil {
		return
	}
	bonuses.AddFlat(domainchar.PropStrength, guard.Attributes.Strength)
	bonuses.AddFlat(domainchar.PropAgility, guard.Attributes.Agility)
	bonuses.AddFlat(domainchar.PropStamina, guard.Attributes.Stamina)
	bonuses.AddFlat(domainchar.PropIntelligence, guard.Attributes.Intelligence)
	bonuses.AddFlat(domainchar.PropSpirit, guard.Attributes.Spirit)
	if s.gameDataManager == nil {
		return
	}
	for _, id := range guard.SkillIDs {
		skill := s.gameDataManager.GetSkill(id)
		if skill == nil || int(skill.Kind) != passiveSkillKind {
			continue
		}
		applyCharacterBuffTemplate(bonuses, s.gameDataManager.GetBuff(int(skill.BuffID)))
	}
}
