// FIX_86 Part C real-DB tests verifying negative counter keys (-1686, -1691, -1762) survive service recreation.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	appfestival "mcgame-server/internal/application/festival"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap/zaptest"
)

func seedFIX86Char(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	ctx := context.Background()
	uid := uuid.New()
	name := fmt.Sprintf("fix86_%d", time.Now().UnixNano())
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
	ch.MapID = appfestival.TetEnvoyMapID
	if err := charRepo.Create(ctx, ch); err != nil {
		t.Fatalf("create seeded char: %v", err)
	}
	return ch.ID
}

func TestFIX86C_RealDB_NegativeDailyUseKeysAndRestart(t *testing.T) {
	pool := openFIX85TestPool(t)
	ctx := context.Background()
	charID := seedFIX86Char(t, pool)
	repo := NewItemDailyUseRepository(&Database{pool: pool})
	logger := zaptest.NewLogger(t)

	gd := gamedata.NewManager(nil, logger)
	rawQ := make([]json.RawMessage, 0, 4)
	for _, q := range []models.QuestTemplate{
		{ID: 1686, MinLevel: 25, MaxLevel: 34, MoneyNum: 500, MoneyType: 1},
		{ID: 1687, MinLevel: 35, MaxLevel: 44, MoneyNum: 700, MoneyType: 3},
		{ID: 1688, MinLevel: 45, MaxLevel: 54, MoneyNum: 1000, MoneyType: 3},
		{ID: 1689, MinLevel: 55, MaxLevel: 160, MoneyNum: 1500, MoneyType: 3},
	} {
		b, _ := json.Marshal(q)
		rawQ = append(rawQ, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQ)

	charRepo := NewCharacterRepository(&Database{pool: pool})
	itemSvc := appitem.NewService(NewItemRepository(&Database{pool: pool}), logger)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	now := time.Date(2027, 2, 1, 12, 0, 0, 0, gametime.ICT)
	svc1 := appfestival.NewService(charRepo, itemSvc, nil, gd, repo, nil, appfestival.DefaultTetConfig(), logger)
	svc1.SetNowFunc(func() time.Time { return now })
	if _, err := svc1.ClaimLuckyMoney(ctx, charID, appfestival.TetEnvoyMapID); err != nil {
		t.Fatalf("first lucky money claim failed: %v", err)
	}

	svc2 := appfestival.NewService(charRepo, itemSvc, nil, gd, repo, nil, appfestival.DefaultTetConfig(), logger)
	svc2.SetNowFunc(func() time.Time { return now.Add(24 * time.Hour) })
	if _, err := svc2.ClaimLuckyMoney(ctx, charID, appfestival.TetEnvoyMapID); err == nil {
		t.Fatal("recreated service must still reject second lucky money claim")
	}

	day := gametime.StartOfDay(now)
	for i := 0; i < 5; i++ {
		ok, err := repo.ConsumeDailyUse(ctx, charID, appfestival.TetCounterWordExchange, day, 5)
		if err != nil || !ok {
			t.Fatalf("word exchange %d failed: ok=%v err=%v", i+1, ok, err)
		}
	}
	if ok, err := repo.ConsumeDailyUse(ctx, charID, appfestival.TetCounterWordExchange, day, 5); err != nil || ok {
		t.Fatalf("6th word exchange must be rejected: ok=%v err=%v", ok, err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, charID, appfestival.TetCounterCandySubmit, day, 1); err != nil || !ok {
		t.Fatalf("candy submit failed: ok=%v err=%v", ok, err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, charID, appfestival.TetCounterCandySubmit, day, 1); err != nil || ok {
		t.Fatalf("2nd candy submit must be rejected: ok=%v err=%v", ok, err)
	}
	if err := repo.RefundDailyUse(ctx, charID, appfestival.TetCounterCandySubmit, day, 1); err != nil {
		t.Fatalf("refund candy submit failed: %v", err)
	}
	if ok, err := repo.ConsumeDailyUse(ctx, charID, appfestival.TetCounterCandySubmit, day, 1); err != nil || !ok {
		t.Fatalf("candy submit after refund failed: ok=%v err=%v", ok, err)
	}
}
