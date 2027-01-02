// FIX_39 unit tests for ChangeSoul Attack/Defense pools, offhand (position, type) split, and FIX_118 B1 bounds.
package item

import (
	"testing"
)

func TestFix39_ChangeSoul_PoolsAndMaxBounds(t *testing.T) {
	attackPairs := [][2]int{{3, 0}, {6, 0}, {8, 0}, {9, 0}, {11, 0}, {7, 202}, {7, 203}, {7, 204}}
	defensePairs := [][2]int{{1, 0}, {2, 0}, {4, 0}, {5, 0}, {10, 0}, {12, 0}, {7, 200}, {7, 201}, {7, 205}}

	for _, pair := range attackPairs {
		pos, eqType := pair[0], pair[1]
		for i := 0; i < 100; i++ {
			pt := changeSoulRollPropType(pos, eqType)
			if pt < 1 || pt > 4 {
				t.Fatalf("attack pair (%d, %d) rolled non-attack soul prop %d", pos, eqType, pt)
			}
			val := changeSoulRollPropNum(pt)
			minV, maxV, ok := changeSoulPropRange(pt)
			if !ok || val < minV || val > maxV {
				t.Fatalf("prop %d rolled %d outside [%d, %d]", pt, val, minV, maxV)
			}
		}
	}

	for _, pair := range defensePairs {
		pos, eqType := pair[0], pair[1]
		for i := 0; i < 100; i++ {
			pt := changeSoulRollPropType(pos, eqType)
			if pt < 5 || pt > 8 {
				t.Fatalf("defense pair (%d, %d) rolled non-defense soul prop %d", pos, eqType, pt)
			}
			val := changeSoulRollPropNum(pt)
			minV, maxV, ok := changeSoulPropRange(pt)
			if !ok || val < minV || val > maxV {
				t.Fatalf("prop %d rolled %d outside [%d, %d]", pt, val, minV, maxV)
			}
		}
	}

	for i := 0; i < 300; i++ {
		defyVal := changeSoulRollPropNum(4)
		if defyVal < 1 || defyVal > 6 {
			t.Fatalf("Xuyen Phong Ngu (prop 4) rolled %d, must be in [1, 6]", defyVal)
		}
		reduceAllVal := changeSoulRollPropNum(7)
		if reduceAllVal < 1 || reduceAllVal > 8 {
			t.Fatalf("Mien Giam Toan Bo (prop 7) rolled %d, must be in [1, 8]", reduceAllVal)
		}
	}
}
