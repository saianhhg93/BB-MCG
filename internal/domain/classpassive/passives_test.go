// FIX_63(A) domain table tests: verifies exact 112 single-class passive skill IDs and non-contiguous orderings.
package classpassive

import "testing"

func TestAllSkillIDs_Exact112AndNonContiguous(t *testing.T) {
	ids := AllSkillIDs()
	if len(ids) != 112 {
		t.Fatalf("len(AllSkillIDs()) = %d, want 112", len(ids))
	}
	seen := map[int]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("duplicate skill ID %d", id)
		}
		seen[id] = true
	}

	if _, ok := Lookup(1788); !ok {
		t.Fatalf("expected Cường Thể lv9 (1788)")
	}
	if _, ok := Lookup(1724); ok {
		t.Fatalf("1724 must not be registered (Cường Thể lv9 is 1788)")
	}
	if spec, ok := Lookup(1977); !ok || spec.DebuffResist != 1 {
		t.Fatalf("Thần Thánh Trị Liệu lv1 (1977) = %+v ok=%v, want DebuffResist=1", spec, ok)
	}
	if spec, ok := Lookup(2177); !ok || spec.PetCatchRateBonus != 2 {
		t.Fatalf("Phục Pháp Thuật lv2 (2177) = %+v ok=%v, want PetCatchRateBonus=2", spec, ok)
	}
	if spec, ok := Lookup(2176); !ok || spec.PetCatchRateBonus != 3 {
		t.Fatalf("Phục Pháp Thuật lv3 (2176) = %+v ok=%v, want PetCatchRateBonus=3", spec, ok)
	}
	if spec, ok := Lookup(3423); !ok || !spec.IgnoreCounterProp || spec.CriticalDamage != 50 {
		t.Fatalf("Linh Năng Minh Mẫn (3423) = %+v ok=%v, want IgnoreCounterProp+CritDmg=50", spec, ok)
	}
	for _, excluded := range []int{3430, 3431, 3406, 3432, 3433, 3408, 4817, 3102, 3112, 3948} {
		if _, ok := Lookup(excluded); ok {
			t.Fatalf("excluded skill %d must not be in classpassive registry", excluded)
		}
	}
}
