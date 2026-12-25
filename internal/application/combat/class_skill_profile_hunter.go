// FIX_62 Hunter (class 5) skill profiles: C1 (Khẩn Cấp Bao Trát (!), Kích Tâm Thuật (!), Tấn Tiệp Thủ Hộ pet)
// and C2 (Thối Độc Chi Đinh (!), Phá Giáp Kích (!), Tấn Tiệp Thủ Hộ buff, Phục Thù Đẫm Máu, Nhất Kích Phản Chiến).
// Trúng Độc! (50701..50710, kind=3) is an auxiliary trigger row and cannot be cast directly by players.
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	healPcts := [10]float64{23, 26, 29, 32, 35, 38, 41, 44, 47, 50}
	cleanseUp := [10]float64{55, 60, 65, 70, 75, 80, 85, 90, 95, 100}
	revivePcts := [10]float64{10, 15, 20, 25, 30, 35, 40, 45, 50, 55}

	for i := 0; i < 10; i++ {
		hPct, cUp, rPct := healPcts[i], cleanseUp[i], revivePcts[i]
		registerClassSkill(2124+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillHealCleanse, Target: combat.TargetSelfPet, MPCost: tpl.UseMP, HealMaxHPPct: hPct}
		})
		registerClassSkill(50201+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillHealCleanse, Target: combat.TargetSelfPet, MPCost: tpl.UseMP, HealMaxHPPct: hPct, CleanseChance: cUp, CleanseLimit: 1}
		})
		registerClassSkill(2185+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillRevive, Target: combat.TargetSelfPet, MPCost: tpl.UseMP, ReviveHPPct: rPct}
		})
		registerClassSkill(50401+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillRevive, Target: combat.TargetSelfPet, MPCost: tpl.UseMP, ReviveHPPct: rPct,
				Buff:     &combat.BuffSpec{ID: 50201, Name: "Khích lệ", Percent: true, Props: []combat.BuffProp{{ID: 15, Value: 30}, {ID: 16, Value: 30}}},
				BuffRate: 100, BuffRounds: 1,
			}
		})
	}

	petGuardProps := []combat.BuffProp{{ID: 11, Value: 50}, {ID: 13, Value: 20}, {ID: 4, Value: 100}, {ID: 5, Value: 100}, {ID: 15, Value: 30}, {ID: 16, Value: 30}}
	registerClassSkill(3426, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		return &combat.ClassSkillProfile{
			Mode: combat.ClassSkillBuff, Target: combat.TargetSelfPet, MPCost: tpl.UseMP, TargetSacrificeMaxHPPct: 30,
			Buff:     &combat.BuffSpec{ID: 839, Name: "Đấu Chí Ngang Dương", Percent: true, Props: append([]combat.BuffProp(nil), petGuardProps...)},
			BuffRate: 100, BuffRounds: 3,
		}
	})
	registerClassSkill(50601, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		return &combat.ClassSkillProfile{
			Mode: combat.ClassSkillBuff, Target: combat.TargetSelfPet, MPCost: tpl.UseMP, TargetSacrificeMaxHPPct: 30,
			Buff:     &combat.BuffSpec{ID: 50401, Name: "Chiến Thú Cuồng Bạo", Percent: true, Props: append([]combat.BuffProp(nil), petGuardProps...)},
			BuffRate: 100, BuffRounds: 3,
		}
	})

	for _, d := range []struct {
		id, buffID int
		spd, dodge float64
	}{{3434, 850, 30, 7}, {3435, 852, 50, 10}, {3409, 852, 50, 10}} {
		def := d
		registerClassSkill(def.id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillBuff, Target: combat.TargetTeam, MPCost: tpl.UseMP,
				Buff:     &combat.BuffSpec{ID: def.buffID, Name: "Tấn Tiệp Thủ Hộ", Percent: true, Props: []combat.BuffProp{{ID: 11, Value: def.spd}, {ID: 9, Value: def.dodge}}},
				BuffRate: skillBuffRate(tpl, 100), BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	poisonBuffs := [10]int{682, 683, 684, 685, 687, 688, 689, 692, 693, 694}
	poisonMults := [10]float64{1.10, 1.20, 1.30, 1.45, 1.60, 1.75, 1.90, 2.10, 2.30, 2.50}
	for i := 0; i < 10; i++ {
		bID, mult, lvl := poisonBuffs[i], poisonMults[i], float64(i+1)
		registerClassSkill(2144+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: mult,
				Buff:     &combat.BuffSpec{ID: bID, Name: "Độc Vân", Status: combat.StatusPoison, Harmful: true, TickMaxHPPct: -lvl, TickPoisonCapAttackMult: lvl},
				BuffRate: skillBuffRate(tpl, 0), BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
		registerClassSkill(50301+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: mult,
				Buff:     &combat.BuffSpec{ID: 50101 + i, Name: "Trúng Độc", Status: combat.StatusPoison, Harmful: true, TickMaxHPPct: -lvl * 2, TickPoisonCapAttackMult: lvl},
				BuffRate: skillBuffRate(tpl, 0), BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
	}

	breakDef := [10]float64{-10, -13, -16, -19, -22, -28, -34, -43, -52, -61}
	breakMult := [10]float64{1.20, 1.30, 1.40, 1.60, 1.80, 2.00, 2.30, 2.60, 2.90, 3.20}
	for i := 0; i < 10; i++ {
		bID, def, red, mult := 141+i, breakDef[i], -float64(i+1), breakMult[i]
		registerClassSkill(2195+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: mult,
				Buff:     &combat.BuffSpec{ID: bID, Name: "Phá Giáp", Percent: true, Harmful: true, Props: []combat.BuffProp{{ID: 6, Value: def}, {ID: 7, Value: def}, {ID: 15, Value: red}, {ID: 16, Value: red}}},
				BuffRate: skillBuffRate(tpl, 100), BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
		registerClassSkill(50501+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: mult,
				Buff:     &combat.BuffSpec{ID: bID, Name: "Phá Giáp", Percent: true, Harmful: true, Props: []combat.BuffProp{{ID: 6, Value: def}, {ID: 7, Value: def}, {ID: 15, Value: red}, {ID: 16, Value: red}}},
				BuffRate: skillBuffRate(tpl, 100), BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
	}

	revengePct := [10]float64{5, 10, 15, 20, 25, 15, 18, 21, 24, 27}
	revengeRounds := [10]int{2, 2, 2, 2, 2, 3, 3, 3, 3, 3}
	for i := 0; i < 10; i++ {
		pct, r := revengePct[i], revengeRounds[i]
		registerClassSkill(6127+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillBuff, Target: combat.TargetSelf, MPCost: tpl.UseMP,
				Buff:     &combat.BuffSpec{ID: 2611 + i, Name: "Phục Thù Đẫm Máu", StackingDamageDealtPct: pct},
				BuffRate: skillBuffRate(tpl, 100), BuffRounds: skillBuffRounds(tpl, r),
			}
		})
	}

	for i := 0; i < 10; i++ {
		chance := float64(36 + i*6)
		registerClassSkill(6137+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillRandomStrike, Target: combat.TargetSelf, MPCost: tpl.UseMP, RandomStrikeChance: skillBuffRate(tpl, chance),
				Buff:     &combat.BuffSpec{ID: 2621 + i, Name: "Nhất Kích Phản Chiến"},
				BuffRate: 100, BuffRounds: skillBuffRounds(tpl, 1),
			}
		})
	}
}
