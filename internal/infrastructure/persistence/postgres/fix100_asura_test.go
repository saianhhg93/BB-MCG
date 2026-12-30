// FIX_100 against the compose database: a match is opened and settled once, points add up under a race and stop after the end, places are
// shared, a pack is claimed once, and the saved field comes back unchanged.
package postgres

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
)

func TestFix100_RealDBAsura(t *testing.T) {
	pool, ctx := openFix80ATestPool(t), context.Background()
	repo := NewAsuraRepository(&Database{pool: pool})
	const contest, base = "1999-02-06", int64(9_900_000_000)
	clean := func() {
		for _, table := range []string{"asura_matches", "asura_fighters"} {
			if _, err := pool.Exec(ctx, "delete from player."+table+" where contest < '2000-01-01'"); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	t.Cleanup(clean)
	race := func(n int, do func() (bool, error)) int {
		t.Helper()
		var wg sync.WaitGroup
		var yes atomic.Int32
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ok, err := do()
				if err != nil {
					t.Error(err)
				}
				if ok {
					yes.Add(1)
				}
			}()
		}
		wg.Wait()
		return int(yes.Load())
	}
	sides := map[int64]int{base + 1: 1, base + 2: 2, base + 3: 1}
	expect(t, "opened once", race(8, func() (bool, error) { return repo.Open(ctx, contest, 0, sides) }), 1)
	expect(t, "other arena", must[bool](t)(repo.Open(ctx, contest, 1, map[int64]int{base + 4: 2})), true)
	expect(t, "points", race(30, func() (bool, error) { return repo.Score(ctx, contest, base+1, 1, 0) }), 30)
	expect(t, "tower", must[bool](t)(repo.Score(ctx, contest, base+2, 30, 2)), true)
	expect(t, "stranger", must[bool](t)(repo.Score(ctx, contest, base+9, 1, 0)), false)
	expect(t, "other week", must[bool](t)(repo.Score(ctx, "1999-01-30", base+1, 1, 0)), false)

	now := time.Now()
	match := domain.NewMatch(now)
	match.Hurt(match.Unit(7), 15_000)
	match.Hurt(match.Unit(24), 1_234)
	match.Kills[2] = 3
	state := match.Save()
	if err := repo.Save(ctx, contest, 0, state); err != nil {
		t.Fatal(err)
	}
	records := must[[]appasura.Record](t)(repo.Matches(ctx, contest))
	expect(t, "matches", len(records), 2)
	expect(t, "nothing saved yet", records[1].State == nil, true)
	expect(t, "saved field", fmt.Sprint(*records[0].State), fmt.Sprint(state))
	expect(t, "settled", must[int](t)(repo.Finish(ctx, contest, 0, 1, state)), 1)
	match.Hurt(match.Unit(24), 1)
	expect(t, "settled once", must[int](t)(repo.Finish(ctx, contest, 0, 2, match.Save())), 1)
	if err := repo.Save(ctx, contest, 0, match.Save()); err != nil {
		t.Fatal(err)
	}
	records = must[[]appasura.Record](t)(repo.Matches(ctx, contest))
	expect(t, "the end stays", fmt.Sprint(*records[0].State, records[0].Winner), fmt.Sprint(state, 1))
	expect(t, "no more points", must[bool](t)(repo.Score(ctx, contest, base+1, 1, 0)), false)
	expect(t, "the other match goes on", must[bool](t)(repo.Score(ctx, contest, base+4, 5, 0)), true)

	expect(t, "one pack", race(8, func() (bool, error) { return repo.Claim(ctx, contest, base+1, true, true) }), 1)
	expect(t, "the other pack", must[bool](t)(repo.Claim(ctx, contest, base+2, false, true)), true)
	board := ""
	for _, f := range must[[]appasura.Fighter](t)(repo.Fighters(ctx, contest)) {
		board += fmt.Sprint(f.CharacterID-base, ":", f.Arena, f.Side, f.Score, f.PVP, f.Rank, f.ResultTaken, f.RankTaken, "; ")
	}
	expect(t, "board", board, "2:0 2 30 2 1 true false; 1:0 1 30 0 1 false true; 3:0 1 0 0 3 false false; 4:1 2 5 0 1 false false; ")
	expect(t, "given back", must[bool](t)(repo.Claim(ctx, contest, base+1, true, false)), true)
	expect(t, "and again", must[bool](t)(repo.Claim(ctx, contest, base+1, true, true)), true)
}
