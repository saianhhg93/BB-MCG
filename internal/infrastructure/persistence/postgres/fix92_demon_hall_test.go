// FIX_92 against the compose database: five teams a day under a race, one entry and one chest a day, and the king falls once.
package postgres

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFix92_RealDBDemonHall(t *testing.T) {
	pool := openFix80ATestPool(t)
	repo, ctx := NewDemonHallRepository(&Database{pool: pool}), context.Background()
	const day = "1999-02-03"
	clean := func() {
		for _, table := range []string{"demon_hall_entries", "demon_hall_days"} {
			if _, err := pool.Exec(ctx, "delete from player."+table+" where day = '1999-02-03'"); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	defer clean()
	var entered, full atomic.Int32
	var wg sync.WaitGroup
	for i := int64(0); i < 8; i++ {
		wg.Add(1)
		go func(base int64) {
			defer wg.Done()
			team, err := repo.Enter(ctx, day, []int64{base, base - 1, base - 2}, 5)
			if err != nil {
				t.Error(err)
			} else if team > 0 {
				entered.Add(1)
			} else if team == 0 {
				full.Add(1)
			}
		}(-1000 - i*10)
	}
	wg.Wait()
	if entered.Load() != 5 || full.Load() != 3 {
		t.Fatalf("entered %d, full %d", entered.Load(), full.Load())
	}
	rows, err := repo.Entrants(ctx, day)
	if err != nil || len(rows) != 15 || rows[0].Team != 1 || rows[14].Team != 5 {
		t.Fatalf("entrants %v %v", rows, err)
	}
	a, b := rows[0].CharacterID, rows[1].CharacterID
	if team, err := repo.Enter(ctx, day, []int64{-5, a}, 9); err != nil || team != -1 {
		t.Fatalf("second entry: %d %v", team, err)
	}
	for i, wanted := range []bool{true, false} {
		if ok, err := repo.ClaimChest(ctx, day, a); err != nil || ok != wanted {
			t.Fatalf("chest %d: %v %v", i, ok, err)
		}
	}
	if err := repo.UnclaimChest(ctx, day, a); err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.ClaimChest(ctx, day, a); err != nil || !ok {
		t.Fatalf("chest given back: %v %v", ok, err)
	}
	if err := repo.Leave(ctx, day, b); err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.ClaimChest(ctx, day, b); err != nil || ok {
		t.Fatalf("chest after leaving: %v %v", ok, err)
	}
	if ok, err := repo.ClaimChest(ctx, day, -999999); err != nil || ok {
		t.Fatalf("stranger chest: %v %v", ok, err)
	}
	if err := repo.Cancel(ctx, day, b); err != nil {
		t.Fatal(err)
	}
	if rows, err = repo.Entrants(ctx, day); err != nil || len(rows) != 14 || !rows[0].ChestOpened {
		t.Fatalf("after cancel: %v %v", rows, err)
	}
	if at, err := repo.KingDownAt(ctx, day); err != nil || !at.IsZero() {
		t.Fatalf("king before: %v %v", at, err)
	}
	first := time.Date(1999, 2, 3, 6, 40, 0, 0, time.UTC)
	for _, at := range []time.Time{first, first.Add(time.Minute)} {
		if err := repo.SaveKingDown(ctx, day, at); err != nil {
			t.Fatal(err)
		}
	}
	if at, err := repo.KingDownAt(ctx, day); err != nil || !at.Equal(first) {
		t.Fatalf("king: %v %v", at, err)
	}
}
