// FIX_89 Part A real-DB test: verifies negative counter key -140106 in player.character_item_daily_use.
package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
)

func TestFix89A_RealDB_MatDaoDailyKeyNegativeCounter(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()
	uid := uuid.New()
	name := fmt.Sprintf("fix89_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		cleanCtx := context.Background()
		if _, err := pool.Exec(cleanCtx, `delete from player.character_item_daily_use where character_id in (select id from player.characters where account_id = $1)`, uid); err != nil {
			t.Errorf("cleanup daily_use: %v", err)
		}
		if _, err := pool.Exec(cleanCtx, `delete from player.characters where account_id = $1`, uid); err != nil {
			t.Errorf("cleanup characters: %v", err)
		}
		if _, err := pool.Exec(cleanCtx, `delete from public.accounts where id = $1`, uid); err != nil {
			t.Errorf("cleanup accounts: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, `insert into public.accounts (id, username, password_hash) values ($1, $2, 'test_hash')`, uid, name); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	charRepo := NewCharacterRepository(&Database{pool: pool})
	ch := domainchar.NewCharacter(uid, name, 1, 1)
	ch.Level = 50
	if err := charRepo.Create(ctx, ch); err != nil {
		t.Fatalf("create char: %v", err)
	}

	repo := NewItemDailyUseRepository(&Database{pool: pool})
	day := gametime.StartOfDay(time.Date(2026, 12, 29, 21, 0, 0, 0, gametime.ICT))
	nextDay := day.AddDate(0, 0, 1)

	if ok, err := repo.ConsumeDailyUse(ctx, ch.ID, dungeonrun.MatDaoDailyKey, day, 1); err != nil || !ok {
		t.Fatalf("1st consume failed: ok=%v err=%v", ok, err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, ch.ID, dungeonrun.MatDaoDailyKey, day, 1); err != nil || ok {
		t.Fatalf("2nd consume same day must be rejected: ok=%v err=%v", ok, err)
	}
	if err := repo.RefundDailyUse(ctx, ch.ID, dungeonrun.MatDaoDailyKey, day, 1); err != nil {
		t.Fatalf("refund failed: %v", err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, ch.ID, dungeonrun.MatDaoDailyKey, day, 1); err != nil || !ok {
		t.Fatalf("consume after refund failed: ok=%v err=%v", ok, err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, ch.ID, dungeonrun.MatDaoDailyKey, nextDay, 1); err != nil || !ok {
		t.Fatalf("consume next day failed: ok=%v err=%v", ok, err)
	}
}
