// FIX_113 real-DB test: a currency spent to exactly nothing stays spent after saving, and a wallet that was never read is left alone.
package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
)

func TestFix113_RealDB_SpentCurrencyIsSaved(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()
	uid, name := uuid.New(), fmt.Sprintf("fix113_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		for _, sql := range []string{
			`delete from player.character_currencies where character_id in (select id from player.characters where account_id = $1)`,
			`delete from player.characters where account_id = $1`,
			`delete from public.accounts where id = $1`,
		} {
			if _, err := pool.Exec(context.Background(), sql, uid); err != nil {
				t.Errorf("cleanup: %v", err)
			}
		}
	})
	if _, err := pool.Exec(ctx, `insert into public.accounts (id, username, password_hash) values ($1, $2, 'test_hash')`, uid, name); err != nil {
		t.Fatal(err)
	}
	repo := NewCharacterRepository(&Database{pool: pool})
	ch := domainchar.NewCharacter(uid, name, 1, 1)
	if err := repo.Create(ctx, ch); err != nil {
		t.Fatal(err)
	}
	ch.CouragePoint, ch.WisdomCrystal, ch.MCBeans = 30, 20, 10
	reload := func() *domainchar.Character {
		t.Helper()
		if err := repo.Update(ctx, ch); err != nil {
			t.Fatal(err)
		}
		got, err := repo.FindByID(ctx, ch.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	ch = reload()
	if ch.CouragePoint != 30 || ch.WisdomCrystal != 20 || ch.MCBeans != 10 || !ch.CurrenciesLoaded {
		t.Fatalf("saved %d %d %d, loaded %v", ch.CouragePoint, ch.WisdomCrystal, ch.MCBeans, ch.CurrenciesLoaded)
	}
	ch.CouragePoint, ch.WisdomCrystal = 0, 0
	ch = reload()
	if ch.CouragePoint != 0 || ch.WisdomCrystal != 0 || ch.MCBeans != 10 {
		t.Fatalf("after spending: %d %d %d", ch.CouragePoint, ch.WisdomCrystal, ch.MCBeans)
	}
	ch.MCBeans, ch.CurrenciesLoaded = 0, false
	if ch = reload(); ch.MCBeans != 10 {
		t.Fatal("a wallet that could not be read must not be wiped")
	}
}
