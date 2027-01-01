// Skills of the Sky Park monsters (71055-71079) whose effect the data states only in words.
//
// 71062, 71071 and 71078 poison for 20% of the current HP per turn: the skill text says 20% while the shared buff text says 40%,
// and the skill text is the one players see. 71065 lowers magic attack with buff 137. 71069 knocks one target out.
// 71068 hits for 10%, below the smallest share the general text reader accepts.
// 71061, 71074 and 71077 heal by 160% of the healing power, 71066 heals the caster by 30% of maximum HP.
package combat

import (
	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

const (
	skyParkPoisonPct     = -20
	skyParkHealPower     = 1.6
	skyParkSelfHealPct   = 30
	skyParkKnockOutTimes = 100
	skyParkFeebleTimes   = 0.1
)

func attachSkyParkSkill(manager *gamedata.Manager, info *combat.SkillInfo, tpl *gamedatamodels.SkillTemplate) {
	switch int(tpl.ID) {
	case 71062, 71065, 71071, 71078:
		row := manager.GetBuff(int(tpl.BuffID))
		if row == nil {
			return
		}
		spec := buildBuffSpec(row, int(tpl.Level))
		if spec.Status == combat.StatusPoison {
			spec.TickMaxHPPct, spec.TickCurHPPct = 0, skyParkPoisonPct
		}
		spec.Harmful = true
		info.CreatureDebuff = spec
	case 71068:
		info.Template.Multiplier = skyParkFeebleTimes
	case 71069:
		info.Template.Multiplier = skyParkKnockOutTimes
	case 71061, 71077:
		info.Template.Multiplier = skyParkHealPower
	case 71074:
		info.Template.Multiplier = skyParkHealPower
		info.AreaType = combat.AreaRandom
	case 71066:
		info.HealMaxHPPct = skyParkSelfHealPct
		info.CombatTarget = combat.TargetSelf
	}
}
