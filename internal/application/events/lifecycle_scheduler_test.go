// Unit tests for FIX_21.4 LifecycleScheduler dispatching all 4 scheduled event lifecycles cleanly.
package events

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

type stubLifecycleTicker struct {
	ticks atomic.Int32
}

func (s *stubLifecycleTicker) Tick(_ context.Context, _ time.Time) {
	s.ticks.Add(1)
}

type stubTrialsTracker struct {
	expired []int64
}

func (s *stubTrialsTracker) ExpireTimedOutRuns(_ context.Context, _ time.Time) []int64 {
	return s.expired
}

func TestLifecycleScheduler_TicksAllServicesAndCleanStop(t *testing.T) {
	wb := &stubLifecycleTicker{}
	bb := &stubLifecycleTicker{}
	mk := &stubLifecycleTicker{}
	trials := &stubTrialsTracker{expired: []int64{42}}
	var exited []int64

	sched := NewLifecycleScheduler(wb, bb, mk, zap.NewNop()).WithInterval(10 * time.Millisecond)
	sched.SetTrialsLifecycle(trials, func(_ context.Context, cid int64) {
		exited = append(exited, cid)
	})
	sched.TickOnce(context.Background())

	if wb.ticks.Load() != 1 || bb.ticks.Load() != 1 || mk.ticks.Load() != 1 {
		t.Fatalf("expected 1 tick each, got wb=%d bb=%d mk=%d", wb.ticks.Load(), bb.ticks.Load(), mk.ticks.Load())
	}
	if len(exited) != 1 || exited[0] != 42 {
		t.Fatalf("expected exited=[42], got %v", exited)
	}

	ctx, cancel := context.WithCancel(context.Background())
	sched.Start(ctx)
	time.Sleep(25 * time.Millisecond)
	sched.Stop()
	cancel()
}

type panickingTicker struct{ rounds atomic.Int32 }

func (p *panickingTicker) Tick(context.Context, time.Time) {
	p.rounds.Add(1)
	panic("event is broken")
}

func TestLifecycleScheduler_OneBrokenEventStopsNothing(t *testing.T) {
	broken, bb, mk := &panickingTicker{}, &stubLifecycleTicker{}, &stubLifecycleTicker{}
	sched := NewLifecycleScheduler(broken, bb, mk, zap.NewNop()).WithInterval(5 * time.Millisecond)
	var left atomic.Int32
	sched.SetTrialsLifecycle(&stubTrialsTracker{expired: []int64{1, 2}}, func(_ context.Context, id int64) {
		if id == 1 {
			panic("first player fails")
		}
		left.Add(1)
	})
	sched.Start(context.Background())
	deadline := time.Now().Add(5 * time.Second)
	for broken.rounds.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	sched.Stop()
	if broken.rounds.Load() < 3 || bb.ticks.Load() < 3 || mk.ticks.Load() < 3 || left.Load() < 3 {
		t.Fatalf("rounds: broken=%d bloody=%d magic=%d exits=%d", broken.rounds.Load(), bb.ticks.Load(), mk.ticks.Load(), left.Load())
	}
}
