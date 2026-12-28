// Canonical Asia/Bangkok (UTC+7 / ICT) game clock and calendar-key helpers.
package gametime

import (
	"fmt"
	"time"
)

var ICT = time.FixedZone("ICT", 7*60*60)

func Now() time.Time {
	return time.Now().In(ICT)
}

func InICT(t time.Time) time.Time {
	if t.IsZero() {
		return Now()
	}
	return t.In(ICT)
}

func DayKey(t time.Time) string {
	return InICT(t).Format("2006-01-02")
}

func CompactDayKey(t time.Time) string {
	return InICT(t).Format("20060102")
}

func MonthKey(t time.Time) string {
	return InICT(t).Format("2006-01")
}

func ISOWeekKey(t time.Time) string {
	year, week := InICT(t).ISOWeek()
	return fmt.Sprintf("%04d-W%02d", year, week)
}

func StartOfDay(t time.Time) time.Time {
	it := InICT(t)
	return time.Date(it.Year(), it.Month(), it.Day(), 0, 0, 0, 0, ICT)
}

func StartOfWeekMonday(t time.Time) time.Time {
	it := InICT(t)
	weekday := int(it.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return StartOfDay(it).AddDate(0, 0, -(weekday - 1))
}

func NextWeekMonday(t time.Time) time.Time {
	return StartOfWeekMonday(t).AddDate(0, 0, 7)
}

func CycleDayMDW(t time.Time) string {
	it := InICT(t)
	return fmt.Sprintf("%d|%d|%d", int(it.Month())-1, it.Day(), int(it.Weekday()))
}

func StartOfWeekAt(t time.Time, day time.Weekday, hour int) time.Time {
	ict := InICT(t)
	start := time.Date(ict.Year(), ict.Month(), ict.Day(), hour, 0, 0, 0, ict.Location())
	start = start.AddDate(0, 0, -((int(ict.Weekday()) - int(day) + 7) % 7))
	if start.After(ict) {
		start = start.AddDate(0, 0, -7)
	}
	return start
}
