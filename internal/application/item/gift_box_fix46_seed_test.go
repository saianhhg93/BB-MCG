// FIX_46 checks of the committed seed: owned boxes, row ids, manifest order, no overlap with the generator output,
// and unchanged odds for groups without a weight.
package item

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
)

var fix46RowsPerBox = map[int]int{
	1186: 2, 1187: 3, 1188: 4, 1206: 5, 1207: 5, 1208: 5, 1209: 5, 1210: 5, 1211: 5, 1308: 31, 1327: 8,
	3712: 1, 3713: 1, 3714: 1, 3715: 1, 3716: 1, 3717: 1, 3718: 1, 4084: 7, 4793: 1, 4803: 1, 4804: 1, 4805: 1,
	6492: 1, 6632: 5, 6635: 1, 6636: 1, 6719: 11, 6995: 8, 7031: 14, 7292: 1, 7298: 9,
	6247: 6, 6813: 7, 6999: 9, 7009: 8, 7017: 8, 7018: 9, 7032: 11, 7052: 9, 7222: 9,
}

func TestFix46Seed_OwnsExactlyItsBoxes(t *testing.T) {
	count, ids := make(map[int]int), make(map[int64]bool)
	for _, row := range giftseed.Rows(t, giftseed.SpecificBox) {
		if ids[row.ID] || row.ID < 292000 || row.ID > 292999 {
			t.Fatalf("row id %d is repeated or out of range", row.ID)
		}
		ids[row.ID] = true
		count[int(row.ItemID)]++
	}
	if len(count) != len(fix46RowsPerBox) {
		t.Fatalf("boxes %v", count)
	}
	for id, want := range fix46RowsPerBox {
		if count[id] != want {
			t.Fatalf("box %d has %d rows, want %d", id, count[id], want)
		}
	}
}

func TestFix46Seed_IsNotOverwrittenByTheGenerator(t *testing.T) {
	for _, row := range giftseed.Rows(t, giftseed.AutoMatch) {
		if fix46RowsPerBox[int(row.ItemID)] > 0 {
			t.Fatalf("FIX_43 seed still writes box %d", int(row.ItemID))
		}
	}
	list := giftseed.Read(t, "auto_apply_seeds.txt")
	first, second := strings.Index(list, "apply "+giftseed.AutoMatch), strings.Index(list, "apply "+giftseed.SpecificBox)
	if first < 0 || second < first {
		t.Fatalf("manifest order: FIX_43 at %d, FIX_46 at %d", first, second)
	}
}

func TestFix46_UnweightedGroupsStayUniform(t *testing.T) {
	svc := NewService(newItemServiceTestRepo(), nil)
	picker := newAwardPicker(svc.randomIntInclusive, nil)
	pool := []*models.ItemAwardTemplate{
		{AwardID: 1, Rate: 100, Payload: map[string]interface{}{"group": "a"}},
		{AwardID: 2, Rate: 100, Payload: map[string]interface{}{"group": "b"}},
		{AwardID: 3, Rate: 100, Payload: map[string]interface{}{"group": "b"}},
	}
	const rolls = 20000
	hits := 0
	for i := 0; i < rolls; i++ {
		if picker.Pick(1, pool)[0].AwardID == 1 {
			hits++
		}
	}
	assertShare(t, "group a", hits, rolls, 0.5)
}

func TestFix46_PurpleWingBoxIsInEveryBoxThatNamesIt(t *testing.T) {
	want := map[int]int{6247: 1, 6813: 1, 6999: 1, 7009: 1, 7017: 1, 7018: 2, 7032: 1, 7052: 1, 7222: 1}
	wantPets := map[int]string{6999: "2290 ", 7032: "2290 2281 ", 7052: "2290 ", 7222: "2290 "}
	got, pets := make(map[int]int), make(map[int]string)
	for _, row := range giftseed.Rows(t, giftseed.SpecificBox) {
		box := int(row.ItemID)
		if want[box] == 0 {
			continue
		}
		if row.Type == 29 && row.AwardID == 3377 {
			got[box] += int(row.Count)
		}
		if row.Type == 12 {
			pets[box] += fmt.Sprint(row.AwardID, " ")
		}
	}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(pets, wantPets) {
		t.Fatalf("wing boxes %v, pets %v", got, pets)
	}
}

func TestFix46_DiscountBoxOffersTheListedBoxes(t *testing.T) {
	var offered []int
	for _, row := range giftseed.Rows(t, giftseed.SpecificBox) {
		if row.ItemID != 7031 {
			continue
		}
		if row.Payload["choose"] != true || row.Type != 29 || row.Count != 1 {
			t.Fatalf("row %d is not a choice of one item", row.ID)
		}
		offered = append(offered, int(row.AwardID))
	}
	if !reflect.DeepEqual(offered, []int{6778, 6779, 6661, 6662, 3377, 6664, 6665, 6666, 6667, 6668, 6669, 6670, 6671, 6672}) {
		t.Fatalf("offered %v", offered)
	}
}
