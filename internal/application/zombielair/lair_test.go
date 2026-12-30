// Pure rule tests for Sào Huyệt Cương Thi (FIX_102 Part A).
package zombielair

import (
	"reflect"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/pkg/gametime"

	"golang.org/x/text/unicode/norm"
)

func TestStartFloorCounts(t *testing.T) {
	now := time.Date(2027, 8, 16, 10, 0, 0, 0, gametime.ICT)
	for floor := 1; floor <= MaxFloor; floor++ {
		for found := 0; found < RequiredCorrectPerFloor; found++ {
			l := NewLair(120)
			l.Floor = floor
			l.Found[floor] = found
			l.PrevNameSet = floor % len(NameSets)
			prevSet := l.PrevNameSet
			rollIdx := 0
			roll := func(n int) int {
				rollIdx++
				return rollIdx % n
			}
			if !l.StartFloor(now, roll) {
				t.Fatalf("floor %d found %d: StartFloor returned false", floor, found)
			}
			if l.PrevNameSet == prevSet {
				t.Fatalf("floor %d found %d: repeated previous name set %d", floor, found, prevSet)
			}
			right, wrong := 0, 0
			used := make(map[dungeonrun.Point]bool, len(l.Zombies))
			for _, z := range l.Zombies {
				if z.Correct {
					right++
				} else {
					wrong++
				}
				pt := dungeonrun.Point{X: z.X, Y: z.Y}
				if used[pt] {
					t.Fatalf("floor %d found %d: duplicate coordinate %v", floor, found, pt)
				}
				used[pt] = true
			}
			wantRight := RequiredCorrectPerFloor - found
			if right != wantRight || wrong != WrongPerFloor {
				t.Fatalf("floor %d found %d: got right=%d wrong=%d, want right=%d wrong=%d", floor, found, right, wrong, wantRight, WrongPerFloor)
			}
			if l.Phase != PhaseHunt {
				t.Fatalf("floor %d found %d: phase=%q, want %q", floor, found, l.Phase, PhaseHunt)
			}
			if l.FloorEndUnix != now.Add(FloorDuration).Unix() {
				t.Fatalf("floor %d found %d: deadline=%d, want %d", floor, found, l.FloorEndUnix, now.Add(FloorDuration).Unix())
			}
		}
	}
}

func TestNameSetsDistinctAfterNFC(t *testing.T) {
	if len(NameSets) != 6 {
		t.Fatalf("expected 6 name sets, got %d", len(NameSets))
	}
	for i, set := range NameSets {
		if len(set.Wrong) != WrongPerFloor {
			t.Fatalf("set %d: expected %d wrong names, got %d", i, WrongPerFloor, len(set.Wrong))
		}
		seen := make(map[string]bool, WrongPerFloor+1)
		all := append([]string{set.Right}, set.Wrong[:]...)
		for _, suffix := range all {
			full := norm.NFC.String(FullZombieName(suffix))
			if seen[full] {
				t.Fatalf("set %d: duplicate name after NFC: %q", i, full)
			}
			seen[full] = true
		}
	}
}

func TestFloorExpireAndRestartNeverExceedsFiveCorrect(t *testing.T) {
	now := time.Date(2027, 8, 16, 10, 0, 0, 0, gametime.ICT)
	l := NewLair(120)
	roll := func(n int) int { return 0 }
	if !l.StartFloor(now, roll) {
		t.Fatal("StartFloor failed")
	}

	defeated := 0
	for _, z := range l.Zombies {
		if !z.Correct || defeated >= 3 {
			continue
		}
		if !l.BeginFight(z.Slot, 120, false) {
			t.Fatalf("BeginFight slot %d failed", z.Slot)
		}
		applied, kind := l.ApplyBattleResult(1, ZombieSpawnNPC, z.Slot, true)
		if !applied || kind != OutcomeRight {
			t.Fatalf("ApplyBattleResult slot %d: applied=%v kind=%q", z.Slot, applied, kind)
		}
		appliedDup, _ := l.ApplyBattleResult(1, ZombieSpawnNPC, z.Slot, true)
		if appliedDup {
			t.Fatalf("duplicate win for slot %d must not apply twice", z.Slot)
		}
		defeated++
	}
	if l.Found[1] != 3 {
		t.Fatalf("found=%d, want 3", l.Found[1])
	}

	var lateSlot int
	var foundLate bool
	for _, z := range l.Zombies {
		if z.Correct && !z.Defeated {
			lateSlot = z.Slot
			foundLate = true
			break
		}
	}
	if !foundLate {
		t.Fatal("expected an alive right zombie")
	}
	if !l.BeginFight(lateSlot, 120, false) {
		t.Fatal("BeginFight late slot failed")
	}

	afterExpire := now.Add(FloorDuration)
	if !l.ExpireFloor(afterExpire) {
		t.Fatal("ExpireFloor returned false")
	}
	if l.Phase != PhaseIdle || len(l.Zombies) != 0 || l.Found[1] != 3 {
		t.Fatalf("after expire: phase=%q zombies=%d found=%d", l.Phase, len(l.Zombies), l.Found[1])
	}

	appliedLate, kindLate := l.ApplyBattleResult(1, ZombieSpawnNPC, lateSlot, true)
	if !appliedLate || kindLate != OutcomeRight {
		t.Fatalf("battle started before expiry and won after expiry must count: applied=%v kind=%q", appliedLate, kindLate)
	}
	if l.Found[1] != 4 {
		t.Fatalf("found after late win=%d, want 4", l.Found[1])
	}

	if !l.StartFloor(afterExpire.Add(time.Minute), roll) {
		t.Fatal("restart floor failed")
	}
	right := 0
	var lastRight int
	for _, z := range l.Zombies {
		if z.Correct {
			right++
			lastRight = z.Slot
		}
	}
	if right != 1 {
		t.Fatalf("after restart with found=4, got %d right zombies, want 1", right)
	}

	if !l.BeginFight(lastRight, 120, false) {
		t.Fatal("BeginFight loss test failed")
	}
	appliedLoss, _ := l.ApplyBattleResult(1, ZombieSpawnNPC, lastRight, false)
	if appliedLoss {
		t.Fatal("losing battle must not mark applied")
	}
	if l.Found[1] != 4 || l.Phase != PhaseHunt {
		t.Fatalf("after loss: found=%d phase=%q", l.Found[1], l.Phase)
	}

	if !l.BeginFight(lastRight, 120, false) {
		t.Fatal("BeginFight final right zombie failed")
	}
	appliedFinal, _ := l.ApplyBattleResult(1, ZombieSpawnNPC, lastRight, true)
	if !appliedFinal || l.Found[1] != 5 || l.Phase != PhaseCleared || len(l.Zombies) != 0 {
		t.Fatalf("after 5th win: applied=%v found=%d phase=%q zombies=%d", appliedFinal, l.Found[1], l.Phase, len(l.Zombies))
	}
	if l.StartFloor(afterExpire.Add(2*time.Minute), roll) {
		t.Fatal("must not restart a cleared floor")
	}
}

func TestNoHangWithZeroDice(t *testing.T) {
	now := time.Date(2027, 8, 16, 10, 0, 0, 0, gametime.ICT)
	roll := func(int) int { return 0 }
	prev := -1
	for i := 0; i < 1000; i++ {
		idx, _ := PickNameSet(prev, roll)
		if idx == prev {
			t.Fatalf("iter %d: repeated prev name set %d", i, prev)
		}
		prev = idx
		l := NewLair(100)
		l.PrevNameSet = i % len(NameSets)
		if !l.StartFloor(now, roll) {
			t.Fatalf("iter %d: StartFloor failed", i)
		}
	}
}

func TestProgressExtRoundTrip(t *testing.T) {
	l := &Lair{
		Level:        120,
		Floor:        3,
		Phase:        PhaseHunt,
		FloorEndUnix: 1818412345,
		Warned:       map[int]bool{5: true},
		Found:        [4]int{0, 5, 5, 2},
		TargetName:   "Cương Thi Tham Ăn",
		PrevNameSet:  2,
		Wave:         4,
		Zombies: []Zombie{
			{Slot: 0, X: 320, Y: 370, Name: "Cương Thi Tham Ăn", Correct: true, Defeated: false},
			{Slot: 1, X: 520, Y: 420, Name: "Cương Thi Tham Ân", Correct: false, Defeated: true},
		},
		BossSummoned: true,
		BossDefeated: false,
		ActiveFight: &ActiveFight{
			Wave:    4,
			Floor:   3,
			Slot:    0,
			Level:   120,
			Correct: true,
			IsBoss:  false,
			Settled: false,
		},
		NextOutcomeID: 7,
		Pending: []PendingOutcome{
			{ID: 6, Kind: OutcomeRight, Floor: 3, Found: 2, Exp: 1000, MoneyBind: 200, Coins: 1},
		},
	}
	var p dungeonrun.Progress
	if err := l.Save(&p); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	got := LairOf(&p)
	if !reflect.DeepEqual(got, l) {
		t.Fatalf("round-trip mismatch:\n got: %+v\nwant: %+v", got, l)
	}
}

func TestScheduleBoundariesICT(t *testing.T) {
	cfg := DefaultConfig()
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"before start", time.Date(2027, 8, 15, 23, 59, 59, 0, gametime.ICT), false},
		{"exact start", time.Date(2027, 8, 16, 0, 0, 0, 0, gametime.ICT), true},
		{"last second", time.Date(2027, 8, 18, 23, 59, 59, 0, gametime.ICT), true},
		{"exact end", time.Date(2027, 8, 19, 0, 0, 0, 0, gametime.ICT), false},
		{"utc before start", time.Date(2027, 8, 15, 16, 59, 59, 0, time.UTC), false},
		{"utc exact start", time.Date(2027, 8, 15, 17, 0, 0, 0, time.UTC), true},
	}
	for _, tc := range cases {
		if got := cfg.IsOpen(tc.at); got != tc.want {
			t.Fatalf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	cfg.TestOpen = true
	if !cfg.IsOpen(time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)) {
		t.Fatal("TestOpen must open event outside schedule")
	}
}
