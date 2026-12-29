// The boss Ma Chiến on the first channel and the free gate it leaves behind. Both follow from the stored time of its last death, so a
// restart changes neither: the gate stands for one hour at a place picked by that time, and the boss returns after the usual cooldown.
package warspace

import (
	"context"
	"errors"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domain "mcgame-server/internal/domain/scheduleboss"
)

const (
	BossNPC   = 171
	BossMap   = 23
	BossX     = 2275
	BossY     = 1222
	BossLevel = 110
)

var errNoState = errors.New("war space: boss state missing")

type Store interface {
	Get(ctx context.Context, nid, channelID int) (*domain.BossState, error)
	InsertMissing(ctx context.Context, rows []domain.BossState) error
	MarkAlive(ctx context.Context, nid, channelID int, now time.Time) (bool, error)
	MarkKilled(ctx context.Context, nid, channelID int, killerID int64, nextSpawnAt, now time.Time) (bool, error)
}

type Gate struct {
	dungeonrun.WarSpacePlace
	Until time.Time
}

type State struct {
	BossAlive bool
	Gate      *Gate
}

type Service struct {
	store   Store
	channel int
	now     func() time.Time
	mu      sync.Mutex
	alive   bool
	killed  time.Time
}

func New(store Store, channel int, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{store: store, channel: channel, now: now}
}

func (s *Service) Channel() int { return s.channel }

func (s *Service) Now() time.Time { return s.now() }

func (s *Service) Sync(ctx context.Context) error {
	now := s.now()
	row, err := s.store.Get(ctx, BossNPC, s.channel)
	if err != nil {
		return err
	}
	if row == nil {
		if err := s.store.InsertMissing(ctx, []domain.BossState{{NID: BossNPC, ChannelID: s.channel, IsAlive: true, NextSpawnAt: now}}); err != nil {
			return err
		}
		if row, err = s.store.Get(ctx, BossNPC, s.channel); err != nil || row == nil {
			return errors.Join(errNoState, err)
		}
	}
	if !row.IsAlive && !now.Before(row.NextSpawnAt) {
		if _, err := s.store.MarkAlive(ctx, BossNPC, s.channel, now); err != nil {
			return err
		}
		row.IsAlive = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alive = row.IsAlive
	if row.LastKilledAt != nil {
		s.killed = *row.LastKilledAt
	}
	return nil
}

func (s *Service) Killed(ctx context.Context, killerID int64) (bool, error) {
	now := s.now()
	changed, err := s.store.MarkKilled(ctx, BossNPC, s.channel, killerID, now.Add(domain.Cooldown(BossLevel, domain.Ground)), now)
	if err != nil || !changed {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alive, s.killed = false, now
	return true, nil
}

func (s *Service) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := State{BossAlive: s.alive}
	until := s.killed.Add(dungeonrun.WarSpaceGateOpenFor)
	if !s.killed.IsZero() && s.now().Before(until) {
		places := dungeonrun.WarSpaceGatePlaces
		out.Gate = &Gate{WarSpacePlace: places[int(s.killed.Unix()%int64(len(places)))], Until: until}
	}
	return out
}
