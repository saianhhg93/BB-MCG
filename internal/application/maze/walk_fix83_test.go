// FIX_83: rules every walk keeps, whatever the dice say, and the odds of the cells.
package maze

import (
	"math/rand"
	"slices"
	"testing"
)

func TestFix83_RouteIsStraightOnTheBoard(t *testing.T) {
	for i := 1; i < len(Route); i++ {
		if step := Route[i] - Route[i-1]; step != 6 && (step != 1 || Route[i]%6 == 0) {
			t.Fatalf("cells %d and %d are not neighbours", Route[i-1], Route[i])
		}
	}
	if Route[0] != 0 || Route[End] != 53 {
		t.Fatalf("route from %d to %d", Route[0], Route[End])
	}
}

func TestFix83_WalksEndAndKeepTheirRules(t *testing.T) {
	dice := rand.New(rand.NewSource(83)).Intn
	won, steps := 0, 0
	const walks = 20000
	for range walks {
		w := newWalk(120, 1)
		w.next(dice, defaultWeights)
		for moves := 0; w.End == ""; moves++ {
			if moves > 500 || w.Acts < 0 || w.Pos < 0 || w.Pos >= End || CellName(w.Cell) == "" {
				t.Fatalf("broken walk after %d moves: %+v", moves, w)
			}
			w.confirm(dice)
			w.next(dice, defaultWeights)
		}
		if w.End == EndWon {
			won++
		}
		steps += w.Step
	}
	t.Logf("reached the end in %.1f%% of walks, %.1f steps on average", float64(won)*100/walks, float64(steps)/walks)
	if won < walks/2 || won == walks {
		t.Fatalf("%d of %d walks reach the end", won, walks)
	}
}

func TestFix83_CellsFollowTheirWeights(t *testing.T) {
	seen := map[int]int{}
	for at := range 1000 {
		seen[pickCell(func(n int) int {
			if n != 1000 {
				t.Fatalf("weights add up to %d", n)
			}
			return at
		}, defaultWeights)]++
	}
	for cell, weight := range defaultWeights {
		if seen[cell] != weight {
			t.Fatalf("%s comes up %d times in 1000, want %d", CellName(cell), seen[cell], weight)
		}
	}
}

func TestFix83_LotterySeatsAreDifferentPrizes(t *testing.T) {
	dice := rand.New(rand.NewSource(83)).Intn
	drawn := map[int]int{}
	for range 6000 {
		w := &Walk{Phase: PhaseLottery, Seats: drawSeats(dice)}
		if len(w.OpenPrizes()) != mazeSeats || len(slices.Compact(slices.Sorted(slices.Values(w.Seats)))) != mazeSeats {
			t.Fatalf("seats %v", w.Seats)
		}
		w.Dropped = []int{1, 2, 3}
		p, ok := w.DrawSeat(dice)
		if !ok || p.Seat < 4 || p.PlanID != w.Seats[p.Seat-1] {
			t.Fatalf("drew %+v from %v", p, w.Seats)
		}
		drawn[p.PlanID]++
	}
	if len(drawn) != len(prizes) {
		t.Fatalf("some prizes never come: %v", drawn)
	}
}
