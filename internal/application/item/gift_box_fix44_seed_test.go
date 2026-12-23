// FIX_44 checks of the committed seed: owned boxes, row ids, no overlap with the FIX_43 generator output.
package item

import (
	"strings"
	"testing"

	"mcgame-server/internal/testsupport/giftseed"
)

var fix44RowsPerBox = map[int]int{845: 1, 996: 6, 997: 3, 1068: 72, 1069: 72, 1106: 1, 1107: 1, 1108: 72, 1109: 72, 1110: 72}

func TestFix44Seed_OwnsExactlyItsBoxes(t *testing.T) {
	count := make(map[int]int)
	ids := make(map[int64]bool)
	for _, row := range giftseed.Rows(t, giftseed.NewbieBoxes) {
		if ids[row.ID] || row.ID < 290000 || row.ID > 290999 {
			t.Fatalf("row id %d is repeated or out of range", row.ID)
		}
		ids[row.ID] = true
		count[int(row.ItemID)]++
	}
	if len(count) != len(fix44RowsPerBox) {
		t.Fatalf("boxes %v", count)
	}
	for id, want := range fix44RowsPerBox {
		if count[id] != want {
			t.Fatalf("box %d has %d rows, want %d", id, count[id], want)
		}
	}
}

func TestFix44Seed_IsNotOverwrittenByTheGenerator(t *testing.T) {
	for _, row := range giftseed.Rows(t, giftseed.AutoMatch) {
		if fix44RowsPerBox[int(row.ItemID)] > 0 {
			t.Fatalf("FIX_43 seed still writes box %d", int(row.ItemID))
		}
	}
	list := giftseed.Read(t, "auto_apply_seeds.txt")
	first, second := strings.Index(list, "apply "+giftseed.AutoMatch), strings.Index(list, "apply "+giftseed.NewbieBoxes)
	if first < 0 || second < first {
		t.Fatalf("manifest order: FIX_43 at %d, FIX_44 at %d", first, second)
	}
}
