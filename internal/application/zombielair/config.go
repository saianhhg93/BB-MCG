// Schedule configuration for Sào Huyệt Cương Thi (Vu Lan festival, Vietnam time).
package zombielair

import (
	"strconv"
	"time"

	"mcgame-server/pkg/gametime"
)

var (
	DefaultStartAt = time.Date(2027, 8, 16, 0, 0, 0, 0, gametime.ICT)
	DefaultEndAt   = time.Date(2027, 8, 19, 0, 0, 0, 0, gametime.ICT)
)

type Config struct {
	StartAt  time.Time
	EndAt    time.Time
	TestOpen bool
}

func DefaultConfig() Config {
	return Config{
		StartAt: DefaultStartAt,
		EndAt:   DefaultEndAt,
	}
}

func (c Config) IsOpen(now time.Time) bool {
	if c.TestOpen {
		return true
	}
	t := gametime.InICT(now)
	return !t.Before(c.StartAt) && t.Before(c.EndAt)
}

func CoinExpiryStamp(endAt time.Time) int64 {
	lastMinute := gametime.InICT(endAt).Add(-time.Minute)
	stamp, _ := strconv.ParseInt(lastMinute.Format("200601021504"), 10, 64)
	return stamp
}
