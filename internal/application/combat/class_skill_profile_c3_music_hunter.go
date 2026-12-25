// FIX_62(C3) Musician and Hunter damage profiles: Âm Hưởng Cuồng Triều (bleed bonus) and Phấn Lực Đầu Cầu (agility bonus).
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	amHuongMult := [10]float64{0.70, 0.75, 0.80, 0.90, 0.67, 0.73, 0.80, 0.90, 0.75, 0.83}
	for i := 0; i < 10; i++ {
		m := amHuongMult[i]
		registerClassSkill(2089+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP,
				DamageMult: m, BleedBonusPct: combat.ClassSkillBleedBonusPct,
			}
		})
	}

	phanLucAgi := [10]float64{1.0, 1.1, 1.2, 1.3, 1.4, 1.52, 1.64, 1.76, 1.88, 2.0}
	for i := 0; i < 10; i++ {
		m, agi := amHuongMult[i], phanLucAgi[i]
		registerClassSkill(2114+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode: combat.ClassSkillDamage, Target: combat.TargetEnemy, MPCost: tpl.UseMP,
				DamageMult: m, AgilityDamageMult: agi,
			}
		})
	}
}
