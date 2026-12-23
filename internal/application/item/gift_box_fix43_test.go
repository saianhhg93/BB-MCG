// FIX_43 regression tests of the item service against the rows of the committed seed files.
package item

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"

	"go.uber.org/zap"
)

type fix43World struct {
	t       *testing.T
	svc     *Service
	repo    *itemServiceTestRepo
	manager *gamedata.Manager
	pets    *awardEffectTestPetService
	char    *character.Character
}

func newFix43World(t *testing.T, boxes []models.ItemTemplateTemplate, equips []models.EquiptTemplateTemplate, rows []models.ItemAwardTemplate) *fix43World {
	t.Helper()
	w := &fix43World{t: t, repo: newItemServiceTestRepo(), manager: gamedata.NewManager(nil, zap.NewNop()), pets: &awardEffectTestPetService{}}
	known := make(map[int64]bool)
	for _, box := range boxes {
		box.UseType, box.StackMax = 1, 99
		known[box.ID] = true
		w.load(models.TableItemTemplate, box)
	}
	for _, eq := range equips {
		w.load(models.TableEquiptTemplate, eq)
	}
	for _, row := range rows {
		w.load(models.TableItemAward, row)
		if id := int64(row.AwardID); row.Type == 29 && !known[id] {
			known[id] = true
			w.load(models.TableItemTemplate, models.ItemTemplateTemplate{ID: id, Name: "Vật phẩm " + strconv.FormatInt(id, 10), Type: 508, UseType: 4, StackMax: 99})
		}
	}
	w.svc = NewService(w.repo, zap.NewNop())
	w.svc.SetGameDataManager(w.manager)
	w.svc.SetPetService(w.pets)
	w.char = &character.Character{ID: 9, Level: 100, Gold: 10000, BagSlots: 60}
	return w
}

func (w *fix43World) load(table string, row interface{}) {
	w.t.Helper()
	raw, err := json.Marshal(row)
	if err != nil {
		w.t.Fatalf("marshal %s: %v", table, err)
	}
	if err := w.manager.GetCache().LoadTable(table, []json.RawMessage{raw}); err != nil {
		w.t.Fatalf("load %s: %v", table, err)
	}
}

func (w *fix43World) open(boxID int) map[string]interface{} {
	w.t.Helper()
	w.repo.items = make(map[int64]*domainitem.Item)
	w.repo.items[5000] = &domainitem.Item{ID: 5000, CharacterID: w.char.ID, TemplateID: boxID, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 50, StackCount: 1}
	_, result, err := w.svc.UseItem(context.Background(), w.char, 5000, &UseContext{})
	if err != nil {
		w.t.Fatalf("open box %d: %v", boxID, err)
	}
	return result
}

func (w *fix43World) received() map[int]int {
	got := make(map[int]int)
	for id, it := range w.repo.items {
		if id != 5000 {
			got[it.TemplateID] += it.StackCount
		}
	}
	return got
}

func choicesOf(t *testing.T, result map[string]interface{}) []*GiftBoxChoice {
	t.Helper()
	box, ok := result["gift_box"].(*GiftBoxData)
	if !ok || box == nil {
		t.Fatalf("expected a choose-one panel, got %#v", result)
	}
	if box.GetNum != 1 {
		t.Fatalf("GetNum = %d, want 1", box.GetNum)
	}
	return box.Choices
}

func TestFix43_FashionBoxExpiresAfterOneDay(t *testing.T) {
	for _, boxID := range []int{5330, 5331} {
		w := newFix43World(t,
			[]models.ItemTemplateTemplate{{ID: int64(boxID), Name: "Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)1", Type: 550, Description: "Nhận Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)"}},
			[]models.EquiptTemplateTemplate{{ID: 2065, Name: "Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)", Kind: 11, Type: 1100, T: 1440}},
			giftseed.Rows(t, giftseed.AutoMatch, boxID))
		before := time.Now()
		w.open(boxID)
		if got := w.received(); len(got) != 1 || got[2065] != 1 {
			t.Fatalf("box %d gave %v, want one fashion 2065", boxID, got)
		}
		for id, it := range w.repo.items {
			if id == 5000 {
				continue
			}
			text, _ := it.Properties["t"].(string)
			millis, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				t.Fatalf("expiry %#v: %v", it.Properties["t"], err)
			}
			if off := time.UnixMilli(millis).Sub(before.Add(24 * time.Hour)); off < -2*time.Second || off > time.Minute {
				t.Fatalf("expiry is %s away from one day", off)
			}
		}
	}
}

func TestFix43_ExpireMinutesOverridesPermanentEquipment(t *testing.T) {
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 70, Name: "Túi", Type: 550}},
		[]models.EquiptTemplateTemplate{{ID: 2430, Name: "Thời trang", Kind: 11, Type: 1100, T: -1}},
		[]models.ItemAwardTemplate{{ID: 1, ItemID: 70, AwardID: 2430, Type: 19, Count: 1, Rate: 100, Payload: map[string]interface{}{"guaranteed": true, "expire_minutes": 43200}}})
	w.open(70)
	for id, it := range w.repo.items {
		if id == 5000 {
			continue
		}
		millis, err := strconv.ParseInt(it.Properties["t"].(string), 10, 64)
		if days := time.Until(time.UnixMilli(millis)).Hours() / 24; err != nil || days < 29.9 || days > 30.1 {
			t.Fatalf("expiry in %.2f days, want 30 (%v)", days, err)
		}
	}
}

func TestFix43_OrangeWingBoxOffersThreeOrangeWings(t *testing.T) {
	w := newFix43World(t,
		[]models.ItemTemplateTemplate{{ID: 3846, Name: "Túi Quà Cánh Cam", Type: 550, Description: "Chọn nhận 1 Cánh Ác Ma, Cánh Bích Không, \nCánh Thiên Sứ phẩm chất cam"}},
		[]models.EquiptTemplateTemplate{{ID: 1676, Kind: 13}, {ID: 1677, Kind: 13}, {ID: 1678, Kind: 13}},
		giftseed.Rows(t, giftseed.FairyWings, 3846))
	choices := choicesOf(t, w.open(3846))
	if len(choices) != 3 {
		t.Fatalf("got %d choices, want 3", len(choices))
	}
	for i, c := range choices {
		eq := w.manager.GetEquipment(c.ID)
		if c.ID != 1676+i || c.TableType != 19 || c.Quality != 16 || eq == nil || eq.Kind != 13 {
			t.Fatalf("choice %d = %+v, want orange wing %d", i, c, 1676+i)
		}
	}
	if len(w.received()) != 0 {
		t.Fatalf("opening the panel must not grant anything")
	}
}

func TestFix43_CentaurBoxAlwaysGivesPetAndRollsBonusAlone(t *testing.T) {
	w := newFix43World(t,
		[]models.ItemTemplateTemplate{{ID: 4190, Name: "Túi Quà Hắc Nhân Mã", Type: 550, Description: "Chứa 1 Hắc Nhân Mã phẩm chất 1.5 \n(cấp độ mang theo là 80), ngoài ra có cơ hội \nnhận được Đôi Cánh Thần Kỳ"}},
		nil, giftseed.Rows(t, giftseed.AutoMatch, 4190))
	const opens = 2000
	bonus := 0
	for i := 0; i < opens; i++ {
		w.pets.contractCalls = 0
		w.open(4190)
		if w.pets.contractCalls != 1 || len(w.pets.templateIDs) != 1 || w.pets.templateIDs[0] != 1672 || w.pets.awardQuality != 1.5 {
			t.Fatalf("open %d: pet %v growth %v calls %d", i, w.pets.templateIDs, w.pets.awardQuality, w.pets.contractCalls)
		}
		for id, n := range w.received() {
			if id != 4191 || n != 1 {
				t.Fatalf("unexpected bonus %d x%d", id, n)
			}
			bonus++
		}
	}
	if bonus < opens*2/100 || bonus > opens*9/100 {
		t.Fatalf("bonus dropped %d/%d, want about 5%%", bonus, opens)
	}
}

func TestFix43_PetBoxIsRefusedWithoutRoom(t *testing.T) {
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 4190, Name: "Túi Quà Hắc Nhân Mã", Type: 550}}, nil, giftseed.Rows(t, giftseed.AutoMatch, 4190))
	w.pets.capacityConfigured = true
	w.repo.items[5000] = &domainitem.Item{ID: 5000, CharacterID: 9, TemplateID: 4190, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 1}
	if _, _, err := w.svc.UseItem(context.Background(), w.char, 5000, &UseContext{}); err == nil {
		t.Fatal("expected an error when the pet bag is full")
	}
	if w.pets.contractCalls != 0 || w.repo.items[5000] == nil || w.repo.items[5000].StackCount != 1 {
		t.Fatalf("the box must stay untouched when the pet bag is full")
	}
}

func TestFix43_RespectBoxDrawsOneOfSevenListedItems(t *testing.T) {
	want := map[int]bool{1367: true, 2331: true, 2480: true, 3719: true, 5248: true, 5353: true, 5968: true}
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 3981, Name: "Túi Quà Cung Kính", Type: 509}}, nil, giftseed.Rows(t, giftseed.AutoMatch, 3981))
	seen := make(map[int]bool)
	for i := 0; i < 400; i++ {
		w.open(3981)
		got := w.received()
		if len(got) != 1 {
			t.Fatalf("open %d gave %v, want exactly one item", i, got)
		}
		for id := range got {
			if !want[id] {
				t.Fatalf("item %d is not in the description", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != len(want) {
		t.Fatalf("saw %d of %d listed items", len(seen), len(want))
	}
}

func TestFix43_DemonWingBoxGivesPlainWing(t *testing.T) {
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 3000, Name: "Túi Quà Cánh Ác Ma", Type: 550, Description: "Nhấp đôi để mở túi quà"}},
		[]models.EquiptTemplateTemplate{{ID: 1677, Name: "Cánh Ác Ma", Kind: 13, Type: 1300, T: -1}}, giftseed.Rows(t, giftseed.FairyWings, 3000))
	w.open(3000)
	if got := w.received(); len(got) != 1 || got[1677] != 1 {
		t.Fatalf("got %v, want one wing 1677", got)
	}
	for id, it := range w.repo.items {
		if id != 5000 && domainitem.EquipmentDisplayColorFromColorCode(it.ColorCode) != 0 {
			t.Fatalf("wing colour code %d, want plain", it.ColorCode)
		}
	}
}

func TestFix43_NestedFeatherBoxOpensLevelFourPanel(t *testing.T) {
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 5036, Name: "Túi Quà Đặc Quyền Lông Vũ Cấp 4", Type: 550}, {ID: 3428, Name: "Túi Quà Lông Vũ Cấp 4", Type: 550}},
		nil, giftseed.Rows(t, giftseed.AutoMatch, 5036, 3428))
	w.open(5036)
	if got := w.received(); len(got) != 1 || got[3428] != 1 {
		t.Fatalf("got %v, want one box 3428", got)
	}
	choices := choicesOf(t, w.open(3428))
	if len(choices) < 2 {
		t.Fatalf("expected a list of level 4 feathers, got %d", len(choices))
	}
	for _, c := range choices {
		if c.TableType != 29 || c.ID < 3102 || c.ID > 3123 {
			t.Fatalf("choice %+v is not a level 4 feather", c)
		}
	}
}

func TestFix43_DefaultBoxesOnlyGiveTheFourCategories(t *testing.T) {
	materials := map[int]bool{7: true, 18: true, 21: true, 22: true, 23: true, 24: true, 25: true, 26: true, 27: true, 28: true}
	for _, boxID := range []int{6, 194, 847} {
		w := newFix43World(t, []models.ItemTemplateTemplate{{ID: int64(boxID), Name: "Túi", Type: 550}}, nil, giftseed.Rows(t, giftseed.AutoMatch, boxID))
		hits := make(map[string]int)
		for i := 0; i < 1200; i++ {
			w.open(boxID)
			got := w.received()
			if len(got) != 1 {
				t.Fatalf("box %d gave %v, want one item", boxID, got)
			}
			for id, n := range got {
				kind := ""
				switch {
				case materials[id] && n >= 1 && n <= 10:
					kind = "material"
				case (id >= 55 && id <= 59 || id >= 89 && id <= 96 || id == 2251) && n >= 1 && n <= 10:
					kind = "gem"
				case id == 16 && n == 5:
					kind = "diamond"
				case id >= 275 && id <= 279 && n == 1:
					kind = "pill"
				default:
					t.Fatalf("box %d gave %d x%d outside the four categories", boxID, id, n)
				}
				hits[kind]++
			}
		}
		for _, kind := range []string{"material", "gem", "diamond", "pill"} {
			if hits[kind] < 220 || hits[kind] > 380 {
				t.Fatalf("box %d: %v, want about 300 of each", boxID, hits)
			}
		}
	}
}

func TestFix43_PackageOpenCostNeverUsesOriginalPrice(t *testing.T) {
	cases := []struct {
		itemType float64
		text     string
		want     int64
	}{
		{550, "Cần dùng 2550 Vàng để mở, giá gốc 3000 Vàng", 2550},
		{550, "Cần tiêu phí 1080 vàng để mở", 1080},
		{550, "Mở nhận 1 phi hành Tuần Lộc Trên Không (30 Ngày). Cần 999 vàng để mở", 999},
		{550, "Mở nhận 5000 Vàng", 0},
		{550, "Giá gốc 3000 Vàng", 0},
		{500, "Cần dùng 2550 Vàng để mở", 0},
	}
	for _, tc := range cases {
		if got := PackageOpenCost(&models.ItemTemplateTemplate{Type: tc.itemType, Description: tc.text}); got != tc.want {
			t.Fatalf("%q costs %d, want %d", tc.text, got, tc.want)
		}
	}
}
