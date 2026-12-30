// The week of the war at every edge: sign-up, draw, gathering, fighting, decision, closing and both claim windows.
package guildwar

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 3, day, hour, minute, 0, 0, gametime.ICT)
}

func TestFix96_WeekOfTheWar(t *testing.T) {
	war := WarOf(at(6, 12, 0))
	if war.Key() != "2026-03-06" || war.Month() != "2026-03-01" || WarOf(at(2, 0, 0)) != war || WarOf(at(8, 23, 59)) != war || WarOf(at(9, 0, 0)) == war {
		t.Fatal(war.Key(), war.Month())
	}
	for _, c := range []struct {
		name     string
		in       func(time.Time) bool
		from, to time.Time
	}{
		{"registering", war.Registering, at(4, 0, 0), at(6, 0, 0)},
		{"gathering", war.Gathering, at(6, 19, 45), at(6, 20, 0)},
		{"fighting", war.Fighting, at(6, 20, 0), at(6, 20, 50)},
		{"field", war.FieldOpen, at(6, 19, 45), at(6, 21, 0)},
		{"claiming", war.Claiming, at(6, 20, 0), at(9, 21, 0)},
	} {
		for when, inside := range map[time.Time]bool{c.from.Add(-time.Second): false, c.from: true, c.to.Add(-time.Second): true, c.to: false} {
			if c.in(when) != inside {
				t.Fatalf("%s at %s", c.name, when)
			}
		}
	}
	for name, c := range map[string]struct {
		in   func(time.Time) bool
		from time.Time
	}{"drawn": {war.Drawn, at(6, 0, 0)}, "started": {war.Started, at(6, 20, 0)}, "deciding": {war.Deciding, at(6, 20, 55)}} {
		if c.in(c.from.Add(-time.Second)) || !c.in(c.from) {
			t.Fatal(name)
		}
	}
	if Latest(at(6, 19, 59)).Key() != "2026-02-27" || Latest(at(6, 20, 0)) != war || Latest(at(9, 12, 0)) != war {
		t.Fatal("latest war")
	}
}

func TestFix96_TitlesOnlyAfterTheLastWarOfTheMonth(t *testing.T) {
	if last := WarOf(at(27, 0, 0)); !last.LastOfMonth() || !last.ClaimingTitle(at(27, 21, 0)) || last.ClaimingTitle(at(27, 20, 59)) || last.ClaimingTitle(at(30, 21, 0)) {
		t.Fatal("last war")
	}
	if early := WarOf(at(20, 0, 0)); early.LastOfMonth() || early.ClaimingTitle(at(20, 22, 0)) {
		t.Fatal("early war")
	}
}
