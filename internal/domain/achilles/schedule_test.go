// A moved contest opens at the new day and hour, keeps its rounds, and a contest that is switched off never opens.
package achilles

import (
	"testing"
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

func TestMovedContest(t *testing.T) {
	t.Cleanup(func() { activitytime.Apply(nil) })
	sunday := func(hour, minute int) time.Time { return time.Date(2027, 1, 3, hour, minute, 0, 0, gametime.ICT) }
	saturday := time.Date(2027, 1, 2, 19, 30, 0, 0, gametime.ICT)
	if !Latest(saturday).Open(saturday) {
		t.Fatal("closed at the original time")
	}
	activitytime.Apply([]byte(`{"achilles":{"start":"10:00","day":7}}`))
	now := sunday(10, 5)
	c := Latest(now)
	if !c.Open(now) || c.Key() != "2027-01-03" || c.Round(now) != 2 || c.Open(sunday(13, 0)) {
		t.Fatalf("moved contest is wrong: %+v round %d", c, c.Round(now))
	}
	if Latest(saturday).Open(saturday) {
		t.Fatal("still open at the original time")
	}
	activitytime.Apply([]byte(`{"achilles":{"start":"10:00","day":7,"enabled":false}}`))
	if Latest(now).Open(now) {
		t.Fatal("open although switched off")
	}
}
