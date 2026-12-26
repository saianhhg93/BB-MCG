// FIX_76: level tables, repair of old values and the attribute formula of the Tiểu Tinh Linh panels.
package fairy

import "testing"

func TestFIX76_LevelsStartAtTheirThreshold(t *testing.T) {
	for i, threshold := range LevelExp {
		if Level(threshold) != i+1 || (i > 0 && Level(threshold-1) != i) {
			t.Fatalf("exp %d: level %d", threshold, Level(threshold))
		}
	}
	for i, threshold := range GrowExp {
		if GrowLevel(threshold) != i+1 || (i > 0 && GrowLevel(threshold-1) != i) {
			t.Fatalf("grow exp %d: level %d", threshold, GrowLevel(threshold))
		}
	}
	if len(LevelExp) != MaxLevel || len(GrowExp) != MaxGrowLevel {
		t.Fatal("table size")
	}
	for _, bad := range []int64{-5, 0} {
		if NormalizeExp(bad) != StartExp || NormalizeGrowExp(bad) != StartGrowExp {
			t.Fatalf("%d is not repaired", bad)
		}
	}
	if NormalizeExp(1<<40) != LevelExp[MaxLevel-1] || NormalizeSatiety(-1) != 0 || NormalizeSatiety(20000) != MaxSatiety {
		t.Fatal("upper bounds")
	}
}

func TestFIX76_SatietyRaisesTheConversion(t *testing.T) {
	last := -1.0
	for satiety := 0; satiety <= 7500; satiety += 100 {
		now := Conversion(StartGrowExp, satiety)
		if now <= last {
			t.Fatalf("satiety %d: %v after %v", satiety, now, last)
		}
		last = now
	}
	if Conversion(StartGrowExp, 0) != 0 || last != 0.2 || Conversion(StartGrowExp, MaxSatiety) != 0.2 || Conversion(GrowExp[MaxGrowLevel-1], MaxSatiety) != 0.4 {
		t.Fatalf("bounds: %v", last)
	}
	if got := AttributeBonus(15, 15, LevelExp[MaxLevel-1], GrowExp[MaxGrowLevel-1], MaxSatiety); got != 196 {
		t.Fatalf("full Thần Chết spirit = %d, want 0.4*(15+19*25) = 196", got)
	}
}

func TestFIX76_GuardOfReadsOnlyTheGuard(t *testing.T) {
	entry := func(state int) map[string]interface{} {
		return map[string]interface{}{"state": state, "exp": 0, "gexp": 0, "doh": 7500, "ste": 100.0, "steG": 1.0, "skillFlag": map[string]interface{}{"s2": 6227, "s1": 5917}}
	}
	if GuardOf(map[string]interface{}{"fairy": map[string]interface{}{"1": entry(0)}}) != nil || GuardOf(nil) != nil {
		t.Fatal("a resting fairy guards")
	}
	guard := GuardOf(map[string]interface{}{"fairy": map[string]interface{}{"1": entry(0), "2": entry(1)}})
	if guard == nil || guard.ID != 2 || guard.Attributes.Strength != 20 || len(guard.SkillIDs) != 2 || guard.SkillIDs[0] != 5917 {
		t.Fatalf("%+v", guard)
	}
}
