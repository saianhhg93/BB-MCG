// FIX_118 B1 tests for Soul Stone ranges, offhand (position, type) pools, pet exclusion, and Go/TS sync.
package item

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

func TestFix118B1_SoulPropRangesAndUncappedRoll(t *testing.T) {
	want := map[int][2]int{
		1: {1, 14},
		2: {1, 14},
		3: {1, 6},
		4: {1, 6},
		5: {1, 14},
		6: {1, 14},
		7: {1, 8},
		8: {1, 16},
	}
	for propType, wantRange := range want {
		gotMin, gotMax, ok := SoulPropRange(propType)
		if !ok {
			t.Fatalf("missing SoulPropRange(%d)", propType)
		}
		if gotMin != wantRange[0] || gotMax != wantRange[1] {
			t.Errorf("SoulPropRange(%d) = [%d, %d], want [%d, %d]", propType, gotMin, gotMax, wantRange[0], wantRange[1])
		}
	}
	if _, _, ok := SoulPropRange(99); ok {
		t.Errorf("unexpected SoulPropRange(99) ok=true")
	}
}

func TestFix118B1_SoulPoolMatrix(t *testing.T) {
	attackPositions := []int{3, 6, 8, 9, 11}
	defensePositions := []int{1, 2, 4, 5, 10, 12}
	for _, pos := range attackPositions {
		for _, eqType := range []int{0, 101, 200, 204} {
			if got := SoulPoolForEquip(pos, eqType); !slices.Equal(got, SoulAttackPool) {
				t.Errorf("SoulPoolForEquip(%d, %d) = %v, want %v", pos, eqType, got, SoulAttackPool)
			}
		}
	}
	for _, pos := range defensePositions {
		for _, eqType := range []int{0, 101, 200, 204} {
			if got := SoulPoolForEquip(pos, eqType); !slices.Equal(got, SoulDefensePool) {
				t.Errorf("SoulPoolForEquip(%d, %d) = %v, want %v", pos, eqType, got, SoulDefensePool)
			}
		}
	}
	for _, eqType := range []int{202, 203, 204} {
		if got := SoulPoolForEquip(7, eqType); !slices.Equal(got, SoulAttackPool) {
			t.Errorf("SoulPoolForEquip(7, %d) = %v, want %v", eqType, got, SoulAttackPool)
		}
		if !SoulPropAllowedForEquip(7, eqType, 1) || SoulPropAllowedForEquip(7, eqType, 5) {
			t.Errorf("unexpected SoulPropAllowedForEquip for (7, %d)", eqType)
		}
	}
	for _, eqType := range []int{200, 201, 205} {
		if got := SoulPoolForEquip(7, eqType); !slices.Equal(got, SoulDefensePool) {
			t.Errorf("SoulPoolForEquip(7, %d) = %v, want %v", eqType, got, SoulDefensePool)
		}
		if !SoulPropAllowedForEquip(7, eqType, 5) || SoulPropAllowedForEquip(7, eqType, 3) {
			t.Errorf("unexpected SoulPropAllowedForEquip for (7, %d)", eqType)
		}
	}
	for _, pos := range []int{0, 13, 50, 51, 52, 56} {
		if got := SoulPoolForEquip(pos, 200); len(got) != 0 {
			t.Errorf("SoulPoolForEquip(%d, 200) = %v, want empty", pos, got)
		}
	}
	if got := SoulPoolForEquip(7, 999); len(got) != 0 {
		t.Errorf("SoulPoolForEquip(7, 999) = %v, want empty", got)
	}
}

func parseTSIntSet(t *testing.T, src, name string) []int {
	t.Helper()
	re := regexp.MustCompile(`export const ` + regexp.QuoteMeta(name) + ` = new Set\(\[([^\]]*)\]\)`)
	m := re.FindStringSubmatch(src)
	if len(m) != 2 {
		t.Fatalf("could not find TS set %s", name)
	}
	numRe := regexp.MustCompile(`\d+`)
	var out []int
	for _, tok := range numRe.FindAllString(m[1], -1) {
		v, err := strconv.Atoi(tok)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

func TestFix118B1_GoAndTSSoulRulesMatch(t *testing.T) {
	tsPath := filepath.Join("..", "..", "..", "dashboard", "src", "lib", "item-options.ts")
	raw, err := os.ReadFile(tsPath)
	if err != nil {
		t.Fatalf("read %s: %v", tsPath, err)
	}
	src := string(raw)

	optRe := regexp.MustCompile(`\{\s*type:\s*(\d+),\s*label:\s*"[^"]+",\s*group:\s*"(attack|defense)",\s*min:\s*(\d+),\s*max:\s*(\d+)\s*\}`)
	matches := optRe.FindAllStringSubmatch(src, -1)
	if len(matches) != len(SoulPropRanges) {
		t.Fatalf("TS SOUL_OPTIONS count = %d, Go SoulPropRanges count = %d", len(matches), len(SoulPropRanges))
	}
	for _, m := range matches {
		propType, _ := strconv.Atoi(m[1])
		group := m[2]
		minVal, _ := strconv.Atoi(m[3])
		maxVal, _ := strconv.Atoi(m[4])
		goMin, goMax, ok := SoulPropRange(propType)
		if !ok || goMin != minVal || goMax != maxVal {
			t.Errorf("soul %d mismatch: TS=[%d,%d] Go=[%d,%d] ok=%v", propType, minVal, maxVal, goMin, goMax, ok)
		}
		inAttack := slices.Contains(SoulAttackPool, propType)
		inDefense := slices.Contains(SoulDefensePool, propType)
		if (group == "attack" && !inAttack) || (group == "defense" && !inDefense) {
			t.Errorf("soul %d group mismatch: TS=%s Go attack=%v defense=%v", propType, group, inAttack, inDefense)
		}
	}

	if got, want := parseTSIntSet(t, src, "SOUL_ATTACK_POSITIONS"), []int{3, 6, 8, 9, 11}; !slices.Equal(got, want) {
		t.Errorf("TS SOUL_ATTACK_POSITIONS = %v, want %v", got, want)
	}
	if got, want := parseTSIntSet(t, src, "SOUL_DEFENSE_POSITIONS"), []int{1, 2, 4, 5, 10, 12}; !slices.Equal(got, want) {
		t.Errorf("TS SOUL_DEFENSE_POSITIONS = %v, want %v", got, want)
	}
	if got, want := parseTSIntSet(t, src, "SOUL_OFFHAND_ATTACK_TYPES"), []int{202, 203, 204}; !slices.Equal(got, want) {
		t.Errorf("TS SOUL_OFFHAND_ATTACK_TYPES = %v, want %v", got, want)
	}
	if got, want := parseTSIntSet(t, src, "SOUL_OFFHAND_DEFENSE_TYPES"), []int{200, 201, 205}; !slices.Equal(got, want) {
		t.Errorf("TS SOUL_OFFHAND_DEFENSE_TYPES = %v, want %v", got, want)
	}
}
