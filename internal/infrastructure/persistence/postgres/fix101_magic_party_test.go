// FIX_101 against the compose database: a game is stored, finished once under a race and opened again, the board sums and orders, and a pack
// is claimed once.
package postgres

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	appmagicparty "mcgame-server/internal/application/magicparty"
)

func TestFix101_RealDBMagicParty(t *testing.T) {
	pool, ctx := openFix80ATestPool(t), context.Background()
	repo := NewMagicPartyRepository(&Database{pool: pool})
	const day, next, base = "1999-02-01", "1999-02-02", int64(9_900_000_000)
	clean := func() {
		for _, q := range []string{"delete from player.magic_party_games where day < '2000-01-01'", "delete from player.magic_party_claims where period < '2000-01-01'"} {
			if _, err := pool.Exec(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	t.Cleanup(clean)
	sure := func(what string, expected bool) func(bool, error) {
		return func(ok bool, err error) {
			t.Helper()
			if err != nil || ok != expected {
				t.Fatalf("%s: %v %v", what, ok, err)
			}
		}
	}
	race := func(do func() (bool, error)) int {
		var wg sync.WaitGroup
		var yes atomic.Int32
		for i := 0; i < 8; i++ {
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
	row := func(charID int64) string {
		t.Helper()
		r, err := repo.Load(ctx, day, charID, "farm")
		if err != nil {
			t.Fatal(err)
		}
		if r == nil {
			return "none"
		}
		return fmt.Sprint(string(r.State), r.Points, r.Over)
	}
	expect := func(what, got, wanted string) {
		t.Helper()
		if got != wanted {
			t.Fatalf("%s: got %s, want %s", what, got, wanted)
		}
	}
	expect("before", row(base+1), "none")
	sure("finish nothing", false)(repo.Finish(ctx, day, base+1, "farm", 5, true))
	sure("new game", true)(repo.Save(ctx, day, base+1, "farm", []byte(`{"row": 1}`)))
	sure("saved again", true)(repo.Save(ctx, day, base+1, "farm", []byte(`{"row": 2}`)))
	expect("stored", row(base+1), `{"row": 2}0 false`)
	expect("finished once", fmt.Sprint(race(func() (bool, error) { return repo.Finish(ctx, day, base+1, "farm", 30, true) })), "1")
	sure("saved after the end", false)(repo.Save(ctx, day, base+1, "farm", []byte(`{"row": 3}`)))
	expect("over", row(base+1), `{"row": 2}30 true`)
	sure("opened again", true)(repo.Finish(ctx, day, base+1, "farm", 0, false))
	expect("open", row(base+1), `{"row": 2}0 false`)
	sure("opened twice", false)(repo.Finish(ctx, day, base+1, "farm", 0, false))
	play := func(day string, charID int64, game string, points int) {
		t.Helper()
		sure("play", true)(repo.Save(ctx, day, charID, game, []byte(`{}`)))
		sure("end", true)(repo.Finish(ctx, day, charID, game, points, true))
	}
	play(day, base+2, "cube", 40)
	play(day, base+1, "farm", 30)
	play(day, base+1, "scale", 10)
	play(day, base+3, "farm", 0)
	play(next, base+3, "farm", 45)
	play(next, base+1, "farm", 1)
	board := func(from, to string, limit int) string {
		t.Helper()
		list, err := repo.Board(ctx, from, to, limit)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, e := range list {
			out += entryText(e, base)
		}
		return out
	}
	expect("day", board(day, day, 10), "2:40 1:40 ")
	expect("both days", board(day, next, 10), "3:45 1:41 2:40 ")
	expect("limit", board(day, next, 1), "3:45 ")
	sure("another game open", true)(repo.Save(ctx, day, base+4, "farm", []byte(`{}`)))
	expect("open games do not count", board(day, day, 10), "2:40 1:40 ")
	expect("claimed once", fmt.Sprint(race(func() (bool, error) { return repo.Claim(ctx, "day", day, base+1, true) })), "1")
	sure("week is another pack", true)(repo.Claim(ctx, "week", day, base+1, true))
	sure("given back", true)(repo.Claim(ctx, "day", day, base+1, false))
	sure("given back twice", false)(repo.Claim(ctx, "day", day, base+1, false))
	sure("claimed again", true)(repo.Claim(ctx, "day", day, base+1, true))
	sure("week still taken", false)(repo.Claim(ctx, "week", day, base+1, true))
}

func entryText(e appmagicparty.Entry, base int64) string {
	return fmt.Sprintf("%d:%d ", e.CharacterID-base, e.Points)
}
