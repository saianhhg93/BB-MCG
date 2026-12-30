// FIX_98 against the compose database: one entry per player, places given once and without gaps under a race, one prize each.
package postgres

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	appmirage "mcgame-server/internal/application/mirage"
)

func TestFix98_RealDBMirage(t *testing.T) {
	pool, ctx := openFix80ATestPool(t), context.Background()
	repo := NewMirageRepository(&Database{pool: pool})
	const event, base = "1999-01-31", int64(9_800_000_000)
	clean := func() {
		if _, err := pool.Exec(ctx, "delete from player.mirage_entries where event < '2000-01-01'"); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	t.Cleanup(clean)
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := int64(1); i <= 9; i++ {
		ok(repo.Enter(ctx, event, base+i))
	}
	ok(repo.Leave(ctx, event, base+1))
	ok(repo.Enter(ctx, event, base+1))
	ok(repo.Leave(ctx, event, base+9))
	ok(repo.Fall(ctx, event, []int64{base + 2, base + 3}))
	state := ""
	entries := must[[]appmirage.Entry](t)(repo.Entries(ctx, event))
	for i := int64(1); i <= 9; i++ {
		for _, e := range entries {
			if e.CharacterID == base+i {
				state += fmt.Sprint(i, e.In, e.Fell, " ")
			}
		}
	}
	expect(t, "entries", state, "1 true false 2 true true 3 true true 4 true false 5 true false 6 true false 7 true false 8 true false 9 false false ")
	at := time.Date(1999, 1, 31, 16, 0, 0, 0, time.UTC)
	expect(t, "group order", fmt.Sprint(len(must[[]int64](t)(repo.Finish(ctx, event, []int64{base + 5, base + 2}, at)))), "2")
	expect(t, "once", len(must[[]int64](t)(repo.Finish(ctx, event, []int64{base + 2}, at.Add(time.Hour)))), 0)
	expect(t, "not after leaving", len(must[[]int64](t)(repo.Finish(ctx, event, []int64{base + 9, base + 77}, at))), 0)
	var wg sync.WaitGroup
	for _, id := range []int64{1, 3, 4, 6, 7, 8} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := repo.Finish(ctx, event, []int64{base + id}, at.Add(time.Minute)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	ranking := must[[]appmirage.Finisher](t)(repo.Ranking(ctx, event))
	places := ""
	for _, f := range ranking {
		places += fmt.Sprint(f.Rank)
	}
	expect(t, "no gaps", places, "12345678")
	expect(t, "first two", fmt.Sprint(ranking[0].CharacterID-base, ranking[1].CharacterID-base, ranking[0].At.Equal(at)), "5 2 true")
	claim := func(id int64) bool { return must[bool](t)(repo.Claim(ctx, event, base+id)) }
	expect(t, "claims", fmt.Sprint(claim(5), claim(5), claim(9), claim(77)), "true false false false")
	expect(t, "marked", must[[]appmirage.Finisher](t)(repo.Ranking(ctx, event))[0].Claimed, true)
	ok(repo.Unclaim(ctx, event, base+5))
	expect(t, "given back", claim(5), true)
}
