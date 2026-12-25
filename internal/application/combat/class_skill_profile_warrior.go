// FIX_62 Warrior (class 1) skill profiles: C1 (Xung Kích, Hậu Phát Chế Nhân) and C2 (Phòng Ngự (!), Hộ Vệ (!),
// Kinh Nhận Bích Lũy + Áo Nghĩa, Khiêu Khích, Ôm Bom Cùng Chết).
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	for id := 1726; id <= 1735; id++ {
		registerClassSkill(id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillDamageWithHPCost,
				HPCost: tpl.UseHP,
			}
		})
	}
	for _, id := range []int{1746, 1747, 1748, 1749, 1751, 1752, 1753, 1750, 1754, 1755} {
		registerClassSkill(id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillDamageWithHPCost,
				HPCost: tpl.UseHP,
			}
		})
	}

	defPhy := [10]float64{60, 90, 120, 150, 180, 210, 240, 270, 300, 330}
	defMag := [10]float64{30, 45, 60, 75, 90, 105, 120, 135, 150, 165}
	defDodge := [10]float64{-10, -15, -20, -25, -30, -35, -40, -45, -50, -55}
	defRounds := [10]int{3, 3, 3, 3, 4, 4, 4, 4, 5, 5}
	for i := 0; i < 10; i++ {
		buffID := 162 + i
		p, m, d, r := defPhy[i], defMag[i], defDodge[i], defRounds[i]
		registerClassSkill(1778+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetSelf,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      buffID,
					Name:    "Phòng Ngự Cực Hạn",
					Status:  combat.StatusNormal,
					Percent: true,
					Props:   []combat.BuffProp{{ID: 6, Value: p}, {ID: 7, Value: m}, {ID: 9, Value: d}},
				},
				BuffRate:   100,
				BuffRounds: r,
			}
		})
	}

	for i := 0; i < 10; i++ {
		buffID := 10401 + i
		spd := -float64((i + 1) * 5)
		red := float64((i + 1) * 5)
		cnt := float64(10 + i)
		registerClassSkill(10501+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetSelf,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:                buffID,
					Name:              "Thiết Bích",
					Status:            combat.StatusNormal,
					Percent:           true,
					CounterStunChance: combat.ClassSkillDefenseCounterStunChance,
					Props: []combat.BuffProp{
						{ID: 11, Value: spd},
						{ID: 15, Value: red},
						{ID: 16, Value: red},
						{ID: 9, Value: -1000},
						{ID: 10, Value: cnt},
					},
				},
				BuffRate:   100,
				BuffRounds: 3,
			}
		})
	}

	guardDef := [10]float64{-50, -40, -30, -20, -10, 0, -10, -20, -30, -40}
	guardCnt := [10]float64{0, 0, 0, 0, 0, 10, 20, 30, 40, 50}
	for i := 0; i < 10; i++ {
		d, c := guardDef[i], guardCnt[i]
		props := []combat.BuffProp{}
		if d != 0 {
			props = append(props, combat.BuffProp{ID: 6, Value: d})
		}
		if c != 0 {
			props = append(props, combat.BuffProp{ID: 10, Value: c})
		}
		registerClassSkill(1757+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillGuard,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:        1757 + i,
					Name:      "Hộ Vệ",
					Status:    combat.StatusNormal,
					Percent:   true,
					GuardAlly: true,
					Props:     props,
				},
				BuffRate:   100,
				BuffRounds: 1,
			}
		})
	}

	guardUpRed := [10]float64{2, 4, 6, 8, 10, 12, 14, 16, 18, 20}
	guardUpCnt := [10]float64{0, 0, 0, 0, 0, 10, 20, 30, 40, 50}
	for i := 0; i < 10; i++ {
		r, c := guardUpRed[i], guardUpCnt[i]
		props := []combat.BuffProp{{ID: 15, Value: r}}
		if c != 0 {
			props = append(props, combat.BuffProp{ID: 10, Value: c})
		}
		registerClassSkill(10401+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillGuard,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:        10401 + i,
					Name:      "Hộ Vệ!",
					Status:    combat.StatusNormal,
					Percent:   true,
					GuardAlly: true,
					Props:     props,
				},
				BuffRate:   100,
				BuffRounds: 1,
			}
		})
	}

	thornDefs := []struct {
		id     int
		buffID int
		capVal int
		mpMult float64
	}{
		{3421, 835, 0, 3.0},
		{3427, 841, 1500, 0},
		{3428, 842, 2500, 0},
		{3429, 842, 2500, 0},
	}
	for _, d := range thornDefs {
		def := d
		registerClassSkill(def.id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:                          def.buffID,
					Name:                        "Kinh Nhận Bích Lũy",
					Status:                      combat.StatusNormal,
					ReflectPhysicalCap:          def.capVal,
					ReflectPhysicalCasterMPMult: def.mpMult,
				},
				BuffRate:   100,
				BuffRounds: 2,
			}
		})
	}

	tauntRed := [10]float64{4, 5, 7, 8, 10, 11, 13, 14, 16, 18}
	for i := 0; i < 10; i++ {
		buffID := 2531 + i
		red := tauntRed[i]
		registerClassSkill(6047+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:           buffID,
					Name:         "Khiêu Khích",
					Status:       combat.StatusNormal,
					Harmful:      true,
					Taunt:        true,
					TauntNPCOnly: true,
					Props:        []combat.BuffProp{{ID: 15, Value: -red}, {ID: 16, Value: -red}},
				},
				BuffRate:   80,
				BuffRounds: 1,
			}
		})
	}

	bombPcts := [10]float64{4, 8, 12, 16, 20, 24, 28, 32, 36, 40}
	bombRounds := [10]int{3, 3, 3, 4, 4, 4, 4, 5, 5, 5}
	for i := 0; i < 10; i++ {
		buffID := 2541 + i
		pct, r := bombPcts[i], bombRounds[i]
		registerClassSkill(6057+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetSelf,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:                buffID,
					Name:              "Ôm Bom Cùng Chết",
					Status:            combat.StatusNormal,
					DeathBombMaxHPPct: pct,
				},
				BuffRate:   100,
				BuffRounds: r,
			}
		})
	}
}
