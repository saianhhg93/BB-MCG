// FIX_62(C1) Warrior and Musician class skill profiles: Khinh Nhu Chi Âm (Q3: target loses MP only, no caster gain),
// Nộ Lôi Chiến, Xung Kích (HP cost), and Hậu Phát Chế Nhân (HP cost).
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	drainTarget := [10]float64{5, 6, 7, 9, 11, 14, 17, 21, 25, 29}
	drainCaster := [10]float64{3, 3, 4, 5, 6, 7, 9, 11, 13, 15}
	drainKeep := [10]float64{7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	for i := 0; i < 10; i++ {
		tPct, cPct, kPct := drainTarget[i], drainCaster[i], drainKeep[i]
		registerClassSkill(2012+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:                 combat.ClassSkillDrainMP,
				Target:               combat.TargetEnemy,
				MPCost:               tpl.UseMP,
				DrainTargetMPPct:     tPct,
				DrainCasterMPPct:     cPct,
				DrainKeepTargetMPPct: kPct,
			}
		})
	}

	registerClassSkill(60601, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		return &combat.ClassSkillProfile{
			Mode:   combat.ClassSkillBuff,
			Target: combat.TargetTeam,
			MPCost: tpl.UseMP,
			Buff: &combat.BuffSpec{
				ID:      60201,
				Name:    "Cuồng Nộ",
				Status:  combat.StatusNormal,
				Percent: true,
				Harmful: false,
				Props:   []combat.BuffProp{{ID: 4, Value: 15}, {ID: 14, Value: 5}, {ID: 13, Value: 10}},
			},
			BuffRate:   100,
			BuffRounds: 2,
		}
	})

	for id := 1726; id <= 1735; id++ {
		registerClassSkill(id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillDamageWithHPCost,
				HPCost: tpl.UseHP,
			}
		})
	}
	for id := 1746; id <= 1755; id++ {
		registerClassSkill(id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillDamageWithHPCost,
				HPCost: tpl.UseHP,
			}
		})
	}
}
