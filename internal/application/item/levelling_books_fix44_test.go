// FIX_44 tests of reading the three one-hour books.
package item

import (
	"context"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestFix44_BooksStartOneHourBuffs(t *testing.T) {
	for bookID, buffID := range map[int]int{1140: 762, 329: 314, 2056: 1365} {
		w := newFix43World(t, []models.ItemTemplateTemplate{{ID: int64(bookID), Name: "Sách", Type: 500}}, nil, nil)
		if err := w.openWithFreeSlots(bookID, 10); err == nil || w.repo.items[5000] == nil {
			t.Fatalf("book %d must be kept without a buff service", bookID)
		}
		buffs := &awardEffectTestBuffService{}
		w.svc.SetBuffService(buffs)
		result := w.open(bookID)
		if len(buffs.requests) != 1 || buffs.requests[0].BuffID != buffID || buffs.requests[0].Duration != time.Hour {
			t.Fatalf("book %d: requests %+v", bookID, buffs.requests)
		}
		if result["granted_buffs"] == nil || result["teleport_map_id"] != nil || w.repo.items[5000] != nil {
			t.Fatalf("book %d: result %#v", bookID, result)
		}
	}
}

func TestFix44_MultiUseReadsEveryBook(t *testing.T) {
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: 1140, Name: "Sách", Type: 500}}, nil, nil)
	buffs := &awardEffectTestBuffService{}
	w.svc.SetBuffService(buffs)
	w.repo.items[5000] = &domainitem.Item{ID: 5000, CharacterID: w.char.ID, TemplateID: 1140, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: 5}
	result, err := w.svc.UseMultiItem(context.Background(), w.char, 5000, 3, 0, 0)
	if err != nil || len(buffs.requests) != 3 || w.repo.items[5000].StackCount != 2 || result["granted_buffs"] == nil {
		t.Fatalf("err %v, requests %d, result %#v", err, len(buffs.requests), result)
	}
}
