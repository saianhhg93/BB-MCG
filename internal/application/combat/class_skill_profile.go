// Registry attaching FIX_62 (C1, C2, C3) ClassSkillProfile definitions to SkillInfo by exact skill ID.
// Keeps non-profiled skills, creatures, pets, and divine artifact skills on their existing execution paths.
package combat

import (
	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

type classSkillBuilder func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile

var classSkillRegistry = map[int]classSkillBuilder{}

func registerClassSkill(id int, fn classSkillBuilder) {
	classSkillRegistry[id] = fn
}

func skillBuffRate(tpl *gamedatamodels.SkillTemplate, fallback float64) float64 {
	if tpl != nil && tpl.BuffRate > 0 {
		return tpl.BuffRate
	}
	return fallback
}

func skillBuffRounds(tpl *gamedatamodels.SkillTemplate, fallback int) int {
	if tpl != nil && tpl.BuffRound > 0 {
		return int(tpl.BuffRound)
	}
	return fallback
}

func cloneBuffSpec(manager *gamedata.Manager, spec *combat.BuffSpec) *combat.BuffSpec {
	if spec == nil {
		return nil
	}
	copied := *spec
	if len(spec.Props) > 0 {
		copied.Props = append([]combat.BuffProp(nil), spec.Props...)
	}
	copied.HasIcon = copied.ID > 0 && clientsKnowBuff(copied.ID) && (manager == nil || manager.GetBuff(copied.ID) != nil)
	return &copied
}

func attachClassProfile(manager *gamedata.Manager, info *combat.SkillInfo, tpl *gamedatamodels.SkillTemplate) {
	if info == nil || tpl == nil || int(tpl.UseEnv) == 5 || int(tpl.Kind) == 2 {
		return
	}
	builder, ok := classSkillRegistry[int(tpl.ID)]
	if !ok {
		return
	}
	profile := builder(tpl)
	if profile == nil {
		return
	}
	profile.Buff = cloneBuffSpec(manager, profile.Buff)
	profile.SelfDebuffAfter = cloneBuffSpec(manager, profile.SelfDebuffAfter)
	info.Class = profile
}
