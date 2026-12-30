// The boss appears and leaves at the hour chosen in the dashboard.
package worldboss

import (
	"context"
	"testing"
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

func TestBossFollowsTheSchedule(t *testing.T) {
	t.Cleanup(func() { activitytime.Apply(nil) })
	activitytime.Apply([]byte(`{"world_boss":{"start":"09:00"}}`))
	now := time.Date(2026, 12, 31, 8, 59, 0, 0, gametime.ICT)
	s := &Service{nowFn: func() time.Time { return now }}
	for _, step := range []struct {
		hour, minute int
		active       bool
	}{{8, 59, false}, {9, 0, true}, {9, 29, true}, {9, 30, false}, {20, 0, false}} {
		now = time.Date(2026, 12, 31, step.hour, step.minute, 0, 0, gametime.ICT)
		s.Tick(context.Background(), now)
		if s.IsActive() != step.active {
			t.Errorf("%02d:%02d active=%v", step.hour, step.minute, s.IsActive())
		}
	}
}
