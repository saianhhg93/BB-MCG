// FIX_69: a passive skill or a worn item must not round away the decimals of the other bonuses, and each prop lands in
// the row the clients print it in.
package pet

import (
	"math"
	"testing"

	"mcgame-server/internal/domain/stats"
)

func fix69Near(got interface{}, want float64) bool {
	return math.Abs(petStatNumberValue(got)-want) < 1e-9
}

func TestFIX69_SkillsAndItemsKeepRuneDecimals(t *testing.T) {
	p := &Pet{Level: 50, GrowRate: 1}
	p.RecalculateStats()
	baseHit, baseDodge, baseCrit := petStatNumberValue(p.Property["finalHit"]), petStatNumberValue(p.Property["finalDodge"]), petStatNumberValue(p.Property["finalCritical"])

	gear := NewEquipmentStatBonuses()
	for prop, value := range map[int]float64{8: 0.6, 9: 0.075, 13: 0.3, 14: 0.25, 34: 0.06, 58: 0.3, 32: 0.0375, 59: 0.5, 60: 0.06} {
		gear.AddFeatureFloat(prop, value)
	}
	gear.AddFlat(14, 2)
	p.SetEquipmentBonuses(gear)
	skills := NewSkillStatBonuses()
	skills.AddDirect(8, 3)
	skills.AddDirect(14, 4)
	skills.AddDirect(15, 7)
	p.SetSkillBonuses(skills)
	for range 2 {
		p.RecalculateStats()
		for key, want := range map[string]float64{
			"finalHit": baseHit + 3.6, "finalDodge": baseDodge + 0.075, "finalCritical": baseCrit + 0.3, "finalDefy": 6.25,
			"finalRebornRate": 0.06, "finalDebuffResiRate": 0.3, "finalDebuffSuccRate": 0.0375, "finalPraDef": 0.5,
			"finalPraMagDef": 0.06, "finalReduceHurt1": 7, "finalReduceHurt2": 0, "finalResiDizzy": 0,
		} {
			if !fix69Near(p.Property[key], want) {
				t.Errorf("%s = %v, want %v", key, p.Property[key], want)
			}
		}
	}
	for range 2 {
		shown := p.ToDTO()["data"].(map[string]interface{})["property"].(map[string]interface{})
		for _, row := range stats.DebuffResistRows {
			if !fix69Near(shown[row], 0.3) {
				t.Errorf("shown %s = %v, want 0.3", row, shown[row])
			}
		}
		for _, row := range stats.DebuffAccuracyRows {
			if !fix69Near(shown[row], 0.0375) {
				t.Errorf("shown %s = %v, want 0.0375", row, shown[row])
			}
		}
	}
}

func TestFIX69_WingFeatherControlResistsReachTheirRows(t *testing.T) {
	p := &Pet{Level: 50, GrowRate: 1}
	gear := NewEquipmentStatBonuses()
	gear.AddFeatureFloat(20, 1)
	gear.AddFeatureFloat(23, 2)
	gear.AddFeatureFloat(30, 3)
	p.SetEquipmentBonuses(gear)
	p.RecalculateStats()
	if !fix69Near(p.Property["finalResiPoison"], 1) || !fix69Near(p.Property["finalResiLight"], 2) || !fix69Near(p.Property["finalResiRage"], 3) || !fix69Near(p.Property["finalEnhPhyHurt"], 0) {
		t.Fatalf("resist rows: %v %v %v, STVL %v", p.Property["finalResiPoison"], p.Property["finalResiLight"], p.Property["finalResiRage"], p.Property["finalEnhPhyHurt"])
	}
}
