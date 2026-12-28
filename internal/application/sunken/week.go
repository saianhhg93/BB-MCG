// Sunken City weeks: they change on Thursday 10:00 Vietnam time, and each week has one of four curses in turn.
package sunken

import (
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	weekDay    = time.Thursday
	weekHour   = 10
	curseCount = 4
	weekDays   = 7
)

func WeekStart(t time.Time) time.Time {
	return gametime.StartOfWeekAt(t, weekDay, weekHour)
}

func WeekKey(t time.Time) string {
	return gametime.DayKey(WeekStart(t))
}

func LastWeekKey(t time.Time) string {
	return gametime.DayKey(WeekStart(t).AddDate(0, 0, -weekDays))
}

func NextWeek(t time.Time) time.Time {
	return WeekStart(t).AddDate(0, 0, weekDays)
}

func CurseOf(t time.Time) int {
	weeks := WeekStart(t).Unix() / int64((weekDays*24*time.Hour)/time.Second)
	return int(weeks%curseCount) + 1
}
