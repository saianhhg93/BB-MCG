// FIX_46 regression tests of the punching, material, festival, love, mount, flight, tiger and crystal boxes.
// The award rows and the equipment templates come from the committed seeds.
package item

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
	pkgerrors "mcgame-server/pkg/errors"
)

type fix46Mounts struct {
	added map[int]int
	err   error
}

func (m *fix46Mounts) AddDressTime(_ context.Context, _ int64, dressID, minutes int) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	m.added[dressID] += minutes
	return time.Now().Add(time.Duration(minutes) * time.Minute).UnixMilli(), nil
}

func newFix46World(t *testing.T, boxID int) (*fix43World, *fix46Mounts) {
	t.Helper()
	rows := giftseed.Rows(t, giftseed.SpecificBox, boxID)
	if len(rows) == 0 {
		t.Fatalf("box %d has no rows", boxID)
	}
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: int64(boxID), Name: fmt.Sprintf("Túi %d", boxID), Type: 550}}, giftseed.Equipment(t, rows), rows)
	mounts := &fix46Mounts{added: map[int]int{}}
	w.svc.SetMountGranter(mounts)
	return w, mounts
}

func (w *fix43World) byLevel() map[string]int {
	got := make(map[string]int)
	for _, it := range w.pieces() {
		got[fmt.Sprintf("%d/%d", it.TemplateID, it.ColorCode+1)] += it.StackCount
	}
	return got
}

func levels(count int, templates []int, from, to int) map[string]int {
	want := make(map[string]int)
	for _, id := range templates {
		for level := from; level <= to; level++ {
			want[fmt.Sprintf("%d/%d", id, level)] = count
		}
	}
	return want
}

func TestFix46_DiamondAndMaterialBoxes(t *testing.T) {
	common, rare := []int{7, 18, 27, 25, 22}, []int{24, 28, 26, 21, 23}
	cases := map[int]map[string]int{
		1186: levels(10, []int{16}, 1, 2), 1187: levels(10, []int{16}, 1, 3), 1188: levels(10, []int{16}, 1, 4),
		1206: levels(10, common, 2, 2), 1207: levels(10, common, 3, 3), 1208: levels(10, common, 4, 4),
		1209: levels(10, rare, 2, 2), 1210: levels(10, rare, 3, 3), 1211: levels(10, rare, 4, 4),
	}
	for boxID, want := range cases {
		w, _ := newFix46World(t, boxID)
		w.open(boxID)
		if got := w.byLevel(); !reflect.DeepEqual(got, want) {
			t.Errorf("box %d gave %v, want %v", boxID, got, want)
		}
	}
}

func TestFix46_NeedsEveryFreeSlotBeforeTheBoxIsTaken(t *testing.T) {
	for boxID, slots := range map[int]int{1186: 2, 1187: 3, 1188: 4, 1207: 5, 1211: 5, 1327: 8, 7298: 8, 6719: 1, 7292: 1, 4793: 2} {
		w, _ := newFix46World(t, boxID)
		if err := w.openWithFreeSlots(boxID, slots-1); !errors.Is(err, pkgerrors.ErrInventoryFull) {
			t.Fatalf("box %d with %d free slots: %v", boxID, slots-1, err)
		}
		if box := w.repo.items[5000]; box == nil || box.StackCount != 1 || w.pets.contractCalls != 0 {
			t.Fatalf("box %d was taken although the bag is full", boxID)
		}
		for _, it := range w.pieces() {
			if it.TemplateID != 999999 {
				t.Fatalf("box %d left a partial reward %d", boxID, it.TemplateID)
			}
		}
		if err := w.openWithFreeSlots(boxID, slots); err != nil || w.repo.items[5000] != nil {
			t.Fatalf("box %d with %d free slots: %v", boxID, slots, err)
		}
	}
}

func TestFix46_LanternBoxShares(t *testing.T) {
	groups := map[string][]int{
		"dumpling": {1297, 1298, 1299, 1300, 1301}, "key": {1309}, "material": {7, 18, 21, 22, 23, 24, 25, 26, 27, 28},
		"gem": {55, 56, 57, 58, 59, 89, 90, 91, 92, 93, 94, 95, 96, 2251}, "book": {1304},
	}
	group := make(map[int]string)
	for name, ids := range groups {
		for _, id := range ids {
			group[id] = name
		}
	}
	w, _ := newFix46World(t, 1308)
	const opens = 40000
	hits, seen := make(map[string]int), make(map[int]bool)
	for i := 0; i < opens; i++ {
		w.repo.nextID = 1
		w.open(1308)
		got := w.pieces()
		if len(got) != 1 || got[0].StackCount != 1 || group[got[0].TemplateID] == "" {
			t.Fatalf("unexpected reward %v", w.received())
		}
		name := group[got[0].TemplateID]
		if name == "material" && got[0].ColorCode != 3 {
			t.Fatalf("material level %d, want 4", got[0].ColorCode+1)
		}
		hits[name]++
		seen[got[0].TemplateID] = true
	}
	assertShare(t, "Dã Thú Cuồng Vũ", hits["book"], opens, 0.10)
	for _, name := range []string{"dumpling", "key", "material", "gem"} {
		assertShare(t, name, hits[name], opens, 0.225)
	}
	if len(seen) != len(group) {
		t.Fatalf("only %d of %d rewards ever dropped", len(seen), len(group))
	}
}

func TestFix46_LoveBoxHasAllEightRewards(t *testing.T) {
	w, _ := newFix46World(t, 1327)
	w.open(1327)
	want := map[int]int{1303: 9, 1033: 1, 721: 1, 1036: 1, 719: 5, 731: 1, 718: 1, 1325: 1}
	if got := w.received(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, it := range w.pieces() {
		if it.Properties["t"] != "-1" {
			t.Fatalf("item %d expiry %v, want permanent", it.TemplateID, it.Properties["t"])
		}
	}
}

func TestFix46_MountBoxesUnlockTheNamedMount(t *testing.T) {
	for boxID, dressID := range map[int]int{4803: 9, 4804: 10, 4805: 11, 6492: 20, 6635: 6, 6636: 7} {
		w, mounts := newFix46World(t, boxID)
		result := w.open(boxID)
		if !reflect.DeepEqual(mounts.added, map[int]int{dressID: 43200}) || len(w.pieces()) != 0 || w.repo.items[5000] != nil {
			t.Fatalf("box %d: mounts %v, items %v", boxID, mounts.added, w.received())
		}
		if granted := result["granted_mounts"].([]GrantedMountResult); len(granted) != 1 || granted[0].DressID != dressID {
			t.Fatalf("box %d: %#v", boxID, granted)
		}
		if boxID == 6635 && !strings.Contains(fmt.Sprint(result["message"]), "Ma Tinh Chi Vương") {
			t.Fatalf("message %v", result["message"])
		}
	}
	w, mounts := newFix46World(t, 4084)
	for i := 0; i < 500; i++ {
		w.open(4084)
	}
	if len(mounts.added) != 7 {
		t.Fatalf("event box gave %v, want all seven timed mounts", mounts.added)
	}
}

func TestFix46_MountBoxIsKeptWhenNothingIsGranted(t *testing.T) {
	w, mounts := newFix46World(t, 6635)
	mounts.err = ErrMountPermanent
	if err := w.openWithFreeSlots(6635, 5); !errors.Is(err, ErrMountPermanent) || w.repo.items[5000] == nil {
		t.Fatalf("err %v, box %v", err, w.repo.items[5000])
	}
	w.svc.SetMountGranter(nil)
	if err := w.openWithFreeSlots(6635, 5); err == nil || w.repo.items[5000] == nil {
		t.Fatalf("without a mount service: err %v, box %v", err, w.repo.items[5000])
	}
}

func TestFix46_MountChoiceBoxListsFiveBoxes(t *testing.T) {
	w, _ := newFix46World(t, 6632)
	var got []int
	for _, choice := range choicesOf(t, w.open(6632)) {
		got = append(got, choice.ID)
	}
	if !reflect.DeepEqual(got, []int{4803, 4804, 6492, 6635, 6636}) {
		t.Fatalf("choices %v", got)
	}
}

func (w *fix43World) assertOrangeFlight(it *domainitem.Item) {
	w.t.Helper()
	tpl := w.manager.GetEquipment(it.TemplateID)
	dto := w.svc.BuildClientItemDTO(it)
	if tpl.Kind != 10 || tpl.Color != 4 || fmt.Sprint(dto["color"]) != "4" {
		w.t.Fatalf("%s: kind %v template colour %v sent colour %v", tpl.Name, tpl.Kind, tpl.Color, dto["color"])
	}
	expiry, ok := ParseInstanceExpiryMs(it.Properties)
	left := time.Until(time.UnixMilli(expiry))
	if !ok || left < 30*24*time.Hour-time.Minute || left > 30*24*time.Hour+time.Minute {
		w.t.Fatalf("%s: expires in %v", tpl.Name, left)
	}
}

func TestFix46_FlightBoxes(t *testing.T) {
	w, _ := newFix46World(t, 6719)
	seen := make(map[int]bool)
	for i := 0; i < 2000; i++ {
		w.open(6719)
		got := w.pieces()
		if len(got) != 1 || got[0].StackCount != 1 {
			t.Fatalf("got %v", w.received())
		}
		w.assertOrangeFlight(got[0])
		seen[got[0].TemplateID] = true
	}
	if len(seen) != 11 {
		t.Fatalf("%d flight items dropped, want 11", len(seen))
	}
	w, _ = newFix46World(t, 7292)
	w.open(7292)
	if got := w.pieces(); len(got) != 1 || got[0].TemplateID != 2436 {
		t.Fatalf("got %v", w.received())
	}
	w.assertOrangeFlight(w.pieces()[0])
}

func TestFix46_StarSoulTigerAndCrystalBoxes(t *testing.T) {
	w, _ := newFix46World(t, 4793)
	w.open(4793)
	if got := w.received(); !reflect.DeepEqual(got, map[int]int{3228: 100}) {
		t.Fatalf("star soul box gave %v", got)
	}

	w, _ = newFix46World(t, 7298)
	w.open(7298)
	if !reflect.DeepEqual(w.pets.templateIDs, []int{2290}) || w.pets.awardQuality != 1.5 || w.pets.contractCalls != 1 {
		t.Fatalf("tiger box: pets %v quality %v", w.pets.templateIDs, w.pets.awardQuality)
	}
	if want := map[int]int{6972: 1, 1870: 1, 1335: 1, 427: 5, 325: 1, 326: 1, 1140: 1, 5: 50}; !reflect.DeepEqual(w.received(), want) {
		t.Fatalf("tiger box gave %v", w.received())
	}

	for i, amount := range []int64{10, 50, 100, 200, 300, 500, 1000} {
		w, _ = newFix46World(t, 3712+i)
		result := w.open(3712 + i)
		grants, _ := result["granted_currencies"].([]GrantedCurrencyResult)
		if w.char.GoldBind != amount || len(grants) != 1 || grants[0].ClientKey != "goldBind" || grants[0].Delta != amount || w.char.Gold != 10000 {
			t.Fatalf("crystal box %d: goldBind %d, %#v", 3712+i, w.char.GoldBind, grants)
		}
	}
}

func TestFix46_YouthBoxGivesPurpleWingAndBurinBoxes(t *testing.T) {
	w, _ := newFix46World(t, 6995)
	want := map[int]int{6575: 4, 4162: 2, 3377: 1, 4595: 2, 6769: 16, 3984: 1, 653: 3, 6492: 2}
	if err := w.openWithFreeSlots(6995, len(want)-1); err == nil || w.repo.items[5000] == nil {
		t.Fatalf("the box must stay when one slot is missing: %v", err)
	}
	w, _ = newFix46World(t, 6995)
	w.open(6995)
	if !reflect.DeepEqual(w.received(), want) {
		t.Fatalf("got %v", w.received())
	}
}
