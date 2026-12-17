// Regression tests for FIX_20.3 character stats normalization (PropDebuffResist, FinalAdds[13]/[71], no NormalizeRatePropValue cliff).
package character

import "testing"

func TestEquipStats_DebuffResistAndNormalizeRateNoCliff(t *testing.T) {
	c := &Character{}
	bonuses := NewEquipmentStatBonuses()
	bonuses.AddFloat(PropDebuffHit, 3.5)
	bonuses.AddFloat(PropDebuffResist, 4.2)
	c.ApplyEquipmentBonuses(bonuses)

	if c.FinalDebuffSuccRate != 3.5 {
		t.Fatalf("FinalDebuffSuccRate = %v, want 3.5 (PropDebuffResist must not pollute hit)", c.FinalDebuffSuccRate)
	}
	if c.FinalDebuffResiRate != 4.2 {
		t.Fatalf("FinalDebuffResiRate = %v, want 4.2", c.FinalDebuffResiRate)
	}
	if got := NormalizeRatePropValue(PropFinalPhysReduce, 0.5); got != 0.5 {
		t.Fatalf("NormalizeRatePropValue(0.5) = %v, want 0.5 without 100x cliff", got)
	}
}
