// Park weeks change on Thursday 6:00 Vietnam time. One row per character and week holds the highest stage passed and the chests taken.
package skypark

import (
	"context"
	"time"

	"mcgame-server/pkg/gametime"
)

type WeekRecord struct {
	CharacterID int64
	Passed      int
	Chests      int
}

type WeekStore interface {
	WeekStatus(ctx context.Context, week string, charIDs []int64) (map[int64]WeekRecord, error)
	MarkPassed(ctx context.Context, week string, charIDs []int64, stage int) error
	SetChest(ctx context.Context, week string, charID int64, stage int, taken bool) (bool, error)
}

func WeekKey(t time.Time) string {
	return gametime.DayKey(gametime.StartOfWeekAt(t, WeekResetDay, WeekResetHour))
}

func (r WeekRecord) Took(stage int) bool {
	return r.Chests&(1<<(stage-1)) != 0
}

func (s *Service) Week(ctx context.Context, charIDs []int64) (map[int64]WeekRecord, error) {
	return s.weeks.WeekStatus(ctx, WeekKey(s.runs.Now()), charIDs)
}

func NextStage(records map[int64]WeekRecord) int {
	highest := 0
	for _, rec := range records {
		highest = max(highest, rec.Passed)
	}
	return highest + 1
}
