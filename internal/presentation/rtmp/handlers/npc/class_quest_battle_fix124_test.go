// FIX_124 Round 2 test for F1 raw-defense scaling in class quest battles (25%).
package npc

import (
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata/models"
)

func TestFIX124_F1_ApplyClassQuestBattleScale(t *testing.T) {
	cre := &models.CreatureTemplate{
		ID: 611, Name: "Long Phi Dực",
		AttStrength: 300, AptStrength: 3200, AttStamina: 240, AptStamina: 1800,
		AttAgility: 320, AptAgility: 4150, AttIntelligence: 330, AptIntelligence: 3500,
		AttEnergy: 360, AptEnergy: 3800, GrowBase: 1.0, Life: 3500,
	}
	tpl := appcombat.CalculateCreatureStats(cre, 120)
	base := stats.BuildBaseStats(stats.Profile{
		SeedHP: 50, SeedMP: 20, SeedHit: 100, SeedSpeed: 100,
		GrowthScale: max(1.0, cre.GrowBase),
		Strength:    cre.AttStrength, AptStrength: cre.AptStrength,
		Agility: cre.AttAgility, AptAgility: cre.AptAgility,
		Stamina: cre.AttStamina, AptStamina: cre.AptStamina,
		Intelligence: cre.AttIntelligence, AptIntelligence: cre.AptIntelligence,
		Energy: cre.AttEnergy, AptEnergy: cre.AptEnergy,
	})
	rawD := stats.ScaleCreatureCombatStat(base.Defense, 120)
	rawM := stats.ScaleCreatureCombatStat(base.MagicDefense, 120)
	wantD := stats.ScaleCreatureDefense(rawD*25/100, 120)
	wantM := stats.ScaleCreatureDefense(rawM*25/100, 120)

	for _, qid := range []int{6701, 6801} {
		got := applyClassQuestBattleScale(qid, tpl)
		if got.Defense != wantD || got.MagicDefense != wantM {
			t.Errorf("quest %d: got def=%d mdef=%d, want def=%d mdef=%d", qid, got.Defense, got.MagicDefense, wantD, wantM)
		}
	}
}
