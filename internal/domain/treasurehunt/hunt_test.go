// The Saturday timetable to the second, and the five level brackets with their fees.
package treasurehunt

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func TestTimetable(t *testing.T) {
	day := time.Date(2026, 3, 28, 0, 0, 0, 0, gametime.ICT)
	h := HuntOf(day.Add(-3 * 24 * time.Hour))
	if h.Key() != "2026-03-28" || HuntOf(day.Add(47*time.Hour)) != h {
		t.Fatalf("saturday %s", h.Key())
	}
	at := func(hour, minute, second int) time.Time {
		return time.Date(2026, 3, 28, hour, minute, second, 0, gametime.ICT)
	}
	for _, c := range []struct {
		now                                   time.Time
		enter, beasts, match, dig, open, over bool
	}{
		{at(18, 59, 59), false, false, false, false, false, false},
		{at(19, 0, 0), true, false, false, false, true, false}, {at(19, 14, 59), true, false, false, false, true, false},
		{at(19, 15, 0), false, true, false, false, true, false}, {at(19, 29, 59), false, true, false, false, true, false},
		{at(19, 30, 0), false, false, true, false, true, false}, {at(19, 59, 59), false, false, true, false, true, false},
		{at(20, 0, 0), false, false, false, true, true, false}, {at(20, 9, 59), false, false, false, true, true, false},
		{at(20, 10, 0), false, false, false, false, false, true},
	} {
		got := []bool{h.Entering(c.now), h.Beasts(c.now), h.Matching(c.now), h.Digging(c.now), h.Open(c.now), h.Over(c.now)}
		for i, want := range []bool{c.enter, c.beasts, c.match, c.dig, c.open, c.over} {
			if got[i] != want {
				t.Fatalf("%v phase %d: got %v", c.now, i, got[i])
			}
		}
		if h.Locked(c.now) != (!c.enter && !c.now.Before(at(19, 0, 0))) {
			t.Fatalf("%v locked", c.now)
		}
	}
	if h.Wave(at(20, 4, 59)) != 0 || h.Wave(at(20, 5, 0)) != 1 {
		t.Fatal("waves")
	}
	if Latest(at(18, 59, 59)).Key() != "2026-03-21" || Latest(at(19, 0, 0)) != h || Latest(day.Add(3*24*time.Hour)) != h {
		t.Fatal("latest")
	}
}

func TestBrackets(t *testing.T) {
	for level, want := range map[int]int{39: -1, 40: 0, 59: 0, 60: 1, 79: 1, 80: 2, 99: 2, 100: 3, 119: 3, 120: 4, 160: 4} {
		if got := BracketOf(level); got != want {
			t.Fatalf("level %d: bracket %d", level, got)
		}
	}
	fees := []int64{100_000, 200_000, 300_000, 500_000, 900_000}
	for i, b := range Brackets {
		if b.Fee != fees[i] {
			t.Fatalf("fee %d: %d", i, b.Fee)
		}
	}
	if BeastOf(Red) != 37 || BeastOf(Blue) != 38 || !Sealed(101) || Sealed(9) {
		t.Fatal("places")
	}
}
