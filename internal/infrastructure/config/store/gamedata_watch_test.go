// Tests that a burst of edits reloads the game data once and a later edit reloads it again.
package store

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestGameDataNoticesAreGrouped(t *testing.T) {
	s := &Store{log: zap.NewNop()}
	s.gameDataChanged()
	var reloads atomic.Int32
	s.SetGameDataHandler(func() { reloads.Add(1) })
	s.gameData.quiet = 40 * time.Millisecond
	for want := int32(1); want <= 2; want++ {
		for range 5 {
			if err := s.refreshByTable(context.Background(), NoticeGameData); err != nil {
				t.Fatal(err)
			}
		}
		time.Sleep(200 * time.Millisecond)
		if got := reloads.Load(); got != want {
			t.Fatalf("reloads = %d, want %d", got, want)
		}
	}
}
