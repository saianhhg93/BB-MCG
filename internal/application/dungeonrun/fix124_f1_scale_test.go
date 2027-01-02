// FIX_124 Round 2 tests for F1 raw-defense scaling across ApplyEncounterScale and BuildFormation.
package dungeonrun

import (
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata/models"
)

func rawScaledDefense(m *models.CreatureTemplate, level int, pcts ...int) (int, int) {
	base := stats.BuildBaseStats(stats.Profile{
		SeedHP: 50, SeedMP: 20, SeedHit: 100, SeedSpeed: 100,
		GrowthScale: max(1.0, m.GrowBase),
		Strength:    m.AttStrength, AptStrength: m.AptStrength,
		Agility: m.AttAgility, AptAgility: m.AptAgility,
		Stamina: m.AttStamina, AptStamina: m.AptStamina,
		Intelligence: m.AttIntelligence, AptIntelligence: m.AptIntelligence,
		Energy: m.AttEnergy, AptEnergy: m.AptEnergy,
	})
	rawD := stats.ScaleCreatureCombatStat(base.Defense, level)
	rawM := stats.ScaleCreatureCombatStat(base.MagicDefense, level)
	for i, p := range pcts {
		rawD = rawD * p / 100
		rawM = rawM * p / 100
		if i == 0 && p > 0 {
			if rawD < 1 {
				rawD = 1
			}
			if rawM < 1 {
				rawM = 1
			}
		}
	}
	return stats.ScaleCreatureDefense(rawD, level), stats.ScaleCreatureDefense(rawM, level)
}

func TestFIX124_F1_ApplyEncounterScale_PharaohDiTichMeHuyenLucTien(t *testing.T) {
	cases := []struct {
		name   string
		npcID  int
		level  int
		defPct int
		cre    models.CreatureTemplate
	}{
		{"Pharaoh M35 10%", 689, 60, 10, models.CreatureTemplate{ID: 321, Name: "Pharaoh", Life: 3500, GrowBase: 1, AttStrength: 900, AptStrength: 4000, AttStamina: 600, AptStamina: 4000, AttAgility: 300, AptAgility: 3000, AttIntelligence: 400, AptIntelligence: 3000, AttEnergy: 800, AptEnergy: 3000}},
		{"Di Tich Final 5%", DiTichFinalNPCID, 150, 5, models.CreatureTemplate{ID: 2209, Name: "Viêm Ma Tử", Life: 3500, GrowBase: 1, AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 2000, AptEnergy: 5000}},
		{"Me Huyen Final 6%", MeHuyenFinalNPCID, 60, 6, models.CreatureTemplate{ID: 1006, Name: "Cự Ma Mê Huyễn", Life: 3500, GrowBase: 1, AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 600, AptEnergy: 5000}},
		{"Luc Tien East 60%", LucTienEastWitchNPCID, 80, 60, models.CreatureTemplate{ID: 634, Name: "Phù Thủy Đông", Life: 3500, GrowBase: 0.8, AttStrength: 400, AptStrength: 3500, AttStamina: 500, AptStamina: 4000, AttAgility: 300, AptAgility: 3000, AttIntelligence: 500, AptIntelligence: 4000, AttEnergy: 500, AptEnergy: 4000}},
	}
	for _, tc := range cases {
		c := tc.cre
		tpl := appcombat.CalculateCreatureStats(&c, tc.level)
		wantD, wantM := rawScaledDefense(&c, tc.level, tc.defPct)
		got := ApplyEncounterScale(tc.npcID, []appcombat.NPCTemplateData{tpl})
		if got[0].Defense != wantD || got[0].MagicDefense != wantM {
			t.Errorf("%s: got def=%d mdef=%d, want def=%d mdef=%d", tc.name, got[0].Defense, got[0].MagicDefense, wantD, wantM)
		}
	}
}

func TestFIX124_F1_BuildFormation_M40TowerAsura(t *testing.T) {
	model := &models.CreatureTemplate{
		ID: M40ModelCreatureID, Name: "Kiếm Thánh", Life: 20000, GrowBase: 0.8,
		AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600,
		AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200,
		AttEnergy: 400, AptEnergy: 1700,
	}
	src := creatureMap{M40ModelCreatureID: model, 1: {ID: 1, Name: "Boss"}}
	cases := []struct {
		name   string
		level  int
		scale  StatScale
		defPct int
	}{
		{"M40 Elite 8%", 100, M40Ranks[RankElite], FullPercent},
		{"Tower M43 f1 605%", 100, StatScale{HP: 1, Atk: 1, Def: 1}, 605},
		{"Tower M43 f100 1100%", 150, StatScale{HP: 1, Atk: 1, Def: 1}, 1100},
		{"Asura lv2 8%x250%", 100, StatScale{HP: 3, Atk: 6, Def: 8}, 250},
	}
	for _, tc := range cases {
		out, err := BuildFormation(src, tc.level, tc.scale, []Fighter{{CreatureID: 1, Lead: true, HPPct: 100, AtkPct: 100, DefPct: tc.defPct}})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		wantD, wantM := rawScaledDefense(model, tc.level, tc.scale.Def, tc.defPct)
		if out[0].Defense != wantD || out[0].MagicDefense != wantM {
			t.Errorf("%s: got def=%d mdef=%d, want def=%d mdef=%d", tc.name, out[0].Defense, out[0].MagicDefense, wantD, wantM)
		}
	}
}
