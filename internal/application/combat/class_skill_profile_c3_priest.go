// FIX_62(C3) Priest healing profiles: Thần Chi Mệnh (!), Quang Minh Hộ Thân (!), and Thần Ân Khôi Phục!.
// Cường Dũ! (30801..30810, kind=3) is an auxiliary trigger row and cannot be cast directly by players.
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	tcmMult := [10]float64{2.0, 2.5, 3.0, 3.5, 4.0, 4.6, 5.2, 5.8, 6.4, 7.0}
	for i := 0; i < 10; i++ {
		m := tcmMult[i]
		registerClassSkill(1903+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillHeal, Target: combat.TargetTeam, MPCost: tpl.UseMP, HealMult: m}
		})
		registerClassSkill(30201+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillHeal, Target: combat.TargetTeam, MPCost: tpl.UseMP, HealMult: m, MissingHPMaxBonusPct: combat.ClassSkillHealMissingHPMaxBonusPct}
		})
	}

	qmBase := [10]float64{0.55, 0.65, 0.75, 0.90, 1.10, 1.30, 1.55, 1.80, 2.05, 2.30}
	qmUp := [10]float64{1.00, 1.25, 1.50, 1.75, 2.00, 2.30, 2.60, 2.90, 3.20, 3.50}
	hotMult := [10]float64{0.60, 0.70, 0.80, 0.90, 1.05, 1.20, 1.35, 1.50, 1.65, 1.80}
	for i := 0; i < 10; i++ {
		m, mu, hm := qmBase[i], qmUp[i], hotMult[i]
		registerClassSkill(1923+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillHeal, Target: combat.TargetTeam, MPCost: tpl.UseMP, HealMult: m,
				Buff:     &combat.BuffSpec{ID: 67 + i, Name: "Cường Dũ", TickMagicMult: hm},
				BuffRate: skillBuffRate(tpl, 100), BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
		registerClassSkill(30401+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillHeal, Target: combat.TargetTeam, MPCost: tpl.UseMP, HealMult: mu,
				MissingHPMaxBonusPct: combat.ClassSkillHealMissingHPMaxBonusPct,
				Buff:                 &combat.BuffSpec{ID: 30201 + i, Name: "Làm Lành", TickMagicMult: hm, TickMissingHPBonusPct: combat.ClassSkillHealMissingHPMaxBonusPct},
				BuffRate:             skillBuffRate(tpl, 100), BuffRounds: skillBuffRounds(tpl, 4),
			}
		})
	}

	thanAnUp := [10]float64{1.80, 1.95, 2.10, 2.45, 2.15, 2.35, 2.65, 2.95, 1.60, 1.80}
	for i := 0; i < 10; i++ {
		m := thanAnUp[i]
		registerClassSkill(30701+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillHeal, Target: combat.TargetTeam, MPCost: tpl.UseMP, HealMult: m, MissingHPMaxBonusPct: combat.ClassSkillHealMissingHPMaxBonusPct}
		})
	}
}
