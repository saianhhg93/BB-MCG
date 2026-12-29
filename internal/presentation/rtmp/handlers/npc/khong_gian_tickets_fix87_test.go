// FIX_87 Part A ticket tests: quest bag (K2), expiry (K1), mixed expired/valid, rollback, and old-dungeon regression.
package npc_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"go.uber.org/zap/zaptest"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

type failCreateRunRepo struct {
	*dtMemRunRepo
}

func (r *failCreateRunRepo) CreateRun(context.Context, string, int64, int, int, time.Time, time.Time, []int64) (int64, error) {
	return 0, errors.New("forced create run failure")
}

func newItemSvcForTest(repo domainitem.Repository, d *dungeonTrip) *appitem.Service {
	svc := appitem.NewService(repo, zaptest.NewLogger(d.t))
	svc.SetGameDataManager(d.gd)
	svc.SetCharacterRepository(d.charRepo)
	return svc
}

type failDeleteCharItemRepo struct {
	*dtMemItemRepo
	failCharID int64
}

func (r *failDeleteCharItemRepo) Delete(ctx context.Context, id int64) error {
	it, err := r.dtMemItemRepo.FindByID(ctx, id)
	if err == nil && it != nil && it.CharacterID == r.failCharID {
		return errors.New("forced delete failure")
	}
	return r.dtMemItemRepo.Delete(ctx, id)
}

func TestKhongGian_TicketPriorityAndExpiry(t *testing.T) {
	t.Run("expired plus valid keeps expired and takes valid", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1)
		expiredExp := now.Add(-time.Hour).UnixMilli()
		validExp := now.Add(time.Hour).UnixMilli()
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, expiredExp)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 1, true, validExp)

		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1)
		books := allItemsOf(t, d, 1, kgTicketID)
		if len(books) != 1 || books[0].SlotIndex != 0 || books[0].Properties["t"] != strconv.FormatInt(expiredExp, 10) {
			t.Fatalf("expected only expired book in slot 0 to remain, got %+v", books)
		}
	})

	t.Run("expired in bag plus valid in quest bag takes quest bag", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1)
		expiredExp := now.Add(-time.Hour).UnixMilli()
		validExp := now.Add(time.Hour).UnixMilli()
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, expiredExp)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeQuestBag, 2, true, validExp)

		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1)
		books := allItemsOf(t, d, 1, kgTicketID)
		if len(books) != 1 || books[0].SlotType != domainitem.SlotTypeBag || books[0].Properties["t"] != strconv.FormatInt(expiredExp, 10) {
			t.Fatalf("expected only expired bag book to remain, got %+v", books)
		}
	})

	t.Run("valid in both bags prefers regular bag", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1)
		exp := now.Add(time.Hour).UnixMilli()
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeBag, 0, true, exp)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeQuestBag, 0, true, exp)

		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1)
		books := allItemsOf(t, d, 1, kgTicketID)
		if len(books) != 1 || books[0].SlotType != domainitem.SlotTypeQuestBag {
			t.Fatalf("expected quest bag book to remain, got %+v", books)
		}
	})

	t.Run("valid only in quest bag enters", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1)
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeQuestBag, 3, true, now.Add(time.Hour).UnixMilli())
		d.script(1, kgEntryKey)
		d.at(kgFloor1Map, 1)
		if len(allItemsOf(t, d, 1, kgTicketID)) != 0 {
			t.Fatal("quest bag book was not consumed")
		}
	})
}

func TestKhongGian_OldDungeonQuestBagAndNoExpiryCheck(t *testing.T) {
	t.Run("old dungeon accepts ticket in quest bag", func(t *testing.T) {
		d, now := newKhongGianTrip(t, 14, 1)
		d.charRepo.chars[1].Level = 60
		giveBookAt(t, d, 1, 293, domainitem.SlotTypeQuestBag, 1, false, now.Add(time.Hour).UnixMilli())
		d.script(1, "inst_door_enter_kho_bau_dai_mac")
		d.at(500, 1)
		if len(allItemsOf(t, d, 1, 293)) != 0 {
			t.Fatal("quest bag ticket 293 was not consumed")
		}
	})

	t.Run("old dungeon ignores expired timestamp", func(t *testing.T) {
		d, now := newKhongGianTrip(t, 14, 1)
		d.charRepo.chars[1].Level = 60
		giveBookAt(t, d, 1, 293, domainitem.SlotTypeBag, 0, false, now.Add(-24*time.Hour).UnixMilli())
		d.script(1, "inst_door_enter_kho_bau_dai_mac")
		d.at(500, 1)
		if len(allItemsOf(t, d, 1, 293)) != 0 {
			t.Fatal("expired ticket 293 should still work for old dungeon")
		}
	})
}

func TestKhongGian_RollbackPreservesBagSlotBoundAndExpiry(t *testing.T) {
	t.Run("create run failure", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2)
		exp1 := now.Add(30 * time.Minute).UnixMilli()
		exp2 := now.Add(90 * time.Minute).UnixMilli()
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeQuestBag, 5, true, exp1)
		giveBookAt(t, d, 2, kgTicketID, domainitem.SlotTypeBag, 7, false, exp2)
		d.runSvc = dungeonrun.NewService(&failCreateRunRepo{dtMemRunRepo: d.runRepo})
		d.runSvc.SetClock(func() time.Time { return *now })
		d.npcH.SetDungeonRunService(d.runSvc)

		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1, 2)
		if !d.heard(1, "hoàn lại vé") {
			t.Fatalf("expected rollback message on CreateRun failure, got %v", d.said(1))
		}

		b1 := allItemsOf(t, d, 1, kgTicketID)
		if len(b1) != 1 || b1[0].SlotType != domainitem.SlotTypeQuestBag || b1[0].SlotIndex != 5 || !b1[0].IsBound || b1[0].Properties["t"] != strconv.FormatInt(exp1, 10) {
			t.Fatalf("member 1 book not restored identically: %+v", b1)
		}
		b2 := allItemsOf(t, d, 2, kgTicketID)
		if len(b2) != 1 || b2[0].SlotType != domainitem.SlotTypeBag || b2[0].SlotIndex != 7 || b2[0].IsBound || b2[0].Properties["t"] != strconv.FormatInt(exp2, 10) {
			t.Fatalf("member 2 book not restored identically: %+v", b2)
		}
	})

	t.Run("member 2 deduction failure", func(t *testing.T) {
		d, now := newKhongGianTrip(t, kgVillageMap, 1, 2)
		wrapped := &failDeleteCharItemRepo{dtMemItemRepo: d.itemRepo, failCharID: 2}
		d.itemSvc = newItemSvcForTest(wrapped, d)
		d.npcH.SetItemService(d.itemSvc)

		exp1 := now.Add(45 * time.Minute).UnixMilli()
		exp2 := now.Add(75 * time.Minute).UnixMilli()
		giveBookAt(t, d, 1, kgTicketID, domainitem.SlotTypeQuestBag, 4, true, exp1)
		giveBookAt(t, d, 2, kgTicketID, domainitem.SlotTypeBag, 3, true, exp2)

		d.script(1, kgEntryKey)
		d.at(kgVillageMap, 1, 2)
		if !d.heard(1, "Không thể trừ vé") {
			t.Fatalf("expected deduction failure message, got %v", d.said(1))
		}

		b1 := allItemsOf(t, d, 1, kgTicketID)
		if len(b1) != 1 || b1[0].SlotType != domainitem.SlotTypeQuestBag || b1[0].SlotIndex != 4 || !b1[0].IsBound || b1[0].Properties["t"] != strconv.FormatInt(exp1, 10) {
			t.Fatalf("member 1 book not restored identically after member 2 failure: %+v", b1)
		}
		b2 := allItemsOf(t, d, 2, kgTicketID)
		if len(b2) != 1 || b2[0].SlotType != domainitem.SlotTypeBag || b2[0].SlotIndex != 3 || !b2[0].IsBound || b2[0].Properties["t"] != strconv.FormatInt(exp2, 10) {
			t.Fatalf("member 2 book changed after failure: %+v", b2)
		}
	})
}
