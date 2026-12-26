// FIX_75 Part E (D1 = a): builds CreatureDebuff from data_tbl_buff for pure debuff skills
// (type 6, enemy target, real harmful effect) whose existing keyword status was missing or wrong.
package combat

import (
	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func attachCreatureDebuff(manager *gamedata.Manager, info *combat.SkillInfo, tpl *gamedatamodels.SkillTemplate) {
	if manager == nil || info == nil || tpl == nil {
		return
	}
	if int(tpl.Kind) == 2 || int(tpl.Type) != gamedataTypeStateAdd {
		return
	}
	if !isEnemySkillTarget(int(tpl.TargetType)) || int(tpl.BuffID) <= 0 {
		return
	}
	row := manager.GetBuff(int(tpl.BuffID))
	if row == nil {
		return
	}
	spec := buildBuffSpec(row, int(tpl.Level))
	if spec == nil || !spec.Harmful || !creatureDebuffHasRealEffect(spec) {
		return
	}
	if info.BuffEffect != combat.StatusNormal && info.BuffEffect == spec.Status {
		return
	}
	info.CreatureDebuff = spec
}

func isEnemySkillTarget(targetType int) bool {
	switch targetType {
	case 4, 5, 6, 7, 11:
		return true
	default:
		return false
	}
}

func creatureDebuffHasRealEffect(spec *combat.BuffSpec) bool {
	return spec.Status != combat.StatusNormal ||
		len(spec.Props) > 0 ||
		spec.HasTick() ||
		spec.Taunt ||
		spec.NoHeal
}
