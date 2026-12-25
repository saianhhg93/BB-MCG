// FIX_62 Musician (class 2) skill profiles: C1 (Khinh Nhu Chi Âm) and C2 (Lạc Kích, Tứ Diện Sở Ca (!),
// Thôi Miên Khúc!, Điệp Khúc Miên Hoa (!), Thích Đạp Chi Âm (!), Tiết Tấu Chưởng Khống, Tà Năng Kết Giới,
// Lạc Phù Kết Giới, Tiếng Ca Mỹ Nhân Ngư).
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

	lacIDs := [10]int{2002, 2003, 2004, 2005, 2006, 2007, 2008, 2009, 2011, 2010}
	lacMults := [10]float64{0.55, 0.65, 0.75, 0.90, 1.05, 1.20, 1.35, 1.55, 1.75, 1.95}
	lacSpirit := [10]float64{0.60, 0.70, 0.90, 1.10, 1.40, 1.80, 2.30, 2.90, 3.60, 4.20}
	for i := 0; i < 10; i++ {
		buffID, mult, sp := 317+i, lacMults[i], lacSpirit[i]
		registerClassSkill(lacIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:       combat.ClassSkillDamage,
				Target:     combat.TargetEnemy,
				MPCost:     tpl.UseMP,
				DamageMult: mult,
				Buff: &combat.BuffSpec{
					ID:             buffID,
					Name:           "Lưu Huyết",
					Status:         combat.StatusNormal,
					Harmful:        true,
					TickSpiritMult: -sp,
				},
				BuffRate:   skillBuffRate(tpl, 36),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	tuIDs := [10]int{2652, 2023, 2024, 2025, 2026, 2027, 2028, 2029, 2030, 2031}
	tuMults := [10]float64{0.35, 0.40, 0.45, 0.55, 0.32, 0.38, 0.45, 0.55, 0.40, 0.48}
	tuMDef := [10]float64{-15, -20, -24, -29, -33, -42, -51, -65, -78, -92}
	for i := 0; i < 10; i++ {
		buffID, mult, md := 172+i, tuMults[i], tuMDef[i]
		registerClassSkill(tuIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:       combat.ClassSkillDamage,
				Target:     combat.TargetEnemy,
				MPCost:     tpl.UseMP,
				DamageMult: mult,
				Buff: &combat.BuffSpec{
					ID:      buffID,
					Name:    "Suy Nhược",
					Status:  combat.StatusNormal,
					Percent: true,
					Harmful: true,
					Props:   []combat.BuffProp{{ID: 7, Value: md}},
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
		red := -float64((i + 1) * 4)
		registerClassSkill(20101+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:       combat.ClassSkillDamage,
				Target:     combat.TargetEnemy,
				MPCost:     tpl.UseMP,
				DamageMult: mult,
				Buff: &combat.BuffSpec{
					ID:      20101 + i,
					Name:    "Uể Oải",
					Status:  combat.StatusNormal,
					Percent: true,
					Harmful: true,
					Props:   []combat.BuffProp{{ID: 15, Value: red}, {ID: 16, Value: red}},
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 1),
			}
		})
	}

	for i := 0; i < 10; i++ {
		registerClassSkill(20201+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      16,
					Name:    "Hôn Mê",
					Status:  combat.StatusSleep,
					Harmful: true,
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	diepIDs := [10]int{2043, 2046, 2047, 2048, 2049, 2050, 2051, 2052, 2053, 2054}
	diepBuffs := [10]int{121, 122, 123, 124, 125, 126, 127, 128, 359, 130}
	diepAtk := [10]float64{-15, -20, -24, -29, -33, -42, -51, -65, -78, -92}
	for i := 0; i < 10; i++ {
		bID, aVal := diepBuffs[i], diepAtk[i]
		registerClassSkill(diepIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      bID,
					Name:    "Thất Lực",
					Status:  combat.StatusNormal,
					Percent: true,
					Harmful: true,
					Props:   []combat.BuffProp{{ID: 4, Value: aVal}},
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 3),
			}
		})
		upAtk := -float64(35 + i*5)
		registerClassSkill(20301+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      20201 + i,
					Name:    "Mất Sức",
					Status:  combat.StatusNormal,
					Percent: true,
					Harmful: true,
					Props:   []combat.BuffProp{{ID: 4, Value: upAtk}, {ID: 5, Value: upAtk}},
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	thichBuffs := [10]int{537, 530, 531, 532, 533, 534, 535, 536, 538, 539}
	thichVal := [10]float64{-10, -13, -16, -19, -22, -28, -34, -43, -48, -53}
	for i := 0; i < 10; i++ {
		bID, v := thichBuffs[i], thichVal[i]
		registerClassSkill(2078+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      bID,
					Name:    "Thích Đạp Chi Âm",
					Status:  combat.StatusNormal,
					Percent: true,
					Harmful: true,
					Props:   []combat.BuffProp{{ID: 9, Value: v}, {ID: 11, Value: v}, {ID: 6, Value: v}, {ID: 7, Value: v}},
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 3),
			}
		})
		resDrop := -float64((i + 1) * 3)
		registerClassSkill(20501+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      20301 + i,
					Name:    "Truyền Âm",
					Status:  combat.StatusNormal,
					Harmful: true,
					Props:   []combat.BuffProp{{ID: 58, Value: resDrop}},
				},
				BuffRate:   skillBuffRate(tpl, 0),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	tietAtk := [10]float64{10, 12, 14, 18, 22, 28, 34, 42, 50, 58}
	tietDef := [10]float64{5, 6, 7, 9, 11, 14, 17, 21, 25, 29}
	for i := 0; i < 10; i++ {
		a, d := tietAtk[i], tietDef[i]
		registerClassSkill(2057+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      392 + i,
					Name:    "Tiết Tấu Chưởng Khống",
					Status:  combat.StatusNormal,
					Percent: true,
					Props:   []combat.BuffProp{{ID: 4, Value: a}, {ID: 5, Value: a}, {ID: 6, Value: d}, {ID: 7, Value: d}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
	}

	for _, d := range []struct {
		id, buffID int
		def        float64
	}{{3430, 843, 30}, {3431, 844, 50}, {3406, 844, 50}} {
		def := d
		registerClassSkill(def.id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      def.buffID,
					Name:    "Tà Năng Kết Giới",
					Status:  combat.StatusNormal,
					Percent: true,
					Props:   []combat.BuffProp{{ID: 6, Value: def.def}, {ID: 7, Value: def.def}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	lacPhu := [10]float64{6, 8, 10, 12, 12, 14, 16, 18, 18, 20}
	lacPhuRounds := [10]int{2, 2, 2, 2, 3, 3, 3, 3, 4, 4}
	for i := 0; i < 10; i++ {
		v, r := lacPhu[i], lacPhuRounds[i]
		registerClassSkill(6117+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      2601 + i,
					Name:    "Lạc Phù Kết Giới",
					Status:  combat.StatusNormal,
					Percent: true,
					Props:   []combat.BuffProp{{ID: 16, Value: v}},
				},
				BuffRate:   skillBuffRate(tpl, 80),
				BuffRounds: skillBuffRounds(tpl, r),
			}
		})
	}

	for i := 0; i < 10; i++ {
		rate := float64(45 + i*3)
		registerClassSkill(6107+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetEnemy,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      2591 + i,
					Name:    "Tiếng Ca Mỹ Nhân Ngư",
					Status:  combat.StatusSleep,
					Harmful: true,
				},
				BuffRate:   skillBuffRate(tpl, rate),
				BuffRounds: skillBuffRounds(tpl, 1),
			}
		})
	}
}
