// FIX_62 Priest (class 3) skill profiles: C1 (Thần Thánh Tịnh Hóa (!), Phục Sinh Thuật (!), Nguyên Quang Dũng Động)
// and C2 (Hộ Thân Pháp, Cuồng Bạo Chi Hồn, Thiên Bích Chúc Phúc + Áo Nghĩa, Sinh Mệnh Chúc Phúc).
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
		buffID, resistVal := 30301+i, resistBuff[i]
		registerClassSkill(30501+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:          combat.ClassSkillCleanse,
				Target:        combat.TargetTeam,
				MPCost:        tpl.UseMP,
				CleanseChance: rate,
				CleanseLimit:  0,
				Buff: &combat.BuffSpec{
					ID:    buffID,
					Name:  "Chăm Sóc",
					Props: []combat.BuffProp{{ID: 58, Value: resistVal}},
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
					Percent: true,
					Props:   []combat.BuffProp{{ID: 15, Value: 30}, {ID: 16, Value: 30}},
				},
				BuffRate:   100,
				BuffRounds: 1,
			}
		})
	}

	surgeWeights := [10][3]float64{
		{40, 5, 0}, {60, 5, 0}, {80, 5, 0}, {85, 15, 0}, {65, 25, 10},
		{30, 60, 10}, {10, 55, 35}, {65, 25, 10}, {30, 50, 20}, {0, 60, 40},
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

	shieldBuffs := [10]int{745, 753, 754, 755, 756, 757, 758, 759, 760, 761}
	shieldHits := [10]int{2, 2, 2, 2, 2, 3, 3, 3, 3, 3}
	for i := 0; i < 10; i++ {
		bID, hits, mpPct := shieldBuffs[i], shieldHits[i], float64(14+i)
		registerClassSkill(1933+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:                         bID,
					Name:                       "Thánh Thuẫn",
					ShieldHits:                 hits,
					PhysicalHitHealCasterMPPct: mpPct,
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
	}

	for i := 0; i < 10; i++ {
		atk := float64(10 + i*10)
		def := -float64(15 + i*5)
		per := 0.1 * float64(i+1)
		registerClassSkill(1967+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:                   combat.ClassSkillBerserkSoul,
				Target:                 combat.TargetTeam,
				MPCost:                 tpl.UseMP,
				BerserkPerAllyPen:      per,
				BerserkPerAllyResiDefy: per,
				BerserkPerAllyResiCrit: per * 2,
				BerserkPerAllyDmgPct:   per,
				Buff: &combat.BuffSpec{
					ID:      240 + i,
					Name:    "Cuồng Bạo Chi Hồn",
					Percent: true,
					Props:   []combat.BuffProp{{ID: 4, Value: atk}, {ID: 5, Value: atk}, {ID: 6, Value: def}, {ID: 7, Value: def}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 3),
			}
		})
	}

	for _, d := range []struct {
		id, buffID int
		pct        float64
	}{{3390, 837, 19}, {3391, 845, 30}, {3392, 846, 50}, {3407, 846, 50}} {
		def := d
		registerClassSkill(def.id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:                        def.buffID,
					Name:                      "Thiên Bích Chúc Phúc",
					AbsorbPhysicalCasterMPPct: def.pct,
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	hpBoosts := [10]float64{4, 6, 8, 10, 13, 16, 19, 22, 26, 30}
	for i := 0; i < 10; i++ {
		v := hpBoosts[i]
		registerClassSkill(6077+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      2561 + i,
					Name:    "Sinh Mệnh Chúc Phúc",
					Percent: true,
					Props:   []combat.BuffProp{{ID: 1, Value: v}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 5),
			}
		})
	}
}
