// FIX_83 against the compose database: floors only grow, a week starts over, one reset a week, and the shortcut to floor 252.
package postgres

import (
	"context"
	"testing"

	apptower "mcgame-server/internal/application/tower"
)

func TestFix83_RealDBTower(t *testing.T) {
	pool := openFix80ATestPool(t)
	repo := NewTowerRepository(&Database{pool: pool})
	ctx := context.Background()
	const id = int64(-83)
	clean := func() {
		if _, err := pool.Exec(ctx, "delete from player.tower_records where character_id = $1", id); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	defer clean()
	is := func(want apptower.Record) {
		t.Helper()
		got, err := repo.Get(ctx, id)
		if err != nil || got != want {
			t.Fatalf("got %+v %v, want %+v", got, err, want)
		}
	}
	win := func(floor int, week string) {
		t.Helper()
		if err := repo.Win(ctx, id, floor, week); err != nil {
			t.Fatal(err)
		}
	}
	reset := func(week string, want bool) {
		t.Helper()
		if ok, err := repo.Reset(ctx, id, week); err != nil || ok != want {
			t.Fatalf("reset in %s: %v %v", week, ok, err)
		}
	}
	is(apptower.Record{})
	reset("w1", false)
	win(260, "w1")
	win(259, "w1")
	is(apptower.Record{Cleared: 260, Best: 260, WeekKey: "w1", WeekBest: 260})
	old, _ := repo.Get(ctx, id)
	reset("w1", true)
	if err := repo.UndoReset(ctx, id, "w1", old); err != nil {
		t.Fatal(err)
	}
	is(old)
	reset("w1", true)
	win(1, "w1")
	reset("w1", false)
	is(apptower.Record{Cleared: 1, Best: 260, WeekKey: "w1", WeekBest: 260, ResetWeek: "w1"})
	win(2, "w2")
	is(apptower.Record{Cleared: 2, Best: 260, WeekKey: "w2", WeekBest: 2, ResetWeek: "w1"})
	for _, step := range []struct {
		floor int
		want  bool
	}{{261, false}, {252, true}, {252, false}} {
		if ok, err := repo.Jump(ctx, id, step.floor); err != nil || ok != step.want {
			t.Fatalf("jump %d: %v %v", step.floor, ok, err)
		}
	}
	reset("w2", true)
	if _, err := repo.WeekRanks(ctx, "w2", 10); err != nil {
		t.Fatal(err)
	}
}
