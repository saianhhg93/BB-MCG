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

type stubSunkenTracker struct {
	expired []int64
}

func (s *stubSunkenTracker) ExpireTimedOutRuns(_ context.Context, _ time.Time) []int64 {
	return s.expired
}

func TestLifecycleScheduler_TicksAllServicesAndCleanStop(t *testing.T) {
	wb := &stubLifecycleTicker{}
	bb := &stubLifecycleTicker{}
	mk := &stubLifecycleTicker{}
	sunken := &stubSunkenTracker{expired: []int64{42}}
	var exited []int64

	sched := NewLifecycleScheduler(wb, bb, mk, sunken, zap.NewNop()).WithInterval(10 * time.Millisecond)
	sched.SetOnSunkenExit(func(cid int64) {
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
