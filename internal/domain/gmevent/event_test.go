// Tests of the event window, its repetition and the way overlapping events are combined.
package gmevent

import (
	"testing"
	"time"
)

var saturday = time.Date(2027, 1, 2, 0, 0, 0, 0, time.FixedZone("ICT", 7*3600))

func weekend() Event {
	return Event{ID: 1, StartsAt: saturday, EndsAt: saturday.Add(48 * time.Hour), RepeatDays: 7, Exp: 2, Silver: 1, Drop: 1, Upgrade: 1, Enabled: true}
}

func TestWindow(t *testing.T) {
	once, off, until := weekend(), weekend(), weekend()
	once.RepeatDays, off.Enabled = 0, false
	limit := saturday.Add(7*24*time.Hour + time.Hour)
	until.RepeatUntil = &limit
	const day = 24 * time.Hour
	for name, tc := range map[string]struct {
		event Event
		after time.Duration
		want  bool
	}{
		"before the start":        {weekend(), -time.Second, false},
		"at the start":            {weekend(), 0, true},
		"last second":             {weekend(), 2*day - time.Second, true},
		"at the end":              {weekend(), 2 * day, false},
		"next week":               {weekend(), 8 * day, true},
		"next week, monday":       {weekend(), 9 * day, false},
		"a year later":            {weekend(), 52 * 7 * day, true},
		"once, next week":         {once, 8 * day, false},
		"switched off":            {off, 0, false},
		"repeat still allowed":    {until, 7 * day, true},
		"cut by the repeat limit": {until, 7*day + 2*time.Hour, false},
		"after the repeat limit":  {until, 14 * day, false},
	} {
		if _, _, ok := tc.event.Window(saturday.Add(tc.after)); ok != tc.want {
			t.Errorf("%s: running = %v, want %v", name, ok, tc.want)
		}
	}
}

func TestCombineTakesTheStrongestAndRevertsAtTheEnd(t *testing.T) {
	sale := Event{ID: 2, StartsAt: saturday, EndsAt: saturday.Add(time.Hour), Exp: 1.5, Silver: 3, Drop: 1, Upgrade: 1.2, ShopDiscount: 20, Enabled: true}
	events := []Event{weekend(), sale}
	if got, want := Combine(events, saturday), (Effects{Exp: 2, Silver: 3, Drop: 1, Upgrade: 1.2, ShopDiscount: 20}); got != want {
		t.Fatalf("overlap = %+v, want %+v", got, want)
	}
	if got, want := Combine(events, saturday.Add(48*time.Hour)), (Effects{Exp: 1, Silver: 1, Drop: 1, Upgrade: 1}); got != want {
		t.Fatalf("after the end = %+v, want %+v", got, want)
	}
}

func TestScaleRatesNeverPasses100(t *testing.T) {
	base := [11]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30}
	if got, want := ScaleRates(base, 1.5), ([11]int{100, 100, 100, 100, 100, 100, 90, 75, 45, 45, 45}); got != want {
		t.Fatalf("scaled = %v, want %v", got, want)
	}
	if ScaleRates(base, 1) != base {
		t.Fatal("multiplier 1 must not change the rates")
	}
}
