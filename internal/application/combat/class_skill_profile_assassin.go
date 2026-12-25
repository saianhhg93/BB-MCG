// FIX_62 Assassin/Berserker (class 6) skill profiles: C1 (Nộ Lôi Chiến 60601) and C2 (Ma Tính,
// Nộ Lôi Chiến 3424/3436/3437/3410, Linh Hồn Võ Thánh).
package combat

import (
	"mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func init() {
	registerClassSkill(60601, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
		return &combat.ClassSkillProfile{
			Mode:   combat.ClassSkillBuff,
			Target: combat.TargetTeam,
			MPCost: tpl.UseMP,
			Buff: &combat.BuffSpec{
				ID:      60201,
				Name:    "Cuồng Nộ",
				Percent: true,
				Props:   []combat.BuffProp{{ID: 4, Value: 15}, {ID: 14, Value: 5}, {ID: 13, Value: 10}},
			},
			BuffRate:   100,
			BuffRounds: 2,
		}
	})

	maIDs := [10]int{2289, 2291, 2290, 2292, 2293, 2294, 2295, 2296, 2297, 2298}
	maNegAtk := [10]float64{-4, -8, -12, -20, -28, -40, -52, -68, -84, -100}
	maPosMatk := [10]float64{16, 32, 48, 80, 112, 160, 208, 272, 336, 400}
	for i := 0; i < 10; i++ {
		bID, neg, pos := 250+i, maNegAtk[i], maPosMatk[i]
		registerClassSkill(maIDs[i], func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetSelf,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      bID,
					Name:    "Ma Tính",
					Percent: true,
					Props:   []combat.BuffProp{{ID: 4, Value: neg}, {ID: 5, Value: pos}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 3),
			}
		})
	}

	for _, d := range []struct {
		id, buffID int
		atk, pen   float64
	}{{3424, 840, 15, 5}, {3436, 853, 30, 7}, {3437, 854, 50, 10}, {3410, 854, 50, 10}} {
		def := d
		registerClassSkill(def.id, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:      def.buffID,
					Name:    "Nộ Lôi Chiến",
					Percent: true,
					Props:   []combat.BuffProp{{ID: 4, Value: def.atk}, {ID: 14, Value: def.pen}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, 2),
			}
		})
	}

	saintRes := [10]float64{3, 5, 7, 7, 9, 11, 11, 13, 15, 15}
	saintRounds := [10]int{4, 4, 4, 4, 5, 5, 5, 6, 6, 6}
	for i := 0; i < 10; i++ {
		v, r := saintRes[i], saintRounds[i]
		registerClassSkill(6097+i, func(tpl *gamedatamodels.SkillTemplate) *combat.ClassSkillProfile {
			return &combat.ClassSkillProfile{
				Mode:   combat.ClassSkillBuff,
				Target: combat.TargetTeam,
				MPCost: tpl.UseMP,
				Buff: &combat.BuffSpec{
					ID:    2581 + i,
					Name:  "Linh Hồn Võ Thánh",
					Props: []combat.BuffProp{{ID: 58, Value: v}},
				},
				BuffRate:   skillBuffRate(tpl, 100),
				BuffRounds: skillBuffRounds(tpl, r),
			}
		})
	}
}
