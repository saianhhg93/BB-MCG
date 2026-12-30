// The Saturday timetable to the second, the rounds and what a win is worth.
package achilles

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func at(day, hour, minute, second int) time.Time {
	return time.Date(2026, 3, day, hour, minute, second, 0, gametime.ICT)
}

func TestTimetable(t *testing.T) {
	c := Latest(at(28, 19, 0, 0))
	if c.Key() != "2026-03-28" || Latest(at(28, 18, 59, 59)).Key() != "2026-03-21" || Latest(at(31, 9, 0, 0)) != c {
		t.Fatalf("latest %s", c.Key())
	}
	for _, x := range []struct {
		now   time.Time
		open  bool
		round int
		next  time.Duration
	}{
		{at(28, 18, 59, 59), false, 0, 0}, {at(28, 19, 0, 0), true, 0, 2 * time.Minute}, {at(28, 19, 1, 59), true, 0, time.Second},
		{at(28, 19, 2, 0), true, 1, 2 * time.Minute}, {at(28, 21, 57, 50), true, 88, 10 * time.Second}, {at(28, 21, 58, 0), true, 89, 0},
		{at(28, 21, 59, 59), true, 89, 0}, {at(28, 22, 0, 0), false, 90, 0},
	} {
		if c.Open(x.now) != x.open {
			t.Fatalf("%v open", x.now)
		}
		if x.open && (c.Round(x.now) != x.round || c.NextRound(x.now) != x.next) {
			t.Fatalf("%v round %d next %v", x.now, c.Round(x.now), c.NextRound(x.now))
		}
	}
}

func TestPointsAndPlaces(t *testing.T) {
	if PointsFor(50) != 5 || PointsFor(119) != 11 || !Sealed(60) || Sealed(30) {
		t.Fatal("points or places")
	}
}
