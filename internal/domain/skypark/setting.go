// Opening of Công Viên Trên Không. The dashboard writes the setting sky_park; without it, or with a broken one, the park is closed.
//
// The times are Vietnamese wall clock times. Tickets are taken back only between two dated seasons (before the start or after the
// end of an enabled setting), so switching the event off for a pause never costs a player anything.
package skypark

import (
	"encoding/json"
	"sync/atomic"
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	StageCount = 6

	DefaultPowerPct = 100
	DefaultDropPct  = 20

	clockLayout = "2006-01-02T15:04"
	maxTickets  = 100_000
	maxPowerPct = 1000
)

var DefaultTickets = [StageCount]int{200, 250, 300, 350, 400, 500}

type Setting struct {
	Start    time.Time
	End      time.Time
	Tickets  [StageCount]int
	PowerPct int
	DropPct  int
}

type saved struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Tickets []int  `json:"tickets"`
	Power   *int   `json:"power"`
	Drop    *int   `json:"drop"`
}

var current atomic.Pointer[Setting]

func Apply(raw []byte) {
	current.Store(parse(raw))
}

func within(value *int, low, high, fallback int) int {
	if value == nil || *value < low || *value > high {
		return fallback
	}
	return *value
}

func parse(raw []byte) *Setting {
	var in saved
	if json.Unmarshal(raw, &in) != nil || !in.Enabled {
		return nil
	}
	start, startErr := time.ParseInLocation(clockLayout, in.Start, gametime.ICT)
	end, endErr := time.ParseInLocation(clockLayout, in.End, gametime.ICT)
	if startErr != nil || endErr != nil || !end.After(start) {
		return nil
	}
	out := &Setting{
		Start: start, End: end, Tickets: DefaultTickets,
		PowerPct: within(in.Power, 1, maxPowerPct, DefaultPowerPct), DropPct: within(in.Drop, 0, 100, DefaultDropPct),
	}
	for i := range min(len(in.Tickets), StageCount) {
		out.Tickets[i] = within(&in.Tickets[i], 0, maxTickets, DefaultTickets[i])
	}
	return out
}

func Open(now time.Time) (Setting, bool) {
	s := current.Load()
	if s == nil || now.Before(s.Start) || !now.Before(s.End) {
		return Setting{}, false
	}
	return *s, true
}

func IsOpen(now time.Time) bool {
	_, open := Open(now)
	return open
}

func BetweenSeasons(now time.Time) bool {
	s := current.Load()
	return s != nil && !IsOpen(now)
}
