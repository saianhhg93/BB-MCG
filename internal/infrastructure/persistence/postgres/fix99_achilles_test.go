// FIX_99 against the compose database: wins add up under a race, attacks beyond the fiftieth win stop counting, and nobody is attacked a
// sixth time by the same person.
package postgres

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	appachilles "mcgame-server/internal/application/achilles"
)

func TestFix99_RealDBAchilles(t *testing.T) {
	pool, ctx := openFix80ATestPool(t), context.Background()
	repo := NewAchillesRepository(&Database{pool: pool})
	const contest, base = "1999-01-30", int64(9_900_000_000)
	clean := func() {
		for _, table := range []string{"achilles_fighters", "achilles_attacks"} {
			if _, err := pool.Exec(ctx, "delete from player."+table+" where contest < '2000-01-01'"); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	t.Cleanup(clean)
	race := func(n int, do func() error) {
		t.Helper()
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := do(); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
	}
	win := func(id int64, spike bool) func() error {
		return func() error { _, err := repo.Win(ctx, contest, base+id, spike); return err }
	}
	race(52, win(1, true))
	race(3, win(1, false))
	race(53, win(2, false))
	race(2, win(3, true))
	race(2, win(4, false))
	if _, err := repo.Win(ctx, "1999-01-23", base+5, false); err != nil {
		t.Fatal(err)
	}
	last := must[appachilles.Fighter](t)(repo.Win(ctx, contest, base+4, false))
	expect(t, "own row", fmt.Sprint(last), fmt.Sprint(appachilles.Fighter{CharacterID: base + 4, Total: 3}))
	board := ""
	for _, f := range must[[]appachilles.Fighter](t)(repo.Board(ctx, contest)) {
		board += fmt.Sprint(f.CharacterID-base, ":", f.Total, "/", f.SpikeWins, " ")
	}
	expect(t, "board", board, "1:53/52 2:53/0 4:3/0 3:2/2 ")
	var granted atomic.Int32
	attack := func() error {
		ok, err := repo.Attack(ctx, contest, base+1, base+2, 5)
		if ok {
			granted.Add(1)
		}
		return err
	}
	race(12, attack)
	expect(t, "five attacks", int(granted.Load()), 5)
	race(2, func() error { return repo.TakeBack(ctx, contest, base+1, base+2) })
	race(4, attack)
	expect(t, "two given back", int(granted.Load()), 7)
	expect(t, "someone else", must[bool](t)(repo.Attack(ctx, contest, base+1, base+3, 5)), true)
	expect(t, "the other way", must[bool](t)(repo.Attack(ctx, contest, base+2, base+1, 5)), true)
	var id int64
	var name string
	var level int
	if err := pool.QueryRow(ctx, "select id, name, level from player.characters_full where name <> '' order by id limit 1").Scan(&id, &name, &level); err != nil {
		t.Skip("no character to read: ", err)
	}
	real := must[appachilles.Fighter](t)(repo.Win(ctx, contest, id, true))
	expect(t, "name and level", fmt.Sprint(real), fmt.Sprint(appachilles.Fighter{CharacterID: id, Name: name, Level: level, SpikeWins: 1, Total: 1}))
}
