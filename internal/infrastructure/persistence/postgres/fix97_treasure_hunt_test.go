// FIX_97 against the compose database: one entry per player and even sides under a race, a score that closes with the bracket, one verdict,
// refunds only for a cancelled bracket and once, and digs only for the winners up to the limit.
package postgres

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	apphunt "mcgame-server/internal/application/treasurehunt"
)

func TestFix97_RealDBTreasureHunt(t *testing.T) {
	pool, ctx := openFix80ATestPool(t), context.Background()
	repo := NewTreasureHuntRepository(&Database{pool: pool})
	const hunt, base = "1999-01-30", int64(9_700_000_000)
	clean := func() {
		if _, err := pool.Exec(ctx, "delete from player.treasure_hunt_entries where hunt < '2000-01-01'; delete from player.treasure_hunt_brackets where hunt < '2000-01-01'"); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	t.Cleanup(clean)
	race := func(n int, try func(i int) (bool, error)) int32 {
		var ok atomic.Int32
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if done, err := try(i); err != nil {
					t.Error(err)
				} else if done {
					ok.Add(1)
				}
			}()
		}
		wg.Wait()
		return ok.Load()
	}
	enter := func(id int64, bracket, tie int) apphunt.Place {
		return must[apphunt.Place](t)(repo.Enter(ctx, hunt, base+id, bracket, 100_000, tie))
	}
	expect(t, "one entry", race(6, func(int) (bool, error) {
		p, err := repo.Enter(ctx, hunt, base+1, 0, 100_000, 1)
		return p.Created, err
	}), 1)
	expect(t, "tie picks the side", enter(1, 0, 0), apphunt.Place{Side: 1})
	expect(t, "new players", race(7, func(i int) (bool, error) {
		p, err := repo.Enter(ctx, hunt, base+2+int64(i), 0, 100_000, 0)
		return p.Created, err
	}), 7)
	sides := func() (heads [2]int) {
		for _, e := range must[[]apphunt.Entry](t)(repo.Entries(ctx, hunt)) {
			if e.Bracket == 0 && e.In {
				heads[e.Side]++
			}
		}
		return heads
	}
	expect(t, "even", sides(), [2]int{4, 4})
	expect(t, "bracket kept", enter(1, 3, 0), apphunt.Place{Side: 1})
	if err := repo.Leave(ctx, hunt, base+1); err != nil {
		t.Fatal(err)
	}
	expect(t, "left", sides(), [2]int{4, 3})
	expect(t, "fills the gap", enter(20, 0, 0), apphunt.Place{Side: 1, Created: true})
	expect(t, "comes back", enter(1, 0, 0), apphunt.Place{Side: 1})
	if err := repo.Drop(ctx, hunt, base+20); err != nil {
		t.Fatal(err)
	}
	expect(t, "dropped", sides(), [2]int{4, 4})
	expect(t, "other bracket", enter(30, 2, 0), apphunt.Place{Bracket: 2, Created: true})

	score := func(bracket, side, points int) string {
		s, ok, err := repo.Score(ctx, hunt, bracket, side, points)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(s, ok)
	}
	expect(t, "red", score(0, 0, 3), "{0 [3 0] open -1} true")
	expect(t, "blue", score(0, 1, 6), "{0 [3 6] open -1} true")
	dig := func(id int64) bool { return must[bool](t)(repo.Dig(ctx, hunt, base+id, 10)) }
	refund := func(id int64, taken bool) bool {
		return must[bool](t)(repo.TakeRefund(ctx, hunt, base+id, taken))
	}
	expect(t, "no dig yet", dig(1), false)
	expect(t, "no refund yet", refund(30, true), false)
	expect(t, "one verdict", race(4, func(i int) (bool, error) { return repo.Settle(ctx, hunt, 0, 1) }), 1)
	expect(t, "stays won", must[bool](t)(repo.Cancel(ctx, hunt, 0)), false)
	expect(t, "closed", score(0, 0, 3), "{0 [0 0]  0} false")
	expect(t, "cancelled", must[bool](t)(repo.Cancel(ctx, hunt, 2)), true)
	expect(t, "cancelled for good", must[bool](t)(repo.Settle(ctx, hunt, 2, 0)), false)
	expect(t, "standings", fmt.Sprint(must[[]apphunt.Standing](t)(repo.Standings(ctx, hunt))), "[{0 [3 6] won 1} {2 [0 0] cancelled -1}]")

	expect(t, "ten digs", race(14, func(int) (bool, error) { return repo.Dig(ctx, hunt, base+1, 10) }), 10)
	if err := repo.Undig(ctx, hunt, base+1); err != nil {
		t.Fatal(err)
	}
	expect(t, "given back", fmt.Sprint(dig(1), dig(1)), "true false")
	for _, e := range must[[]apphunt.Entry](t)(repo.Entries(ctx, hunt)) {
		if e.Side == 0 {
			expect(t, "loser or cancelled", dig(e.CharacterID-base), false)
		}
		if e.Side == 1 && e.CharacterID != base+1 {
			if err := repo.Leave(ctx, hunt, e.CharacterID); err != nil {
				t.Fatal(err)
			}
			expect(t, "gone home", dig(e.CharacterID-base), false)
		}
	}
	expect(t, "refund once", race(5, func(int) (bool, error) { return repo.TakeRefund(ctx, hunt, base+30, true) }), 1)
	expect(t, "refund undone", fmt.Sprint(refund(30, false), refund(30, true)), "true true")
	expect(t, "winner's bracket pays", refund(1, true), false)
	rows := must[[]apphunt.Entry](t)(repo.Entries(ctx, hunt))
	expect(t, "row", rows[0], apphunt.Entry{CharacterID: base + 1, Side: 1, Fee: 100_000, In: true, Digs: 10})
	expect(t, "refunded row", rows[len(rows)-1], apphunt.Entry{CharacterID: base + 30, Bracket: 2, Fee: 100_000, In: true, Refunded: true})
	expect(t, "other Saturday", len(must[[]apphunt.Entry](t)(repo.Entries(ctx, "1999-02-06"))), 0)
}
