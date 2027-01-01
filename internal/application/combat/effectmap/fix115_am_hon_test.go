// FIX_115 Part D regression tests for Ám Hồn and Thiên Ma Giải Thể skill effect mappings.
package effectmap

import "testing"

func TestFix115_AmHonAndThienMaEffects(t *testing.T) {
	cases := []struct {
		codeName  string
		wantHit   int
		wantFront int
	}{
		{codeName: "SKILL116031", wantHit: 2080130000432, wantFront: 0},
		{codeName: "SKILL1000603", wantHit: 2080130000432, wantFront: 2080130010007},
		{codeName: "SKILL701733", wantHit: 2080130000432, wantFront: 0},
		{codeName: "SKILL116081", wantHit: 2080130000443, wantFront: 0},
	}

	for _, tc := range cases {
		eff, src := ResolveWithSource(Input{CodeName: tc.codeName, Type: 1, TargetType: 4, TargetNum: 1})
		if src != SourceCodeName {
			t.Fatalf("%s: expected source %q, got %q", tc.codeName, SourceCodeName, src)
		}
		if eff.Hit != tc.wantHit || eff.Front != tc.wantFront {
			t.Fatalf("%s: got hit=%d front=%d, want hit=%d front=%d", tc.codeName, eff.Hit, eff.Front, tc.wantHit, tc.wantFront)
		}
	}
}
