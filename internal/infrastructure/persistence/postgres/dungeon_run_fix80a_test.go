// FIX_80A Part A live Postgres test: unique active membership, concurrent reward claim, restart reload.
package postgres

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openFix80ATestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("FIX80A_TEST_DB_URL")
	if dbURL == "" {
		envPath := filepath.Join("..", "..", "..", "..", "docker", ".env")
		f, err := os.Open(envPath)
		if err != nil {
			t.Skipf("docker/.env unavailable: %v", err)
		}
		defer f.Close()
		var pass, port string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(line, "POSTGRES_PASSWORD=") {
				pass = strings.TrimPrefix(line, "POSTGRES_PASSWORD=")
			}
			if strings.HasPrefix(line, "POSTGRES_DIRECT_PORT=") {
				port = strings.TrimPrefix(line, "POSTGRES_DIRECT_PORT=")
			}
		}
		if pass == "" {
			t.Skip("POSTGRES_PASSWORD missing in docker/.env")
		}
		if port == "" {
			port = "54322"
		}
		dbURL = fmt.Sprintf("postgresql://postgres:%s@127.0.0.1:%s/postgres", pass, port)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("postgres ping failed: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestDungeonRunRepository_ConcurrentClaimAndReload(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()
	repo := NewDungeonRunRepositoryFromPool(pool)

	now := time.Now().UTC().Truncate(time.Second)
	endAt := now.Add(180 * time.Minute)
	c1, c2 := int64(980000001), int64(980000002)

	runID, err := repo.CreateRun(ctx, dungeonrun.DesertTreasureKey, c1, 1, 1, now, endAt, []int64{c1, c2})
	if err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "delete from player.instance_runs where id = $1", runID)
	})

	if _, err := repo.CreateRun(ctx, dungeonrun.DesertTreasureKey, c1, 1, 1, now, endAt, []int64{c1}); err == nil {
		t.Fatalf("expected unique active membership constraint error for char %d", c1)
	}

	prog := dungeonrun.Progress{
		KilledBosses: map[int]bool{684: true},
		OpenedGates:  map[int]bool{1418: true},
	}
	if ok, err := repo.UpdateProgress(ctx, runID, prog); err != nil || !ok {
		t.Fatalf("UpdateProgress failed: ok=%v err=%v", ok, err)
	}

	svc := dungeonrun.NewService(repo)
	loaded, err := svc.LoadActiveRuns(ctx)
	if err != nil || loaded < 1 {
		t.Fatalf("LoadActiveRuns failed: loaded=%d err=%v", loaded, err)
	}
	got, ok := svc.GetRun(runID)
	if !ok {
		t.Fatalf("expected run %d to be reloaded", runID)
	}
	if !got.Progress.KilledBosses[684] || !got.Progress.OpenedGates[1418] || len(got.Members) != 2 {
		t.Fatalf("unexpected reloaded run: %+v", got)
	}

	reward := dungeonrun.PendingReward{Exp: 535500, MoneyBind: 77039, Items: []dungeonrun.RewardItem{{TemplateID: 4673, Qty: 1, IsBound: true}}}
	if setOK, err := repo.SetMemberPendingReward(ctx, runID, c1, reward); err != nil || !setOK {
		t.Fatalf("SetMemberPendingReward failed: ok=%v err=%v", setOK, err)
	}

	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claimed, claimErr := repo.ClaimMemberReward(ctx, runID, c1)
			if claimErr != nil {
				t.Errorf("ClaimMemberReward error: %v", claimErr)
				return
			}
			if claimed {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("expected exactly 1 concurrent claim win, got %d", wins.Load())
	}

	if marked, newLeader, ended, err := repo.MarkMemberLeft(ctx, runID, c1); err != nil || !marked || newLeader != c2 || ended {
		t.Fatalf("MarkMemberLeft leader transfer failed: marked=%v newLeader=%d ended=%v err=%v", marked, newLeader, ended, err)
	}
	if marked, _, ended, err := repo.MarkMemberLeft(ctx, runID, c2); err != nil || !marked || !ended {
		t.Fatalf("MarkMemberLeft last member should end run: marked=%v ended=%v err=%v", marked, ended, err)
	}
}
