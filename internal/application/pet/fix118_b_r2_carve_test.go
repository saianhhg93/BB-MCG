// FIX_118 Track B Round 2 F2 test verifying carveBonuses preserves fractional flat and rate stats.
package pet

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFix118B_R2_CarveBonusesPreservesDecimals(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	raw, err := json.Marshal([]models.CarveTemplate{
		{ID: 1, P: 4, Pv: 0.4},
		{ID: 2, P: 4, Pv: 0.4},
		{ID: 3, P: 12, Pv: 0.35},
		{ID: 4, P: 10, Pv: 0.45},
		{ID: 5, P: 13, Pv: 0.65},
		{ID: 6, P: 14, Pv: 0.75},
		{ID: 7, P: 71, Pv: 1.55},
	})
	if err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if err := gd.GetCache().LoadTable(models.TableCarve, rows); err != nil {
		t.Fatal(err)
	}
	svc := NewService(&duelPetRepo{}, zap.NewNop())
	svc.SetGameDataManager(gd)
	feat := newPPVEFeatureRepo()
	seedPPVEState(feat, 1, &PPVEState{
		P: map[string]interface{}{
			"s0": map[string]interface{}{"0": float64(1), "1": float64(2), "2": float64(3), "3": float64(4), "4": float64(5), "5": float64(6)},
			"s1": map[string]interface{}{"0": float64(7)},
		},
	})
	svc.SetStatFeatureRepository(feat)
	bonuses := svc.carveBonuses(context.Background(), 1)
	base := &domainpet.Pet{ID: 1, CharacterID: 1, Level: 10, GrowRate: 1.0, Property: map[string]interface{}{}}
	base.RecalculateStats()
	p := base.Clone()
	p.SetEquipmentBonuses(bonuses)
	p.RecalculateStats()

	if got := p.GetCombatStats()["attack"] - base.GetCombatStats()["attack"]; got != 1 {
		t.Fatalf("carve attack delta = %d, want 1 (0.4 + 0.4 = 0.8 -> 1)", got)
	}
	eff := p.Effective()
	if eff.Get(stats.PropCombo) != 4 || eff.Get(stats.PropCounter) != 5 || eff.Get(stats.PropCritRate) != 7 || eff.Get(stats.PropDefy) != 8 || eff.Get(stats.PropCritDmgBonus) != 16 {
		t.Fatalf("carve Effective mismatch: combo=%d counter=%d crit=%d defy=%d critDmg=%d",
			eff.Get(stats.PropCombo), eff.Get(stats.PropCounter), eff.Get(stats.PropCritRate), eff.Get(stats.PropDefy), eff.Get(stats.PropCritDmgBonus))
	}
	if math.Abs(p.Property["finalCriticalDamage"].(float64)-1.55) > 1e-6 {
		t.Fatalf("carve finalCriticalDamage = %v, want 1.55", p.Property["finalCriticalDamage"])
	}
}
