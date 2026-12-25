// FIX_62(C3) Warrior damage profiles: Khai Sơn Chi Lực (!), Phá Toái (!), Thuẫn Kích (!), Xung Kích (!), Hậu Phát Chế Nhân (Q4).
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	khaiSonIDs := [10]int{1010, 1055, 2440, 1057, 1056, 1059, 1060, 1064, 1084, 1085}
	khaiSonMult := [10]float64{1.10, 1.20, 1.30, 1.45, 1.60, 1.75, 1.90, 2.10, 2.30, 2.50}
	khaiSonUpMult := [10]float64{1.35, 1.45, 1.55, 1.75, 1.95, 2.10, 2.30, 2.50, 2.75, 3.00}
	for i := 0; i < 10; i++ {
		m, mu := khaiSonMult[i], khaiSonUpMult[i]
		registerClassSkill(khaiSonIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m, KillHealLostPct: combat.ClassSkillKillHealLostPct, HealOnMiss: true}
		})
		registerClassSkill(10101+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: mu, KillHealLostPct: combat.ClassSkillKillHealLostPct}
		})
	}

	phaIDs := [10]int{1098, 1099, 1103, 1709, 1710, 1711, 1712, 1713, 1714, 1715}
	phaMult := [10]float64{1.65, 1.75, 1.88, 2.11, 2.34, 2.55, 2.78, 3.12, 3.47, 3.81}
	for i := 0; i < 10; i++ {
		m := phaMult[i]
		registerClassSkill(phaIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				RequireDefendOrDebuff: true, DebuffBonusPct: combat.ClassSkillShatterDebuffBonusPct, DebuffBonusCap: combat.ClassSkillShatterDebuffBonusCap,
				KillHealLostPct: combat.ClassSkillKillHealLostPct,
			}
		})
		registerClassSkill(10201+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				RequireDefendOrDebuff: true, DebuffBonusPct: combat.ClassSkillShatterDebuffBonusPct, DebuffBonusCap: combat.ClassSkillShatterDebuffBonusCap,
				KillHealLostPct: combat.ClassSkillKillHealLostPct,
			}
		})
	}

	thuanIDs := [10]int{1767, 1768, 1769, 1770, 1771, 1772, 1773, 1774, 1775, 1777}
	thuanMult := [10]float64{0.55, 0.65, 0.75, 0.90, 1.05, 1.20, 1.35, 1.55, 1.75, 1.95}
	for i := 0; i < 10; i++ {
		m := thuanMult[i]
		registerClassSkill(thuanIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				KillHealLostPct: combat.ClassSkillKillHealLostPct,
				Buff:            &combat.BuffSpec{ID: 14, Name: "Choáng", Status: combat.StatusDizzy, Harmful: true},
				BuffRate:        skillBuffRate(tpl, 0), BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
		registerClassSkill(10601+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP, DamageMult: m,
				KillHealLostPct: combat.ClassSkillKillHealLostPct,
				Buff:            &combat.BuffSpec{ID: 14, Name: "Choáng", Status: combat.StatusDizzy, Harmful: true},
				BuffRate:        skillBuffRate(tpl, 0), BuffRounds: skillBuffRounds(tpl, 1),
			}
		})
	}

	xungIDs := [10]int{1746, 1747, 1748, 1749, 1751, 1752, 1753, 1750, 1754, 1755}
	xungPct := [10]float64{20, 22, 24, 17, 19, 21, 19, 24, 27, 30}
	xungCap := [10]float64{1.6, 1.6, 1.6, 1.62, 1.6, 1.6, 1.6, 1.6, 1.6, 1.6}
	xungUpCap := [10]float64{1.4, 1.5, 1.6, 1.4, 1.5, 1.6, 1.5, 1.6, 1.5, 1.6}
	for i := 0; i < 10; i++ {
		p, capBase, capUp := xungPct[i], xungCap[i], xungUpCap[i]
		registerClassSkill(xungIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, HPCost: tpl.UseHP,
				TargetHPPctDamage: p, MaxAttackCapMult: capBase, IgnoreDefense: true, KillHealLostPct: combat.ClassSkillKillHealLostPct,
			}
		})
		registerClassSkill(10301+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP,
				TargetHPPctDamage: p, MaxAttackCapMult: capUp, IgnoreDefense: true,
			}
		})
	}

	hauPhatPct := [10]float64{25, 30, 35, 40, 45, 55, 65, 75, 85, 95}
	for i := 0; i < 10; i++ {
		p := hauPhatPct[i]
		registerClassSkill(1726+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, HPCost: tpl.UseHP,
				CasterPreCostCurHPPct: p, DoublePenetration: true, KillHealLostPct: combat.ClassSkillKillHealLostPct,
			}
		})
	}
}
