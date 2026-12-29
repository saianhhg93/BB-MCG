// FIX_88 Part A: checks of zzz_fix88_wrong_pet_gifts.sql (Platinum Egg 6983 rows and manifest order).
package item

import (
	"reflect"
	"strings"
	"testing"

	"mcgame-server/internal/testsupport/giftseed"
)

func TestFix88Seed_PlatinumEggHasSevenGuaranteedRows(t *testing.T) {
	want := map[int]int{
		2335: 26,
		4162: 1,
		3836: 1,
		4595: 2,
		6769: 16,
		653:  4,
		6883: 1,
	}
	rows := giftseed.Rows(t, giftseed.WrongPetGifts)
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}
	seenIDs := make(map[int64]bool, len(rows))
	got := make(map[int]int, len(rows))
	for _, row := range rows {
		if row.ID < 357001 || row.ID > 357007 || seenIDs[row.ID] {
			t.Fatalf("row id %d is duplicate or out of range 357001..357007", row.ID)
		}
		seenIDs[row.ID] = true
		if row.ItemID != 6983 || row.Type != 29 {
			t.Fatalf("row %d: item_id=%v type=%v, want 6983/29", row.ID, row.ItemID, row.Type)
		}
		if row.Payload["guaranteed"] != true {
			t.Fatalf("row %d: guaranteed=%v, want true", row.ID, row.Payload["guaranteed"])
		}
		got[int(row.AwardID)] += int(row.Count)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Platinum Egg 6983 awards = %v, want %v", got, want)
	}
}

func TestFix88Seed_ManifestAppliesAfterOldGiftSeeds(t *testing.T) {
	list := giftseed.Read(t, "auto_apply_seeds.txt")
	target := "apply " + giftseed.WrongPetGifts
	targetIdx := strings.Index(list, target)
	if targetIdx < 0 {
		t.Fatalf("manifest missing %q", target)
	}
	predecessors := []string{
		giftseed.AutoMatch,
		giftseed.NewbieBoxes,
		giftseed.SkillKeys,
		giftseed.SpecificBox,
		"zzz_fix77_medals_spirituality_awards.sql",
		"zzz_fix78_spirit_items.sql",
		"zzz_fix79_stage_rewards.sql",
	}
	for _, prev := range predecessors {
		idx := strings.Index(list, "apply "+prev)
		if idx < 0 {
			t.Fatalf("manifest missing predecessor %q", prev)
		}
		if targetIdx <= idx {
			t.Fatalf("manifest order invalid: %s at %d, %s at %d", prev, idx, giftseed.WrongPetGifts, targetIdx)
		}
	}
}
