// Hardcoded ID table for the 18 active divine artifact skills (54 IDs, levels 1-3) for FIX_61 Parts B2 and B3.
// Keeps artifact debuffs, drains, shields, and talent buffs exact without guessing from Vietnamese text keywords.
package combat

import (
	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

type artifactDef struct {
	class              combat.ArtifactSkillClass
	singleChosenTarget bool
	minMult            float64
	maxMult            float64
	executeBelowPct    float64
	drainMaxMPPct      float64
	drainSPFlat        int
	dispelHelpful      bool
	bossHalf           bool
	bossHalfRate       bool
	buff               *combat.BuffSpec
}

var artifactDefs = map[int]artifactDef{
	4795: {class: combat.ArtifactSkillDamage, executeBelowPct: 30},
	4796: {class: combat.ArtifactSkillDamage, executeBelowPct: 40},
	4797: {class: combat.ArtifactSkillDamage, executeBelowPct: 50},

	4798: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1576, Name: "Khiên Chế", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 11, Value: -30}}}},
	4799: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1575, Name: "Khiên Chế", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 11, Value: -40}}}},
	4801: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1574, Name: "Khiên Chế", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 11, Value: -50}}}},

	4802: {class: combat.ArtifactSkillDamage, drainMaxMPPct: 50, bossHalf: true},
	4803: {class: combat.ArtifactSkillDamage, drainMaxMPPct: 70, bossHalf: true},
	4804: {class: combat.ArtifactSkillDamage, drainMaxMPPct: 90, bossHalf: true},

	4807: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1578, Name: "Trấn Áp", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 4, Value: -30}, {ID: 5, Value: -30}}}},
	4806: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1579, Name: "Trấn Áp", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 4, Value: -40}, {ID: 5, Value: -40}}}},
	4805: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1580, Name: "Trấn Áp", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 4, Value: -50}, {ID: 5, Value: -50}}}},

	4808: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1583, Name: "Thiên Khiển", Status: combat.StatusNormal, Percent: false, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 15, Value: -35}, {ID: 16, Value: -35}}}},
	4809: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1582, Name: "Thiên Khiển", Status: combat.StatusNormal, Percent: false, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 15, Value: -50}, {ID: 16, Value: -50}}}},
	4810: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1581, Name: "Thiên Khiển", Status: combat.StatusNormal, Percent: false, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 15, Value: -65}, {ID: 16, Value: -65}}}},

	4811: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1584, Name: "Độc Thần", Status: combat.StatusNormal, Percent: false, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 58, Value: -35}}}},
	4812: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1585, Name: "Độc Thần", Status: combat.StatusNormal, Percent: false, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 58, Value: -50}}}},
	4813: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1586, Name: "Độc Thần", Status: combat.StatusNormal, Percent: false, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 58, Value: -65}}}},

	4814: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1589, Name: "Phá Quân", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 6, Value: -50}, {ID: 7, Value: -50}}}},
	4815: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1588, Name: "Phá Quân", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 6, Value: -75}, {ID: 7, Value: -75}}}},
	4816: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1587, Name: "Phá Quân", Status: combat.StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []combat.BuffProp{{ID: 6, Value: -100}, {ID: 7, Value: -100}}}},

	4823: {class: combat.ArtifactSkillDamage, minMult: 1.50, maxMult: 2.10},
	4822: {class: combat.ArtifactSkillDamage, minMult: 2.00, maxMult: 2.60},
	4821: {class: combat.ArtifactSkillDamage, minMult: 2.50, maxMult: 3.50},

	4826: {class: combat.ArtifactSkillDamage, minMult: 2.20, maxMult: 2.90},
	4825: {class: combat.ArtifactSkillDamage, minMult: 2.80, maxMult: 3.50},
	4824: {class: combat.ArtifactSkillDamage, minMult: 3.40, maxMult: 4.50},

	4833: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1594, Name: "Trục Tà", Status: combat.StatusNormal, Percent: true, Harmful: false, HasIcon: true, Props: []combat.BuffProp{{ID: 11, Value: 50}, {ID: 58, Value: 35}}}},
	4832: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1593, Name: "Trục Tà", Status: combat.StatusNormal, Percent: true, Harmful: false, HasIcon: true, Props: []combat.BuffProp{{ID: 11, Value: 50}, {ID: 58, Value: 50}}}},
	4831: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1592, Name: "Trục Tà", Status: combat.StatusNormal, Percent: true, Harmful: false, HasIcon: true, Props: []combat.BuffProp{{ID: 11, Value: 50}, {ID: 58, Value: 65}}}},

	4840: {class: combat.ArtifactSkillDamage, drainSPFlat: 50},
	4841: {class: combat.ArtifactSkillDamage, drainSPFlat: 75},
	4842: {class: combat.ArtifactSkillDamage, drainSPFlat: 100},

	4859: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1613, Name: "Quỷ Phược", Status: combat.StatusNormal, Harmful: true, HasIcon: true, HealReducePct: 35}},
	4858: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1612, Name: "Quỷ Phược", Status: combat.StatusNormal, Harmful: true, HasIcon: true, HealReducePct: 55}},
	4857: {class: combat.ArtifactSkillSupport, bossHalf: true, buff: &combat.BuffSpec{ID: 1611, Name: "Quỷ Phược", Status: combat.StatusNormal, Harmful: true, HasIcon: true, HealReducePct: 80}},

	4861: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1617, Name: "Thiên Hựu Quang", Status: combat.StatusNormal, Harmful: false, HasIcon: true, ShieldHits: 3, ShieldMPPct: 100}},
	4864: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1616, Name: "Thiên Hựu Quang", Status: combat.StatusNormal, Harmful: false, HasIcon: true, ShieldHits: 3, ShieldMPPct: 150}},
	4866: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1615, Name: "Thiên Hựu Quang", Status: combat.StatusNormal, Harmful: false, HasIcon: true, ShieldHits: 3, ShieldMPPct: 200}},

	4867: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 16, Name: "Mê Hồn", Status: combat.StatusSleep, Harmful: true, HasIcon: true}},
	4868: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 16, Name: "Mê Hồn", Status: combat.StatusSleep, Harmful: true, HasIcon: true}},
	4869: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 16, Name: "Mê Hồn", Status: combat.StatusSleep, Harmful: true, HasIcon: true}},

	4872: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1626, Name: "Vô Tận Thiên Khung", Status: combat.StatusNormal, Harmful: false, HasIcon: true, SPCostReducePct: 85}},
	4871: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1625, Name: "Vô Tận Thiên Khung", Status: combat.StatusNormal, Harmful: false, HasIcon: true, SPCostReducePct: 85}},
	4870: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1624, Name: "Vô Tận Thiên Khung", Status: combat.StatusNormal, Harmful: false, HasIcon: true, SPCostReducePct: 85}},

	4879: {class: combat.ArtifactSkillSupport, singleChosenTarget: true, dispelHelpful: true, bossHalfRate: true, buff: &combat.BuffSpec{ID: 1628, Name: "Vi Khốn", Status: combat.StatusBind, Harmful: true, HasIcon: true, DamageImmune: true}},
	4878: {class: combat.ArtifactSkillSupport, singleChosenTarget: true, dispelHelpful: true, bossHalfRate: true, buff: &combat.BuffSpec{ID: 1628, Name: "Vi Khốn", Status: combat.StatusBind, Harmful: true, HasIcon: true, DamageImmune: true}},
	4877: {class: combat.ArtifactSkillSupport, singleChosenTarget: true, dispelHelpful: true, bossHalfRate: true, buff: &combat.BuffSpec{ID: 1628, Name: "Vi Khốn", Status: combat.StatusBind, Harmful: true, HasIcon: true, DamageImmune: true}},

	4881: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1618, Name: "Sinh Tử Đồng Lộ", Status: combat.StatusNormal, Harmful: false, HasIcon: true, SharePct: 50, ShareOwnerPetOnly: true}},
	4882: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1619, Name: "Sinh Tử Đồng Lộ", Status: combat.StatusNormal, Harmful: false, HasIcon: true, SharePct: 75, ShareOwnerPetOnly: true}},
	4883: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1620, Name: "Sinh Tử Đồng Lộ", Status: combat.StatusNormal, Harmful: false, HasIcon: true, SharePct: 100, ShareOwnerPetOnly: true}},

	4889: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1633, Name: "Ngọc Thạch Thiêu", Status: combat.StatusNormal, Harmful: false, HasIcon: true, DamageDealtPct: 15, DamageTakenPct: 15}},
	4888: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1632, Name: "Ngọc Thạch Thiêu", Status: combat.StatusNormal, Harmful: false, HasIcon: true, DamageDealtPct: 25, DamageTakenPct: 25}},
	4887: {class: combat.ArtifactSkillSupport, buff: &combat.BuffSpec{ID: 1631, Name: "Ngọc Thạch Thiêu", Status: combat.StatusNormal, Harmful: false, HasIcon: true, DamageDealtPct: 40, DamageTakenPct: 40}},
}

func attachArtifactProfile(manager *gamedata.Manager, info *combat.SkillInfo, tpl *gamedatamodels.SkillTemplate) {
	if tpl == nil || int(tpl.UseEnv) != 5 || int(tpl.Kind) == 2 {
		return
	}
	def, ok := artifactDefs[int(tpl.ID)]
	if !ok {
		return
	}
	var buffSpec *combat.BuffSpec
	if def.buff != nil {
		copied := *def.buff
		if len(def.buff.Props) > 0 {
			copied.Props = append([]combat.BuffProp(nil), def.buff.Props...)
		}
		copied.HasIcon = copied.ID > 0 && clientsKnowBuff(copied.ID) && (manager == nil || manager.GetBuff(copied.ID) != nil)
		buffSpec = &copied
	}
	rate := tpl.BuffRate
	if rate <= 0 {
		rate = 100
	}
	info.Artifact = &combat.ArtifactSkillProfile{
		Class:              def.class,
		Target:             info.CombatTarget,
		Area:               info.AreaType,
		SingleChosenTarget: def.singleChosenTarget,
		SPCost:             tpl.UseSP,
		MPCost:             tpl.UseMP,
		MinMult:            def.minMult,
		MaxMult:            def.maxMult,
		ExecuteBelowPct:    def.executeBelowPct,
		DrainMaxMPPct:      def.drainMaxMPPct,
		DrainSPFlat:        def.drainSPFlat,
		DispelHelpful:      def.dispelHelpful,
		BossHalf:           def.bossHalf,
		BossHalfRate:       def.bossHalfRate,
		Buff:               buffSpec,
		BuffRate:           rate,
		BuffRounds:         max(int(tpl.BuffRound), 1),
	}
	info.BuffEffect = combat.StatusNormal
}
