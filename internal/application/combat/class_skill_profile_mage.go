// FIX_62 Mage (class 4) skill profiles: C1 (Nguyên Tố Tịnh Hóa) and C2 (Linh Năng Minh Mẫn + Áo Nghĩa, Ly Tử Ngoại Xác).
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	elemChances := [10]float64{20, 25, 30, 35, 40, 35, 40, 45, 50, 55}
	elemRounds := [10]int{3, 3, 3, 3, 3, 4, 4, 4, 4, 4}
	for i := 0; i < 10; i++ {
		buffID, chance, rounds := 2631+i, elemChances[i], elemRounds[i]
		registerClassSkill(6147+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:             buffID,
					Name:           "Nguyên Tố Tịnh Hóa",
					CleansePerTurn: chance,
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, rounds),
			}
		})
	}

	for _, d := range []struct {
		id, buffID int
		matk, crit float64
	}{{3432, 851, 30, 7}, {3433, 848, 50, 10}, {3408, 848, 50, 10}} {
		def := d
		registerClassSkill(def.id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      def.buffID,
					Name:    "Linh Năng Minh Mẫn",
					Percent: true,
					Props:   []combat.BuffProp{{ID: 5, Value: def.matk}, {ID: 13, Value: def.crit}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	rebornVals := [10]float64{1, 2, 2, 2, 3, 3, 3, 4, 4, 5}
	for i := 0; i < 10; i++ {
		v := rebornVals[i]
		registerClassSkill(6157+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      2641 + i,
					Name:    "Ly Tử Ngoại Xác",
					Percent: true,
					Props:   []combat.BuffProp{{ID: 34, Value: v}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 5),
			}
		})
	}
}
