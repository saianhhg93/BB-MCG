// FIX_86 Part C tests for word exchanges, candy stacks, rollback matrix, and 20-goroutine concurrency.
package festival

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"
)

func TestFIX86C_WordExchangeDailyLimitAndLeftoverPreserved(t *testing.T) {
	now := time.Date(2027, 2, 2, 10, 0, 0, 0, gametime.ICT)
	svc, _, itemRepo, _, _ := newTetServiceEnv(t, 40, now)
	seedQuestItem(t, itemRepo, 1, TetItemMoi, 10, 0)
	seedQuestItem(t, itemRepo, 1, TetItemNam, 10, 1)
	seedQuestItem(t, itemRepo, 1, TetItemVui, 10, 2)
	seedQuestItem(t, itemRepo, 1, TetItemVe, 10, 3)

	order := []int{2, 3, 4, 2, 3}
	for i, w := range order {
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, w); err != nil {
			t.Fatalf("exchange %d (%d words) failed: %v", i+1, w, err)
		}
	}
	if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 4); err == nil {
		t.Fatal("6th exchange on same day must be rejected")
	}
	if countQuestItem(itemRepo, 1, TetItemVe) != 9 {
		t.Fatalf("expected leftover Ve=9, got %d", countQuestItem(itemRepo, 1, TetItemVe))
	}
	svc.SetNowFunc(func() time.Time { return now.Add(24 * time.Hour) })
	if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 4); err != nil {
		t.Fatalf("next day exchange failed: %v", err)
	}
}

func TestFIX86C_CandyTwoStacksAndInsufficient(t *testing.T) {
	now := time.Date(2027, 2, 3, 10, 0, 0, 0, gametime.ICT)
	svc, _, itemRepo, _, _ := newTetServiceEnv(t, 50, now)
	seedQuestItem(t, itemRepo, 1, TetItemCandy, 99, 0)
	if _, err := svc.SubmitCandy(context.Background(), 1, TetEnvoyMapID); err == nil {
		t.Fatal("99 candy must be rejected")
	}
	seedQuestItem(t, itemRepo, 1, TetItemCandy, 51, 1)
	if _, err := svc.SubmitCandy(context.Background(), 1, TetEnvoyMapID); err != nil {
		t.Fatalf("150 candy across two stacks failed: %v", err)
	}
	if got := countQuestItem(itemRepo, 1, TetItemCandy); got != 50 {
		t.Fatalf("expected 50 candy left, got %d", got)
	}
}

func TestFIX86C_RollbackAndSavePlayerSemantics(t *testing.T) {
	now := time.Date(2027, 2, 4, 10, 0, 0, 0, gametime.ICT)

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
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("expected bag full error")
		}
		if countQuestItem(itemRepo, 1, TetItemMoi) != 1 || countQuestItem(itemRepo, 1, TetItemNam) != 1 {
			t.Fatal("expected consumed letters restored on bag full")
		}
		if len(limiter.counts) != 0 {
			t.Fatal("counter must not be consumed on bag full")
		}
	})

	t.Run("counter_db_error_no_refund", func(t *testing.T) {
		svc, _, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		limiter.failErr = errors.New("db disconnect")
		seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
		seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("expected limiter error")
		}
		if countQuestItem(itemRepo, 1, TetItemMoi) != 1 || limiter.refunds != 0 {
			t.Fatalf("expected items restored and zero refunds, got refunds=%d", limiter.refunds)
		}
	})

	t.Run("give_error_refunds_and_restores", func(t *testing.T) {
		svc, _, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		itemRepo.failAdd = true
		seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
		seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
		if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
			t.Fatal("expected give error")
		}
		if countQuestItem(itemRepo, 1, TetItemMoi) != 1 || limiter.refunds != 1 {
			t.Fatalf("expected restore + 1 refund, got refunds=%d", limiter.refunds)
		}
	})

	t.Run("char_update_error_refunds_and_restores", func(t *testing.T) {
		svc, charRepo, itemRepo, limiter, _ := newTetServiceEnv(t, 40, now)
		charRepo.failUpd = true
		seedQuestItem(t, itemRepo, 1, TetItemCandy, 100, 0)
		if _, err := svc.SubmitCandy(context.Background(), 1, TetEnvoyMapID); err == nil {
			t.Fatal("expected char update error")
		}
		if countQuestItem(itemRepo, 1, TetItemCandy) != 100 || limiter.refunds != 1 {
			t.Fatalf("expected candy restored + 1 refund, got candy=%d refunds=%d", countQuestItem(itemRepo, 1, TetItemCandy), limiter.refunds)
		}
		for _, it := range itemRepo.items {
			if it.SlotType == domainitem.SlotTypeBag && it.TemplateID == TetItemBanner {
				t.Fatal("banner must be rolled back on char update error")
			}
		}
	})

	t.Run("save_player_error_keeps_reward", func(t *testing.T) {
		svc, charRepo, _, limiter, saver := newTetServiceEnv(t, 40, now)
		saver.failErr = errors.New("flush failed")
		if _, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID); err != nil {
			t.Fatalf("SavePlayer error must keep reward and return nil, got %v", err)
		}
		if charRepo.chars[1].GoldBind != 700 || limiter.refunds != 0 {
			t.Fatalf("expected goldBind=700 and 0 refunds, got goldBind=%d refunds=%d", charRepo.chars[1].GoldBind, limiter.refunds)
		}
	})

	t.Run("nil_limiter_refused", func(t *testing.T) {
		svc, _, _, _, _ := newTetServiceEnv(t, 40, now)
		svc.dailyLimiter = nil
		if _, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID); err == nil {
			t.Fatal("nil limiter must refuse")
		}
	})
}

func TestFIX86C_Concurrent20Goroutines(t *testing.T) {
	now := time.Date(2027, 2, 5, 10, 0, 0, 0, gametime.ICT)
	svc, _, itemRepo, _, _ := newTetServiceEnv(t, 40, now)
	seedQuestItem(t, itemRepo, 1, TetItemMoi, 20, 0)
	seedQuestItem(t, itemRepo, 1, TetItemNam, 20, 1)

	var luckyOK, wordOK atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID); err == nil {
				luckyOK.Add(1)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2); err == nil {
				wordOK.Add(1)
			}
		}()
	}
	wg.Wait()
	if luckyOK.Load() != 1 {
		t.Fatalf("expected luckyOK=1, got %d", luckyOK.Load())
	}
	if wordOK.Load() != 5 {
		t.Fatalf("expected wordOK=5, got %d", wordOK.Load())
	}
}
