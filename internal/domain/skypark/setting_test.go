// FIX_111-4: the park opens only between two dates of an enabled setting, and broken numbers fall back to the defaults.
package skypark

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func TestSettingWindow(t *testing.T) {
	t.Cleanup(func() { Apply(nil) })
	at := func(day, hour int) time.Time { return time.Date(2027, 2, day, hour, 0, 0, 0, gametime.ICT) }
	const dates = `"start":"2027-02-10T06:00","end":"2027-02-20T06:00"`
	for _, c := range []struct {
		name          string
		raw           string
		now           time.Time
		open, between bool
	}{
		{"no setting", ``, at(12, 0), false, false},
		{"switched off", `{"enabled":false,` + dates + `}`, at(25, 0), false, false},
		{"before", `{"enabled":true,` + dates + `}`, at(10, 5), false, true},
		{"first hour", `{"enabled":true,` + dates + `}`, at(10, 6), true, false},
		{"after", `{"enabled":true,` + dates + `}`, at(20, 6), false, true},
		{"end before start", `{"enabled":true,"start":"2027-02-20T06:00","end":"2027-02-10T06:00"}`, at(12, 0), false, false},
	} {
		Apply([]byte(c.raw))
		if IsOpen(c.now) != c.open || BetweenSeasons(c.now) != c.between {
			t.Errorf("%s: open=%v between=%v", c.name, IsOpen(c.now), BetweenSeasons(c.now))
		}
	}
	Apply([]byte(`{"enabled":true,` + dates + `,"tickets":[10,-5],"power":0,"drop":0}`))
	got, _ := Open(at(12, 0))
	if got.Tickets != [StageCount]int{10, 250, 300, 350, 400, 500} || got.PowerPct != DefaultPowerPct || got.DropPct != 0 {
		t.Errorf("setting is %+v", got)
	}
}
