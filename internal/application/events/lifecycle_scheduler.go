// Unified 30s event lifecycle scheduler driving WorldBoss, BloodyBattle, MagicKing, and dungeon timeouts.
package events

import (
	"context"
	"sync"
	"time"

	"mcgame-server/pkg/gametime"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

type LifecycleTicker interface {
	Tick(ctx context.Context, now time.Time)
}

type TrialsTimeoutTracker interface {
	ExpireTimedOutRuns(ctx context.Context, now time.Time) []int64
}

type LifecycleScheduler struct {
	worldBoss    LifecycleTicker
	bloodyBattle LifecycleTicker
	magicKing    LifecycleTicker
	dxd          LifecycleTicker
	dungeonRuns  LifecycleTicker
	fishing      LifecycleTicker
	trials       TrialsTimeoutTracker
	onTrialsExit func(ctx context.Context, charID int64)
	logger       *zap.Logger
	interval     time.Duration
	clock        func() time.Time

	startOnce sync.Once
	stopOnce  sync.Once
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

func NewLifecycleScheduler(
	worldBoss LifecycleTicker,
	bloodyBattle LifecycleTicker,
	magicKing LifecycleTicker,
	logger *zap.Logger,
) *LifecycleScheduler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &LifecycleScheduler{
		worldBoss:    worldBoss,
		bloodyBattle: bloodyBattle,
		magicKing:    magicKing,
		logger:       logger,
		interval:     30 * time.Second,
		clock:        gametime.Now,
		stopCh:       make(chan struct{}),
	}
}

func (s *LifecycleScheduler) SetDXDLifecycle(d LifecycleTicker) {
	s.dxd = d
}

func (s *LifecycleScheduler) SetDungeonRunLifecycle(d LifecycleTicker) {
	s.dungeonRuns = d
}

func (s *LifecycleScheduler) SetFishingLifecycle(d LifecycleTicker) {
	s.fishing = d
}

func (s *LifecycleScheduler) SetTrialsLifecycle(tracker TrialsTimeoutTracker, onExit func(ctx context.Context, charID int64)) {
	s.trials = tracker
	s.onTrialsExit = onExit
}

func (s *LifecycleScheduler) WithInterval(d time.Duration) *LifecycleScheduler {
	if d > 0 {
		s.interval = d
	}
	return s
}

func (s *LifecycleScheduler) Start(ctx context.Context) {
	s.startOnce.Do(func() {
		s.wg.Add(1)
		go s.run(ctx)
	})
}

func (s *LifecycleScheduler) Stop() {
	s.stopOnce.Do(func() { close(s.stopCh) })
	s.wg.Wait()
}

func (s *LifecycleScheduler) run(ctx context.Context) {
	defer s.wg.Done()
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-t.C:
			s.TickOnce(ctx)
		}
	}
}

func (s *LifecycleScheduler) TickOnce(ctx context.Context) {
	now := s.clock()
	for _, job := range []struct {
		name   string
		ticker LifecycleTicker
	}{
		{"world boss", s.worldBoss},
		{"bloody battle", s.bloodyBattle},
		{"magic king", s.magicKing},
		{"dxd", s.dxd},
		{"dungeon runs", s.dungeonRuns},
		{"fishing", s.fishing},
	} {
		if job.ticker != nil {
			guard.Do(s.logger, job.name+" event", func() { job.ticker.Tick(ctx, now) })
		}
	}
	if s.trials != nil {
		guard.Do(s.logger, "trials event", func() { s.expireTrials(ctx, now) })
	}
}

func (s *LifecycleScheduler) expireTrials(ctx context.Context, now time.Time) {
	for _, charID := range s.trials.ExpireTimedOutRuns(ctx, now) {
		if s.onTrialsExit != nil {
			guard.Do(s.logger, "trials exit", func() { s.onTrialsExit(ctx, charID) })
		}
	}
}
