// FIX_42 domain tests: spent points stay separate from the virtualization aptitude and are fully refunded.
package pet

import "testing"

func TestFIX42_ResetAttributePointsKeepsVirtualAptitude(t *testing.T) {
	p := &Pet{Level: 10, GrowRate: 1, AptStrength: 1000, AptStrengthEx: 300, AttrPoints: 10, CreatureData: map[string]interface{}{"id": 1, "attStrength": 5}}
	p.RecalculateStats()
	base := p.Property["finalStrength"].(int)
	if got := p.AllocateAttributePoints(4, 0, 3, 0, 0); got != 7 {
		t.Fatalf("allocated=%d", got)
	}
	if p.Property["finalStrength"].(int) != base+4 || p.AttrPoints != 3 {
		t.Fatalf("strength=%v points=%d", p.Property["finalStrength"], p.AttrPoints)
	}
	if got := p.ResetAttributePoints(); got != 7 {
		t.Fatalf("refunded=%d", got)
	}
	if p.AttrPoints != 10 || p.DistributedAttrPoints != 0 || p.AptStrengthEx != 300 || p.Property["finalStrength"].(int) != base {
		t.Fatalf("after reset points=%d ex=%d strength=%v", p.AttrPoints, p.AptStrengthEx, p.Property["finalStrength"])
	}
	if p.ResetAttributePoints() != 0 {
		t.Fatal("second reset must not mint points")
	}
}
