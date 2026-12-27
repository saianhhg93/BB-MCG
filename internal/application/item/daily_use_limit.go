// FIX_78 B7: per-character daily use limits for consumables (2795: 3/day, 2796: 5/day)
// backed by atomic Postgres functions on player.character_item_daily_use.
package item

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mcgame-server/pkg/gametime"
)

type DailyUseLimiter interface {
	ConsumeDailyUse(ctx context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error)
	RefundDailyUse(ctx context.Context, charID int64, itemID int, day time.Time, amount int) error
}

var dailyUseLimits = map[int]int{
	2795: 3,
	2796: 5,
}

type DailyUseLimitError struct {
	ItemID int
	Limit  int
}

func (e *DailyUseLimitError) Error() string {
	return fmt.Sprintf("Hôm nay bạn đã dùng đủ %d viên, hãy quay lại vào ngày mai!", e.Limit)
}

func DailyUseLimitMessage(err error) (string, bool) {
	var limitErr *DailyUseLimitError
	if errors.As(err, &limitErr) {
		return limitErr.Error(), true
	}
	return "", false
}

func (s *Service) SetDailyUseLimiter(limiter DailyUseLimiter) {
	s.dailyUseLimiter = limiter
}

func (s *Service) SetNowFunc(fn func() time.Time) {
	s.nowFn = fn
}

func (s *Service) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return gametime.Now()
}
