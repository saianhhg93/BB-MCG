// Tests that loot edited while the server runs is used from the next load on.
package bossloot

import (
	"context"
	"testing"

	domain "mcgame-server/internal/domain/bossloot"
)

type editedLoot struct{ rows []domain.LootEntry }

func (r *editedLoot) List(context.Context) ([]domain.LootEntry, error) { return r.rows, nil }

func TestLoadReplacesTheLoot(t *testing.T) {
	repo := &editedLoot{rows: []domain.LootEntry{{BossNID: 1}}}
	s := NewService(repo, nil, nil)
	for want, rows := range [][]domain.LootEntry{{}, {{BossNID: 7}}, {{BossNID: 7}, {BossNID: 7}}} {
		repo.rows = rows
		if err := s.Load(context.Background()); err != nil {
			t.Fatal(err)
		}
		if got := len((*s.byBoss.Load())[7]); got != want {
			t.Fatalf("rows for boss 7 = %d, want %d", got, want)
		}
	}
}
