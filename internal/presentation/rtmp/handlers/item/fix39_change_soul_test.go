// FIX_39 unit tests for ChangeSoul Attack/Defense pools, [min, max] bounds (Defy <= 6%), and partial/full rules.
package item

import (
	"testing"
)

func TestFix39_ChangeSoul_PoolsAndMaxBounds(t *testing.T) {
	attackPositions := []int{3, 6, 7, 8, 9, 11}
	defensePositions := []int{1, 2, 4, 5, 10, 12}

	for _, pos := range attackPositions {
		for i := 0; i < 100; i++ {
			pt := changeSoulRollPropType(pos)
			if pt < 1 || pt > 4 {
				t.Fatalf("attack position %d rolled non-attack soul prop %d", pos, pt)
			}
			val := changeSoulRollPropNum(pt, 0)
			minV, maxV := changeSoulPropRange(pt, 0)
			if val < minV || val > maxV {
				t.Fatalf("prop %d rolled %d outside [%d, %d]", pt, val, minV, maxV)
			}
		}
	}

	for _, pos := range defensePositions {
		for i := 0; i < 100; i++ {
			pt := changeSoulRollPropType(pos)
			if pt < 5 || pt > 8 {
				t.Fatalf("defense position %d rolled non-defense soul prop %d", pos, pt)
			}
			val := changeSoulRollPropNum(pt, 0)
			minV, maxV := changeSoulPropRange(pt, 0)
			if val < minV || val > maxV {
				t.Fatalf("prop %d rolled %d outside [%d, %d]", pt, val, minV, maxV)
			}
		}
	}

	for i := 0; i < 300; i++ {
		defyVal := changeSoulRollPropNum(4, 0)
		if defyVal < 1 || defyVal > 6 {
			t.Fatalf("Xuyen Phong Ngu (prop 4) rolled %d, must be in [1, 6]", defyVal)
		}
		reduceAllVal := changeSoulRollPropNum(7, 0)
		if reduceAllVal < 1 || reduceAllVal > 4 {
			t.Fatalf("Mien Giam Toan Bo (prop 7) rolled %d, must be in [1, 4]", reduceAllVal)
		}
	}
}
