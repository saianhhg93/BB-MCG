// FIX_45: skill book keys, spirit shard and the items that only explain themselves, against the committed seed.
package item

import (
	"context"
	"errors"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
	pkgerrors "mcgame-server/pkg/errors"
)

func newFix45World(t *testing.T, id int, kind float64) *fix43World {
	t.Helper()
	return newFix43World(t, []models.ItemTemplateTemplate{{ID: int64(id), Name: "Vật phẩm", Type: kind}}, nil, giftseed.Rows(t, giftseed.SkillKeys, id))
}

func TestFix45_SkillKeysGiveOneBookOfTheirElement(t *testing.T) {
	books := map[int]map[int]bool{1578: {}, 1564: {}}
	for _, id := range []int{1574, 1575, 1576, 1577, 1725} {
		books[1578][id] = true
	}
	for _, id := range []int{1126, 1127, 1128, 1549, 1550, 1551, 1552, 1553, 1554, 1555, 1556, 1557, 1558, 1560, 1561, 1562, 1563} {
		books[1564][id] = true
	}
	for key, allowed := range books {
		w := newFix45World(t, key, 509)
		seen := map[int]bool{}
		for i := 0; i < 1500; i++ {
			w.open(key)
			got := w.received()
			if len(got) != 1 || w.repo.items[5000] != nil {
				t.Fatalf("key %d: got %v, key left %v", key, got, w.repo.items[5000])
			}
			for id, count := range got {
				if !allowed[id] || count != 1 {
					t.Fatalf("key %d gave %d x%d", key, id, count)
				}
				seen[id] = true
			}
		}
		if len(seen) != len(allowed) {
			t.Fatalf("key %d gave %d of %d books", key, len(seen), len(allowed))
		}
	}
}

func TestFix45_SkillKeyIsKeptWhenBagIsFull(t *testing.T) {
	for _, key := range []int{1578, 1564} {
		w := newFix45World(t, key, 509)
		w.fillBag(0)
		w.repo.items[5000].TemplateID, w.repo.items[5000].StackCount = key, 2
		before := len(w.repo.items)
		_, _, err := w.svc.UseItem(context.Background(), w.char, 5000, &UseContext{})
		if !errors.Is(err, pkgerrors.ErrInventoryFull) {
			t.Fatalf("err = %v, want full bag", err)
		}
		if w.repo.items[5000].StackCount != 2 || len(w.repo.items) != before {
			t.Fatal("key was consumed with a full bag")
		}
	}
}

func TestFix45_SpiritShardGivesHundredPoints(t *testing.T) {
	w := newFix45World(t, 4724, 550)
	w.char.PvePoint = 7
	result := w.open(4724)
	if w.char.PvePoint != 107 || w.repo.items[5000] != nil {
		t.Fatalf("points %d, shard left %v", w.char.PvePoint, w.repo.items[5000])
	}
	granted, _ := result["granted_currencies"].([]GrantedCurrencyResult)
	if len(granted) != 1 || granted[0].ClientKey != "pvePoint" || granted[0].Delta != 100 {
		t.Fatalf("currency push = %#v", granted)
	}
}

func TestFix45_HintItemsAreNeverConsumed(t *testing.T) {
	for id, kind := range map[int]float64{PetSpecialViewCardID: 525, SpaceWingCertificate: 518, SummonStoneID: 550} {
		w := newFix45World(t, id, kind)
		result := w.open(id)
		if left := w.repo.items[5000]; left == nil || left.StackCount != 1 {
			t.Fatalf("item %d was consumed", id)
		}
		if result["message"] != usageHints[id] || w.char.MysteryCrystal != 0 {
			t.Fatalf("item %d result = %#v", id, result)
		}
	}
}

func TestFix45_SpaceWingBagGivesCertificate(t *testing.T) {
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 7281, Name: "Túi", Type: 550}}, nil, giftseed.Rows(t, giftseed.AutoMatch, 7281))
	w.open(7281)
	if got := w.received(); len(got) != 1 || got[SpaceWingCertificate] != 1 {
		t.Fatalf("bag gave %v", got)
	}
	if err := w.openWithFreeSlots(7281, 0); !errors.Is(err, pkgerrors.ErrInventoryFull) {
		t.Fatalf("err = %v, want full bag", err)
	}
	if w.repo.items[5000].SlotType != domainitem.SlotTypeBag {
		t.Fatal("bag was lost")
	}
}
