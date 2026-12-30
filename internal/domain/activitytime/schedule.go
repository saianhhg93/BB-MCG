// The schedule in force. Apply replaces it as a whole and drops every entry that is not usable, so a wrong setting means the original time.
package activitytime

import (
	"encoding/json"
	"sync/atomic"
	"time"

	"mcgame-server/pkg/gametime"
)

type plan struct {
	start time.Duration
	day   int
	off   bool
}

type entry struct {
	Start   string `json:"start"`
	Day     int    `json:"day"`
	Enabled *bool  `json:"enabled"`
}

var current atomic.Pointer[map[string]plan]

func Apply(raw []byte) {
	var saved map[string]json.RawMessage
	_ = json.Unmarshal(raw, &saved)
	plans := make(map[string]plan, len(saved))
	for key, value := range saved {
		spec, known := table[key]
		var e entry
		if !known || json.Unmarshal(value, &e) != nil {
			continue
		}
		plans[key] = planOf(spec, e)
	}
	current.Store(&plans)
}

func planOf(spec Spec, e entry) plan {
	p := plan{start: spec.Start, day: spec.Day, off: e.Enabled != nil && !*e.Enabled}
	if clock, err := time.Parse("15:04", e.Start); err == nil {
		start := time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute
		if start >= earliest && start+spec.Span < day {
			p.start = start
		}
	}
	if spec.MovesDay && e.Day >= 1 && e.Day <= 7 {
		p.day = e.Day
	}
	return p
}

func planFor(key string) plan {
	if plans := current.Load(); plans != nil {
		if p, ok := (*plans)[key]; ok {
			return p
		}
	}
	spec := table[key]
	return plan{start: spec.Start, day: spec.Day}
}

func Enabled(key string) bool { return !planFor(key).off }

func Shift(key string) time.Duration { return planFor(key).start - table[key].Start }

func DayOfWeek(monday time.Time, key string) time.Time {
	return monday.AddDate(0, 0, planFor(key).day-1)
}

func Today(key string, now time.Time) (start, end time.Time) {
	start = gametime.StartOfDay(now).Add(planFor(key).start)
	return start, start.Add(table[key].Span)
}

func Open(key string, now time.Time) bool {
	start, end := Today(key, now)
	return Enabled(key) && !now.Before(start) && now.Before(end)
}
