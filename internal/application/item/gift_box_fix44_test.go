// FIX_44 regression tests of the newbie and class equipment boxes, against the committed seeds and real templates.
package item

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
	pkgerrors "mcgame-server/pkg/errors"
)

var fix44Classes = map[int]string{1: "Chiến Binh", 2: "Nhạc Công", 3: "Danh Y", 4: "Xạ Thủ", 5: "Thợ Săn", 6: "Hiệp Sĩ"}

func newFix44World(t *testing.T, boxID, classID int) *fix43World {
	t.Helper()
	rows := giftseed.Rows(t, giftseed.NewbieBoxes, boxID)
	if len(rows) == 0 {
		t.Fatalf("box %d has no rows", boxID)
	}
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: int64(boxID), Name: fmt.Sprintf("Túi %d", boxID), Type: 550}}, giftseed.Equipment(t, rows), rows)
	w.char.ClassID = classID
	return w
}

func (w *fix43World) pieces() []*domainitem.Item {
	var out []*domainitem.Item
	for id, it := range w.repo.items {
		if id != 5000 {
			out = append(out, it)
		}
	}
	return out
}

func (w *fix43World) look(it *domainitem.Item) (color, prefix, quality int) {
	w.t.Helper()
	dto := w.svc.BuildClientItemDTO(it)
	if _, err := fmt.Sscan(fmt.Sprint(dto["color"]), &color); err != nil {
		w.t.Fatalf("color %#v", dto["color"])
	}
	if _, err := fmt.Sscan(fmt.Sprint(dto["preNameType"]), &prefix); err != nil {
		w.t.Fatalf("preNameType %#v", dto["preNameType"])
	}
	if _, err := fmt.Sscan(fmt.Sprint(it.Properties["q"]), &quality); err != nil {
		w.t.Fatalf("q %#v", it.Properties["q"])
	}
	return color, prefix, quality
}

func (w *fix43World) fillBag(free int) {
	w.repo.items = map[int64]*domainitem.Item{
		5000: {ID: 5000, CharacterID: w.char.ID, TemplateID: 0, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1},
	}
	size := w.svc.getMaxSlots(context.Background(), w.char.ID, domainitem.SlotTypeBag)
	for slot := 1; slot < size-free; slot++ {
		id := int64(7000 + slot)
		w.repo.items[id] = &domainitem.Item{ID: id, CharacterID: w.char.ID, TemplateID: 999999, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 99}
	}
}

func (w *fix43World) openWithFreeSlots(boxID, free int) error {
	w.fillBag(free)
	w.repo.items[5000].TemplateID = boxID
	_, _, err := w.svc.UseItem(context.Background(), w.char, 5000, &UseContext{})
	return err
}

func assertShare(t *testing.T, name string, hits, total int, want float64) {
	t.Helper()
	got := float64(hits) / float64(total)
	if limit := 5 * math.Sqrt(want*(1-want)/float64(total)); math.Abs(got-want) > limit {
		t.Fatalf("%s = %.4f over %d, want %.2f ± %.4f", name, got, total, want, limit)
	}
	t.Logf("%s = %d/%d = %.2f%%", name, hits, total, got*100)
}

func TestFix44_ExcellentWeaponBox(t *testing.T) {
	for _, classID := range []int{2, 5, 0} {
		t.Run(fmt.Sprintf("class%d", classID), func(t *testing.T) {
			w := newFix44World(t, 996, classID)
			const opens = 4000
			orange := 0
			weapons := make(map[int]int)
			for i := 0; i < opens; i++ {
				w.open(996)
				pieces := w.pieces()
				if len(pieces) != 1 || pieces[0].StackCount != 1 {
					t.Fatalf("got %d pieces, want 1 weapon", len(pieces))
				}
				tpl := w.manager.GetEquipment(pieces[0].TemplateID)
				if tpl.ReqLevel != 10 || tpl.Kind != 1 || (classID > 0 && !classAllowed(tpl.ReqClass, classID)) {
					t.Fatalf("%s: level %v kind %v class %s", tpl.Name, tpl.ReqLevel, tpl.Kind, tpl.ReqClass)
				}
				weapons[pieces[0].TemplateID]++
				color, prefix, quality := w.look(pieces[0])
				switch {
				case prefix != 5:
					t.Fatalf("prefix %d is not Trác Việt", prefix)
				case color == 3 && quality == 15:
				case color == 4 && quality == 20:
					orange++
				default:
					t.Fatalf("colour %d quality %d", color, quality)
				}
			}
			if want := map[bool]int{true: 1, false: 6}[classID > 0]; len(weapons) != want {
				t.Fatalf("weapons %v, want %d kinds", weapons, want)
			}
			assertShare(t, "orange Trác Việt", orange, opens, 0.10)
		})
	}
}

func TestFix44_ClassSetBoxes(t *testing.T) {
	boxes := []struct{ id, level, color int }{{1068, 20, 4}, {1069, 30, 4}, {1108, 10, 3}, {1109, 20, 3}, {1110, 30, 3}}
	for _, box := range boxes {
		for classID, name := range fix44Classes {
			t.Run(fmt.Sprintf("%d_%s", box.id, name), func(t *testing.T) {
				w := newFix44World(t, box.id, classID)
				w.open(box.id)
				positions := make(map[int]bool)
				for _, it := range w.pieces() {
					tpl := w.manager.GetEquipment(it.TemplateID)
					if int(tpl.ReqLevel) > box.level || int(tpl.ReqLevel) <= box.level-10 || tpl.T != -1 {
						t.Fatalf("%s: level %v, expiry %v in the level %d set", tpl.Name, tpl.ReqLevel, tpl.T, box.level)
					}
					if tpl.ReqClass != "" && !classAllowed(tpl.ReqClass, classID) {
						t.Fatalf("%s belongs to class %s", tpl.Name, tpl.ReqClass)
					}
					positions[int(tpl.Position)] = true
					color, prefix, quality := w.look(it)
					if color != box.color || prefix < 1 || prefix > 5 || (box.color == 3 && (prefix != 5 || quality != 15)) {
						t.Fatalf("%s: colour %d prefix %d quality %d", tpl.Name, color, prefix, quality)
					}
				}
				if len(w.pieces()) != 12 || len(positions) != 12 {
					t.Fatalf("%d pieces on %d positions, want 12", len(w.pieces()), len(positions))
				}
			})
		}
	}
}

func classAllowed(list string, classID int) bool {
	return strings.Contains(list, fmt.Sprintf("|%d|", classID))
}

func TestFix44_WishBoxRollsEachPieceAlone(t *testing.T) {
	for _, boxID := range []int{1068, 1069} {
		for _, classID := range []int{2, 5} {
			w := newFix44World(t, boxID, classID)
			const opens = 1000
			prefixes := make(map[int]int)
			mixed := 0
			for i := 0; i < opens; i++ {
				w.open(boxID)
				seen := make(map[int]bool)
				for _, it := range w.pieces() {
					color, prefix, _ := w.look(it)
					if color != 4 {
						t.Fatalf("colour %d, want orange", color)
					}
					prefixes[prefix]++
					seen[prefix] = true
				}
				if len(seen) > 1 {
					mixed++
				}
			}
			for prefix := 1; prefix <= 4; prefix++ {
				assertShare(t, fmt.Sprintf("box %d class %d prefix %d", boxID, classID, prefix), prefixes[prefix], opens*12, 0.225)
			}
			assertShare(t, fmt.Sprintf("box %d class %d Trác Việt", boxID, classID), prefixes[5], opens*12, 0.10)
			if mixed < opens*99/100 {
				t.Fatalf("only %d of %d sets mix prefixes: pieces do not roll alone", mixed, opens)
			}
		}
	}
}

func TestFix44_WornSetRaisesStats(t *testing.T) {
	for _, classID := range []int{1, 2} {
		w := newFix44World(t, 1108, classID)
		w.open(1108)
		for _, it := range w.pieces() {
			tpl := w.manager.GetEquipment(it.TemplateID)
			if _, err := w.svc.EquipItem(context.Background(), w.char.ID, it.ID, domainitem.EquipSlot(-1)); err != nil {
				t.Fatalf("equip %s: %v", tpl.Name, err)
			}
		}
		base, worn := make(map[int]float64), w.svc.AggregateEquipmentStats(context.Background(), w.char.ID)
		for _, it := range w.pieces() {
			if it.SlotType != domainitem.SlotTypeEquipped {
				t.Fatalf("%d is not worn", it.TemplateID)
			}
			tpl := w.manager.GetEquipment(it.TemplateID)
			base[character.EquipmentPropToStat(int(tpl.MainProp1))] += tpl.MainPropNum1
			base[character.EquipmentPropToStat(int(tpl.MainProp2))] += tpl.MainPropNum2
		}
		if len(base) < 4 {
			t.Fatalf("class %d: only %d stats compared", classID, len(base))
		}
		for prop, white := range base {
			if got := float64(worn.Flat[prop]); prop > 0 && white > 0 && got < white*1.5 {
				t.Fatalf("class %d prop %d = %v worn, white base %v", classID, prop, got, white)
			}
		}
	}
}

func TestFix44_MoneyBoxes(t *testing.T) {
	for _, boxID := range []int{845, 1106, 1107} {
		w := newFix44World(t, boxID, 0)
		result := w.open(boxID)
		if w.char.GoldBind != 1000 || w.char.Gold != 10000 || len(w.pieces()) != 0 {
			t.Fatalf("box %d: goldBind %d gold %d items %d", boxID, w.char.GoldBind, w.char.Gold, len(w.pieces()))
		}
		grants, _ := result["granted_currencies"].([]GrantedCurrencyResult)
		if len(grants) != 1 || grants[0].ClientKey != "goldBind" || grants[0].Delta != 1000 || w.repo.items[5000] != nil {
			t.Fatalf("box %d: grants %+v", boxID, grants)
		}
	}
}

func TestFix44_LevellingBoxGivesThreeBooks(t *testing.T) {
	w := newFix44World(t, 997, 0)
	for free := 0; free < 3; free++ {
		if err := w.openWithFreeSlots(997, free); !errors.Is(err, pkgerrors.ErrInventoryFull) || w.repo.items[5000] == nil {
			t.Fatalf("%d free slots: err %v, box %v", free, err, w.repo.items[5000])
		}
	}
	if err := w.openWithFreeSlots(997, 3); err != nil {
		t.Fatalf("3 free slots: %v", err)
	}
	w.open(997)
	if got := w.received(); len(got) != 3 || got[1140] != 1 || got[329] != 1 || got[2056] != 1 {
		t.Fatalf("received %v", got)
	}
}

func TestFix44_SetBoxesNeedTwelveSlots(t *testing.T) {
	for _, boxID := range []int{1068, 1069, 1108, 1109, 1110} {
		w := newFix44World(t, boxID, 2)
		if err := w.openWithFreeSlots(boxID, 11); !errors.Is(err, pkgerrors.ErrInventoryFull) || w.repo.items[5000] == nil {
			t.Fatalf("box %d with 11 slots: %v", boxID, err)
		}
		for _, it := range w.repo.items {
			if it.ItemType == domainitem.ItemTypeEquipment {
				t.Fatalf("box %d left %d behind after a refusal", boxID, it.TemplateID)
			}
		}
		if err := w.openWithFreeSlots(boxID, 12); err != nil {
			t.Fatalf("box %d with 12 slots: %v", boxID, err)
		}
	}
}

func TestFix44_SetBoxesRefuseClassless(t *testing.T) {
	for _, boxID := range []int{1068, 1069, 1108, 1109, 1110} {
		w := newFix44World(t, boxID, 0)
		if err := w.openWithFreeSlots(boxID, 40); !errors.Is(err, ErrClassRequired) || w.repo.items[5000] == nil {
			t.Fatalf("box %d: err %v", boxID, err)
		}
	}
}
