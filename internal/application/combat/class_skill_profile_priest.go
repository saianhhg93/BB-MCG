// FIX_62(C1) Priest class skill profiles: Thần Thánh Tịnh Hóa (!), Phục Sinh Thuật (!),
// Nguyên Quang Dũng Động, and Nguyên Tố Tịnh Hóa. Numbers match data.data_tbl_skill and data.data_tbl_buff.
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	cleanseRates := [10]float64{50, 75, 100, 50, 75, 100, 50, 75, 100, 50}
	resistBuff := [10]float64{1, 2, 3, 4, 5, 6, 7, 8, 10, 12}
	for i := 0; i < 10; i++ {
		rate := cleanseRates[i]
		registerClassSkill(1943+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:          combat.ClassSkillCleanse,
				Target:        combat.TargetTeam,
				MPCost:        tpl.UseMP,
				CleanseChance: rate,
				CleanseLimit:  0,
			}
		})
		buffID := 30301 + i
		resistVal := resistBuff[i]
		registerClassSkill(30501+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:          combat.ClassSkillCleanse,
				Target:        combat.TargetTeam,
				MPCost:        tpl.UseMP,
				CleanseChance: rate,
				CleanseLimit:  0,
				Buff: &combat.BuffSpec{
					ID:      buffID,
					Name:    "Chăm Sóc",
					Status:  combat.StatusNormal,
					Harmful: false,
					Props:   []combat.BuffProp{{ID: 58, Value: resistVal}},
				},
				BuffRate:   100,
				BuffRounds: 2,
			}
		})
	}

	revivePcts := [10]float64{10, 15, 20, 25, 30, 40, 50, 60, 70, 80}
	for i := 0; i < 10; i++ {
		pct := revivePcts[i]
		registerClassSkill(1955+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:        combat.ClassSkillRevive,
				Target:      combat.TargetTeam,
				MPCost:      tpl.UseMP,
				ReviveHPPct: pct,
			}
		})
		registerClassSkill(30601+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:        combat.ClassSkillRevive,
				Target:      combat.TargetTeam,
				MPCost:      tpl.UseMP,
				ReviveHPPct: pct,
				Buff: &combat.BuffSpec{
					ID:      30401,
					Name:    "Chuộc Tội",
					Status:  combat.StatusNormal,
					Percent: true,
					Harmful: false,
					Props:   []combat.BuffProp{{ID: 15, Value: 30}, {ID: 16, Value: 30}},
				},
				BuffRate:   100,
				BuffRounds: 1,
			}
		})
	}

	surgeWeights := [10][3]float64{
		{40, 5, 0},
		{60, 5, 0},
		{80, 5, 0},
		{85, 15, 0},
		{65, 25, 10},
		{30, 60, 10},
		{10, 55, 35},
		{65, 25, 10},
		{30, 50, 20},
		{0, 60, 40},
	}
	for i := 0; i < 10; i++ {
		weights := surgeWeights[i]
		registerClassSkill(6067+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:                combat.ClassSkillCleanse,
				Target:              combat.TargetTeam,
				MPCost:              tpl.UseMP,
				CleanseCountWeights: weights,
			}
		})
	}

	elemChances := [10]float64{20, 25, 30, 35, 40, 35, 40, 45, 50, 55}
	elemRounds := [10]int{3, 3, 3, 3, 3, 4, 4, 4, 4, 4}
	for i := 0; i < 10; i++ {
		buffID := 2631 + i
		chance := elemChances[i]
		rounds := elemRounds[i]
		registerClassSkill(6147+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:             buffID,
					Name:           "Nguyên Tố Tịnh Hóa",
					Status:         combat.StatusNormal,
					Harmful:        false,
					CleansePerTurn: chance,
				},
				BuffRate:   100,
				BuffRounds: rounds,
			}
		})
	}
}
