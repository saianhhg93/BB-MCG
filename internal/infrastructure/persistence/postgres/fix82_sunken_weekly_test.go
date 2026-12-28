// FIX_82 against the compose database: a week is claimed for the whole team or for nobody, gifts are taken once.
package postgres

import (
	"context"
	"testing"
)

func TestFix82_RealDBWeek(t *testing.T) {
	pool := openFix80ATestPool(t)
	repo := NewSunkenWeeklyRepository(&Database{pool: pool})
	ctx := context.Background()
	const week = "test-fix82"
	clean := func() {
		if _, err := pool.Exec(ctx, "delete from player.sunken_weekly where week_key = $1 and character_id < 0", week); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	defer clean()
	claim := func(week string, ids ...int64) bool {
		ok, err := repo.ClaimWeek(ctx, week, 7, ids)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !claim(week, -1, -2, -3) || claim(week, -3, -4) || !claim(week, -4) {
		t.Fatal("a refused claim must not spend anybody's week")
	}
	if err := repo.MarkStage(ctx, week, []int64{-1, -2}, 5, true); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkStage(ctx, week, []int64{-1}, 2, false); err != nil {
		t.Fatal(err)
	}
	for i, want := range []bool{true, false} {
		if ok, err := repo.SetGift(ctx, week, -1, true); err != nil || ok != want {
			t.Fatalf("gift attempt %d: %v %v", i, ok, err)
		}
	}
	got, err := repo.WeekStatus(ctx, week, []int64{-1, -2, -3, -9})
	if err != nil || len(got) != 3 {
		t.Fatalf("%v %v", got, err)
	}
	if one := got[-1]; one.Stages != 5 || !one.Cleared || !one.GiftTaken || one.RunID != 7 || got[-3].Cleared || got[-2].GiftTaken {
		t.Fatalf("%+v", got)
	}
}
