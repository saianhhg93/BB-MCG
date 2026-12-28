// FIX_86_R1 tests verifying R1 (count & consume counter before taking items) and R2 (rollback ledger & Undo error logging).
package festival

import (
	"context"
	"errors"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func snapshotQuestBagItems(itemRepo *tetTestItemRepo, charID int64) map[int64]int {
	snap := make(map[int64]int)
	for _, it := range itemRepo.items {
		if it.CharacterID == charID && it.SlotType == domainitem.SlotTypeQuestBag {
			snap[it.ID] = it.StackCount
		}
	}
	return snap
}

func assertQuestBagUnchanged(t *testing.T, label string, before, after map[int64]int) {
	t.Helper()
	if len(before) != len(after) {
		t.Fatalf("%s: quest bag item count changed: before=%v after=%v", label, before, after)
	}
	for id, qty := range before {
		if got, ok := after[id]; !ok || got != qty {
			t.Fatalf("%s: quest bag ID/qty mutated: before=%v after=%v", label, before, after)
		}
	}
}

func TestFIX86R1_CounterAndCreateErrorKeepAllItems(t *testing.T) {
	now := time.Date(2027, 2, 4, 10, 0, 0, 0, gametime.ICT)

	t.Run("candy_100_preserved", func(t *testing.T) {
		svc, _, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		seedQuestItem(t, itemRepo, 1, TetItemCandy, 100, 0)
		before := snapshotQuestBagItems(itemRepo, 1)
		limiter.failErr = errors.New("db down")
		itemRepo.failCreateAll = true

		if _, err := svc.SubmitCandy(context.Background(), 1, TetEnvoyMapID); err == nil {
			t.Fatal("expected error when counter DB fails")
		}
		assertQuestBagUnchanged(t, "candy", before, snapshotQuestBagItems(itemRepo, 1))
		if limiter.refunds != 0 {
			t.Fatalf("expected 0 refunds on counter DB error, got %d", limiter.refunds)
		}
	})

	t.Run("letters_preserved", func(t *testing.T) {
		svc, _, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
		seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
		before := snapshotQuestBagItems(itemRepo, 1)
		limiter.failErr = errors.New("db down")
		itemRepo.failCreateAll = true

		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("expected error when counter DB fails")
		}
		assertQuestBagUnchanged(t, "letters", before, snapshotQuestBagItems(itemRepo, 1))
		if limiter.refunds != 0 {
			t.Fatalf("expected 0 refunds on counter DB error, got %d", limiter.refunds)
		}
	})
}

func TestFIX86R1_LimitBagFullCounterErrPreserveIDsAndCounts(t *testing.T) {
	now := time.Date(2027, 2, 4, 10, 0, 0, 0, gametime.ICT)

	t.Run("limit_reached_6th_exchange", func(t *testing.T) {
		svc, _, itemRepo, _, _ := newTetServiceEnv(t, 40, now)
		seedQuestItem(t, itemRepo, 1, TetItemMoi, 6, 0)
		seedQuestItem(t, itemRepo, 1, TetItemNam, 6, 1)
		for i := 0; i < 5; i++ {
			if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err != nil {
				t.Fatalf("exchange %d failed: %v", i+1, err)
			}
		}
		before := snapshotQuestBagItems(itemRepo, 1)
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("6th exchange must be rejected")
		}
		assertQuestBagUnchanged(t, "limit_reached", before, snapshotQuestBagItems(itemRepo, 1))
	})

	t.Run("bag_full", func(t *testing.T) {
		svc, charRepo, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		for slot := 0; slot < charRepo.chars[1].MaxBagSlots(); slot++ {
			_ = itemRepo.Create(context.Background(), &domainitem.Item{
				CharacterID: 1, TemplateID: 9999, ItemType: domainitem.ItemTypeConsumable,
				SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1,
			})
		}
		seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
		seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
		before := snapshotQuestBagItems(itemRepo, 1)
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("expected bag full error")
		}
		assertQuestBagUnchanged(t, "bag_full", before, snapshotQuestBagItems(itemRepo, 1))
		if len(limiter.counts) != 0 {
			t.Fatal("counter must not be consumed on bag full")
		}
	})

	t.Run("counter_db_error", func(t *testing.T) {
		svc, _, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
		seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
		before := snapshotQuestBagItems(itemRepo, 1)
		limiter.failErr = errors.New("db disconnect")
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("expected counter DB error")
		}
		assertQuestBagUnchanged(t, "counter_db_error", before, snapshotQuestBagItems(itemRepo, 1))
		if limiter.refunds != 0 {
			t.Fatalf("expected 0 refunds, got %d", limiter.refunds)
		}
	})
}

func TestFIX86R1_TakeErrorRollsBackGivenBagAndRefundsCounter(t *testing.T) {
	now := time.Date(2027, 2, 4, 10, 0, 0, 0, gametime.ICT)
	svc, _, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
	seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
	seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
	before := snapshotQuestBagItems(itemRepo, 1)
	itemRepo.failDelete = true

	_, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2)
	if err == nil {
		t.Fatal("expected error when Take fails")
	}
	assertQuestBagUnchanged(t, "take_error", before, snapshotQuestBagItems(itemRepo, 1))
	for _, it := range itemRepo.items {
		if it.SlotType == domainitem.SlotTypeBag && it.TemplateID == TetBag2Words {
			t.Fatalf("expected given bag 1158 rolled back on Take error, found %+v", it)
		}
	}
	if limiter.refunds != 1 {
		t.Fatalf("expected 1 refund on Take error, got %d", limiter.refunds)
	}
	if ExtractRollbackLedger(err) == nil {
		t.Fatal("expected rollback ledger attached to Step 4 error")
	}
}

func TestFIX86R1_UndoErrorLogsCompensationDetails(t *testing.T) {
	now := time.Date(2027, 2, 4, 10, 0, 0, 0, gametime.ICT)
	svc, charRepo, itemRepo, _, _ := newTetServiceEnv(t, 40, now)
	core, logs := observer.New(zap.ErrorLevel)
	svc.logger = zap.New(core)
	seedQuestItem(t, itemRepo, 1, TetItemCandy, 100, 0)
	charRepo.failUpd = true
	charRepo.onUpdate = func() {
		itemRepo.mu.Lock()
		itemRepo.failCreateAll = true
		itemRepo.mu.Unlock()
	}

	if _, err := svc.SubmitCandy(context.Background(), 1, TetEnvoyMapID); err == nil {
		t.Fatal("expected error when char update fails")
	}
	found := false
	for _, entry := range logs.All() {
		ctx := entry.ContextMap()
		if ctx["character_id"] == int64(1) && ctx["action"] == "submit_candy" && ctx["consumed_items"] != nil && ctx["granted_items"] != nil {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected Error log with character_id, action, consumed_items, granted_items; got %+v", logs.All())
	}
}
