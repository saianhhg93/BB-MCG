// Unified 30s event lifecycle scheduler driving WorldBoss, BloodyBattle, MagicKing, and Sunken City timeouts.
package events

import (
	"context"
	"sync"
	"time"

	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type LifecycleTicker interface {
	Tick(ctx context.Context, now time.Time)
}

type SunkenTimeoutTracker interface {
	ExpireTimedOutRuns(ctx context.Context, now time.Time) []int64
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
	sunken       SunkenTimeoutTracker
	onSunkenExit func(charID int64)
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
	sunken SunkenTimeoutTracker,
	logger *zap.Logger,
) *LifecycleScheduler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &LifecycleScheduler{
		worldBoss:    worldBoss,
		bloodyBattle: bloodyBattle,
		magicKing:    magicKing,
		sunken:       sunken,
		logger:       logger,
		interval:     30 * time.Second,
		clock:        gametime.Now,
		stopCh:       make(chan struct{}),
	}
}

func (s *LifecycleScheduler) SetOnSunkenExit(fn func(charID int64)) {
	s.onSunkenExit = fn
}

func (s *LifecycleScheduler) SetDXDLifecycle(d LifecycleTicker) {
	s.dxd = d
}

func (s *LifecycleScheduler) SetDungeonRunLifecycle(d LifecycleTicker) {
	s.dungeonRuns = d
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
	if s.worldBoss != nil {
		s.worldBoss.Tick(ctx, now)
	}
	if s.bloodyBattle != nil {
		s.bloodyBattle.Tick(ctx, now)
	}
	if s.magicKing != nil {
		s.magicKing.Tick(ctx, now)
	}
	if s.dxd != nil {
		s.dxd.Tick(ctx, now)
	}
	if s.dungeonRuns != nil {
		s.dungeonRuns.Tick(ctx, now)
	}
	if s.sunken != nil {
		expired := s.sunken.ExpireTimedOutRuns(ctx, now)
		if s.onSunkenExit != nil {
			for _, cid := range expired {
				s.onSunkenExit(cid)
			}
		}
	}
	if s.trials != nil {
		expired := s.trials.ExpireTimedOutRuns(ctx, now)
		if s.onTrialsExit != nil {
			for _, cid := range expired {
				s.onTrialsExit(ctx, cid)
			}
		}
	}
}
