// FIX_62(C1) Hunter class skill profiles: Khẩn Cấp Bao Trát (!), Kích Tâm Thuật (!), and Tấn Tiệp Thủ Hộ (!).
// Numbers match data.data_tbl_skill and data.data_tbl_buff.
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	healBase := [10]float64{23, 26, 29, 32, 35, 38, 41, 44, 47, 50}
	healUp := [10]float64{23, 26, 29, 32, 35, 38, 41, 44, 47, 50}
	cleanseUp := [10]float64{55, 60, 65, 70, 75, 80, 85, 90, 95, 100}
	revivePcts := [10]float64{10, 15, 20, 25, 30, 35, 40, 45, 50, 55}

	for i := 0; i < 10; i++ {
		hBase := healBase[i]
		registerClassSkill(2124+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:         combat.ClassSkillHealCleanse,
				Target:       combat.TargetSelfPet,
				MPCost:       tpl.UseMP,
				HealMaxHPPct: hBase,
			}
		})
		hUp := healUp[i]
		cUp := cleanseUp[i]
		registerClassSkill(50201+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:          combat.ClassSkillHealCleanse,
				Target:        combat.TargetSelfPet,
				MPCost:        tpl.UseMP,
				HealMaxHPPct:  hUp,
				CleanseChance: cUp,
				CleanseLimit:  1,
			}
		})
		rPct := revivePcts[i]
		registerClassSkill(2185+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:        combat.ClassSkillRevive,
				Target:      combat.TargetSelfPet,
				MPCost:      tpl.UseMP,
				ReviveHPPct: rPct,
			}
		})
		registerClassSkill(50401+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:        combat.ClassSkillRevive,
				Target:      combat.TargetSelfPet,
				MPCost:      tpl.UseMP,
				ReviveHPPct: rPct,
				Buff: &combat.BuffSpec{
					ID:      50201,
					Name:    "Khích lệ",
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

	petGuardProps := []combat.BuffProp{
		{ID: 11, Value: 50},
		{ID: 13, Value: 20},
		{ID: 4, Value: 100},
		{ID: 5, Value: 100},
		{ID: 15, Value: 30},
		{ID: 16, Value: 30},
	}
	registerClassSkill(3426, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		return &combat.ClassSkillProfile{
			Mode:                    combat.ClassSkillBuff,
			Target:                  combat.TargetSelfPet,
			MPCost:                  tpl.UseMP,
			TargetSacrificeMaxHPPct: 30,
			Buff: &combat.BuffSpec{
				ID:      839,
				Name:    "Đấu Chí Ngang Dương",
				Status:  combat.StatusNormal,
				Percent: true,
				Harmful: false,
				Props:   append([]combat.BuffProp(nil), petGuardProps...),
			},
			BuffRate:   100,
			BuffRounds: 3,
		}
	})
	registerClassSkill(50601, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		return &combat.ClassSkillProfile{
			Mode:                    combat.ClassSkillBuff,
			Target:                  combat.TargetSelfPet,
			MPCost:                  tpl.UseMP,
			TargetSacrificeMaxHPPct: 30,
			Buff: &combat.BuffSpec{
				ID:      50401,
				Name:    "Chiến Thú Cuồng Bạo",
				Status:  combat.StatusNormal,
				Percent: true,
				Harmful: false,
				Props:   append([]combat.BuffProp(nil), petGuardProps...),
			},
			BuffRate:   100,
			BuffRounds: 3,
		}
	})
}
