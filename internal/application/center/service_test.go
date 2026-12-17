// Synchronization tests for CenterService graceful shutdown flush.
package center

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

type slowFlushPlayerCache struct {
	delay time.Duration
	done  atomic.Bool
}

func (c *slowFlushPlayerCache) SaveAllDirty(_ context.Context) (*SaveStats, error) {
	time.Sleep(c.delay)
	c.done.Store(true)
	return &SaveStats{TotalCached: 1, DirtyCount: 1, SavedCount: 1}, nil
}

func (c *slowFlushPlayerCache) Stats() map[string]int {
	return map[string]int{"active_sessions": 1}
}

func TestCenterService_StopWaitsForFinalFlush(t *testing.T) {
	cache := &slowFlushPlayerCache{delay: 80 * time.Millisecond}
	svc := NewService(cache, time.Hour, zap.NewNop())
	svc.Start(context.Background())
	time.Sleep(10 * time.Millisecond)

	svc.Stop()
	if !cache.done.Load() {
		t.Fatalf("CenterService.Stop returned before SaveAllDirty finished")
	}
}
