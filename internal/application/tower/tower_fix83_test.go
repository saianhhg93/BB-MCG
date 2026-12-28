// FIX_83: the M43 numbers, EXP of normal and challenge climbs, and the Monday change of the ranking week.
package tower

import (
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/predef"
)

func TestFix83_M43Guardians(t *testing.T) {
	last := dungeonrun.Fighter{}
	for floor := 1; floor <= MaxFloor; floor++ {
		_, f := guardian(floor)
		if f.CreatureID != 763+(floor-1)%6 || GuardianNPC(floor) != 1137+(floor-1)%6 {
			t.Fatalf("floor %d: creature %d npc %d", floor, f.CreatureID, GuardianNPC(floor))
		}
		if f.HPPct <= last.HPPct || f.AtkPct <= last.AtkPct || f.DefPct <= last.DefPct {
			t.Fatalf("floor %d is not harder than the one before", floor)
		}
		last = f
	}
	for floor, want := range map[int][3]int{20: {200, 700, 700}, 100: {600, 1500, 1100}, 400: {2100, 4500, 2600}} {
		if _, f := guardian(floor); [3]int{f.HPPct, f.AtkPct, f.DefPct} != want {
			t.Fatalf("floor %d: %+v, want %v", floor, f, want)
		}
	}
}

func TestFix83_FloorExp(t *testing.T) {
	each := predef.BasicGetExp[100] * 5 / 100
	if FloorExp(100) != each || each <= 0 || FloorExp(9999) <= 0 {
		t.Fatalf("floor EXP %d, want %d", FloorExp(100), each)
	}
	normal, challenge := &Climb{Floor: 1, Level: 100}, &Climb{Floor: 1, Level: 100, Goal: GoalFor(100)}
	for n := int64(1); n <= 52; n++ {
		normal.win()
		challenge.win()
		want := int64(0)
		if n >= 50 {
			want = each*100 + each*(n-50)
		}
		if normal.Owed != each*n || challenge.Owed != want || challenge.Challenging() != (n < 50) {
			t.Fatalf("after %d floors: %d and %d, want %d and %d", n, normal.Owed, challenge.Owed, each*n, want)
		}
	}
	if GoalFor(60) != 10 || GoalFor(50) != 1 {
		t.Fatal("goal is the level minus 50")
	}
}

func TestFix83_WeekStartsOnMonday(t *testing.T) {
	ict := time.FixedZone("ICT", 7*3600)
	runs := dungeonrun.NewService(nil)
	s := NewService(runs, nil, nil, nil)
	at := func(day, hour, minute int) string {
		runs.SetClock(func() time.Time { return time.Date(2026, 12, day, hour, minute, 0, 0, ict) })
		return s.WeekKey()
	}
	sunday, monday := at(27, 23, 59), at(28, 0, 0)
	if sunday == monday || at(21, 0, 0) != sunday || at(31, 12, 0) != monday {
		t.Fatalf("sunday %s, monday %s", sunday, monday)
	}
}
