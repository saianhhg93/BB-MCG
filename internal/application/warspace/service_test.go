// The boss Ma Chiến and its gate follow the stored death time: one hour of gate, one cooldown, and nothing lost by a restart.
package warspace

import (
	"context"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domain "mcgame-server/internal/domain/scheduleboss"
)

type memStore struct{ row *domain.BossState }

func (m *memStore) Get(context.Context, int, int) (*domain.BossState, error) {
	if m.row == nil {
		return nil, nil
	}
	cp := *m.row
	return &cp, nil
}

func (m *memStore) InsertMissing(_ context.Context, rows []domain.BossState) error {
	if m.row == nil {
		m.row = &rows[0]
	}
	return nil
}

func (m *memStore) MarkAlive(context.Context, int, int, time.Time) (bool, error) {
	m.row.IsAlive = true
	return true, nil
}

func (m *memStore) MarkKilled(_ context.Context, _, _ int, _ int64, next, now time.Time) (bool, error) {
	if m.row == nil || !m.row.IsAlive {
		return false, nil
	}
	m.row.IsAlive, m.row.LastKilledAt, m.row.NextSpawnAt = false, &now, next
	return true, nil
}

func TestBossAndGateFollowTheDeathTime(t *testing.T) {
	ctx, store := context.Background(), &memStore{}
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	s := New(store, 0, clock)
	if err := s.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if st := s.State(); !st.BossAlive || st.Gate != nil {
		t.Fatalf("first start: %+v", st)
	}
	if ok, err := s.Killed(ctx, 1); !ok || err != nil {
		t.Fatalf("kill: %v %v", ok, err)
	}
	if ok, _ := s.Killed(ctx, 2); ok {
		t.Fatal("a second team killed the same boss")
	}
	gate := s.State().Gate
	if s.State().BossAlive || gate == nil {
		t.Fatalf("after the kill: %+v", s.State())
	}

	again := New(store, 0, clock)
	now = now.Add(59 * time.Minute)
	if err := again.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if g := again.State().Gate; g == nil || *g != *gate {
		t.Fatalf("restart moved the gate from %+v to %+v", gate, g)
	}
	now = now.Add(time.Minute)
	if again.State().Gate != nil {
		t.Fatal("gate still open after one hour")
	}
	now = now.Add(8*time.Hour + 29*time.Minute)
	_ = again.Sync(ctx)
	if again.State().BossAlive {
		t.Fatal("boss back before 9.5 hours")
	}
	now = now.Add(time.Minute)
	_ = again.Sync(ctx)
	if !again.State().BossAlive {
		t.Fatal("boss not back after 9.5 hours")
	}
}

func TestEveryGatePlaceIsUsed(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	seen := map[int]bool{}
	for range dungeonrun.WarSpaceGatePlaces {
		s := New(&memStore{row: &domain.BossState{IsAlive: true}}, 0, func() time.Time { return now })
		if _, err := s.Killed(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		seen[s.State().Gate.MapID] = true
		now = now.Add(time.Second)
	}
	if len(seen) != len(dungeonrun.WarSpaceGatePlaces) {
		t.Fatalf("used %d of %d places", len(seen), len(dungeonrun.WarSpaceGatePlaces))
	}
}
