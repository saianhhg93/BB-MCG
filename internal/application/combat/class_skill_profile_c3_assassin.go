// FIX_62(C3) Assassin/Berserker damage profiles: Hoành Tảo Thiên Quân, Ám Hồn (!), Huyết Mê Cuồng Sát (!),
// Ngưng Khí Quyết, Táng Thần (!), and Hồng Liên Xung Trảm.
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	hoanhMult := [10]float64{0.75, 0.80, 0.85, 0.63, 0.70, 0.77, 0.63, 0.70, 0.62, 0.68}
	for i := 0; i < 10; i++ {
		m := hoanhMult[i]
		registerClassSkill(2235+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m, TempSpeedBonusPct: 30}
		})
	}

	amHonMult := [10]float64{1.65, 1.75, 1.88, 2.11, 2.34, 2.55, 2.78, 3.12, 3.47, 3.81}
	for i := 0; i < 10; i++ {
		m := amHonMult[i]
		registerClassSkill(2245+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				SelfDebuffAfter:  &combat.BuffSpec{ID: 2245 + i, Name: "Ám Hồn", Percent: true, Harmful: true, Props: []combat.BuffProp{{ID: 6, Value: -100}, {ID: 7, Value: -100}}},
				SelfDebuffRounds: 2,
			}
		})
		registerClassSkill(60301+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				SelfDebuffAfter:  &combat.BuffSpec{ID: 60301 + i, Name: "Ám Hồn!", Harmful: true, Props: []combat.BuffProp{{ID: 15, Value: combat.ClassSkillDarkSoulUpReducePenalty}, {ID: 16, Value: combat.ClassSkillDarkSoulUpReducePenalty}}},
				SelfDebuffRounds: 2,
			}
		})
	}

	huyetIDs := [10]int{2258, 2256, 2257, 2259, 2260, 2261, 2262, 2263, 2264, 2265}
	huyetMult := [10]float64{0.55, 0.65, 0.75, 0.90, 1.05, 1.20, 1.35, 1.55, 1.75, 1.95}
	huyetSteal := [10]float64{10, 14, 18, 22, 27, 32, 38, 44, 51, 58}
	for i := 0; i < 10; i++ {
		m, ls := huyetMult[i], huyetSteal[i]
		registerClassSkill(huyetIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m, LifestealPct: ls}
		})
		registerClassSkill(60401+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m, LifestealPct: ls}
		})
	}

	ngungMult := [10]float64{1.10, 1.20, 1.30, 1.45, 1.60, 1.75, 1.90, 2.10, 2.30, 2.50}
	ngungHit := [10]int{-10, -13, -16, -19, -22, -26, -30, -34, -38, -43}
	ngungPen := [10]float64{5, 7, 9, 12, 14, 17, 19, 22, 25, 29}
	for i := 0; i < 10; i++ {
		m, h, p := ngungMult[i], ngungHit[i], ngungPen[i]
		registerClassSkill(2267+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m, HitDelta: h, PenetrationDelta: p}
		})
	}

	tangIDs := [10]int{3139, 3138, 3140, 3142, 3143, 3144, 3145, 3146, 3147, 3148}
	tangUpIDs := [10]int{60502, 60501, 60503, 60504, 60505, 60506, 60507, 60508, 60509, 60510}
	for i := 0; i < 10; i++ {
		m := amHonMult[i]
		registerClassSkill(tangIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				SelfDebuffAfter: &combat.BuffSpec{ID: 14, Name: "Thất Hồn", Status: combat.StatusDizzy, Harmful: true}, SelfDebuffRounds: 1,
			}
		})
		registerClassSkill(tangUpIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				LowHPMaxBonusPct: combat.ClassSkillBuryGodLowHPMaxBonusPct,
				SelfDebuffAfter:  &combat.BuffSpec{ID: 14, Name: "Thất Hồn", Status: combat.StatusDizzy, Harmful: true}, SelfDebuffRounds: 1,
			}
		})
	}

	hlBase := [10]float64{0.30, 0.35, 0.40, 0.45, 0.50, 0.56, 0.62, 0.68, 0.74, 0.80}
	hlStep := [10]float64{0.20, 0.22, 0.24, 0.26, 0.28, 0.30, 0.32, 0.35, 0.37, 0.40}
	for i := 0; i < 10; i++ {
		b, s := hlBase[i], hlStep[i]
		registerClassSkill(6087+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, RampBaseMult: b, RampStepMult: s}
		})
	}
}
