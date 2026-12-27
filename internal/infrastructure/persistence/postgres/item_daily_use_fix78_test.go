// FIX_78 Test #9: verifies atomic concurrency of player.consume_item_daily_use on live Postgres
// (20 concurrent calls with limit 3 allow exactly 3 successes) and cleans up the test row afterward.
package postgres

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFIX78B_ItemDailyUseConcurrentLimit(t *testing.T) {
	dbURL := os.Getenv("MCGAME_TEST_DB_URL")
	if dbURL == "" {
		t.Skip("MCGAME_TEST_DB_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	defer pool.Close()

	const testCharID int64 = -780009
	const testItemID = 2795
	day := time.Date(2099, 12, 31, 0, 0, 0, 0, time.UTC)
	cleanup := func() {
		_, _ = pool.Exec(ctx, "DELETE FROM player.character_item_daily_use WHERE character_id = $1", testCharID)
	}
	cleanup()
	defer cleanup()

	repo := NewItemDailyUseRepository(&Database{pool: pool})
	var okCount int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, cErr := repo.ConsumeDailyUse(ctx, testCharID, testItemID, day, 3)
			if cErr != nil {
				t.Errorf("ConsumeDailyUse error: %v", cErr)
				return
			}
			if ok {
				atomic.AddInt32(&okCount, 1)
			}
		}()
	}
	wg.Wait()

	if okCount != 3 {
		t.Fatalf("expected exactly 3 concurrent successes for limit 3, got %d", okCount)
	}
	if err := repo.RefundDailyUse(ctx, testCharID, testItemID, day, 1); err != nil {
		t.Fatalf("RefundDailyUse failed: %v", err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, testCharID, testItemID, day, 3); err != nil || !ok {
		t.Fatalf("after refund 1 slot should be available: ok=%v err=%v", ok, err)
	}
}
