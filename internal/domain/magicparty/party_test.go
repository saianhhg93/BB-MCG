// The rules of the three games, their points, and the periods and packs of the rankings.
package magicparty

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

func dice(seed int64) Roll { return rand.New(rand.NewSource(seed)).Intn }

func emptyFarm() *FarmGame {
	g := &FarmGame{Turns: Turns{3, 3}, Row: 6}
	g.Field[6][0] = Planted
	return g
}

func TestFarmDeal(t *testing.T) {
	for seed := int64(0); seed < 200; seed++ {
		g, rocks := NewFarm(dice(seed)), 0
		for _, row := range g.Field {
			for _, c := range row {
				if c == Rock {
					rocks++
				}
			}
		}
		want(t, "rocks", rocks, 8)
		want(t, "start", [3]int{g.Row, g.Col, g.Field[6][0]}, [3]int{6, 0, Planted})
		want(t, "ways out", g.Field[5][0] == Land && g.Field[6][1] == Land, true)
		want(t, "points", g.Points(), 1)
		want(t, "turns", g.Turns, Turns{3, 3})
	}
}

func TestFarmJump(t *testing.T) {
	g := emptyFarm()
	for _, c := range [][2]int{{4, 0}, {5, 1}, {6, 0}, {7, 0}, {6, -1}} {
		want(t, fmt.Sprint("jump to ", c), g.Jump(c[0], c[1]), false)
	}
	want(t, "untouched", *g, *emptyFarm())
	for i, c := range [][3]int{{5, 0, 0}, {5, 1, 3}, {6, 1, 1}, {6, 2, 3}, {5, 2, 0}} {
		want(t, fmt.Sprint("step ", i), g.Jump(c[0], c[1]), true)
		want(t, fmt.Sprint("place ", i), [3]int{g.Row, g.Col, g.Dir}, c)
	}
	want(t, "back into carrots", g.Jump(5, 1), false)
	want(t, "points", g.Points(), 6)
	m := g.Map(false)
	want(t, "map", [4]int{m[5][1], m[4][2], m[5][3], m[0][0]}, [4]int{Planted, Next, Next, Land})
	want(t, "map at the end", g.Map(true)[4][2], Land)
	side := emptyFarm()
	side.Row, side.Col = 3, 3
	want(t, "left", side.Jump(3, 2) && side.Dir == 2, true)
}

func TestFarmBlast(t *testing.T) {
	g := emptyFarm()
	g.Field[5][0], g.Field[0][6] = Rock, Rock
	want(t, "jump on a rock", g.Jump(5, 0), false)
	want(t, "blast land", g.Blast(6, 1), false)
	want(t, "blast outside", g.Blast(7, 0) || g.Blast(-1, 0) || g.Blast(0, 7) || g.Blast(0, -1), false)
	want(t, "nothing used", g.Left, 3)
	want(t, "blast far", g.Blast(0, 6), true)
	want(t, "blast near", g.Blast(5, 0), true)
	want(t, "turns", g.Turns, Turns{1, 3})
	want(t, "jump after it", g.Jump(5, 0), true)
	g.Left, g.Field[4][0] = 0, Rock
	want(t, "none left", g.Blast(4, 0), false)
	g.More()
	want(t, "one more", g.Turns, Turns{1, 4})
	want(t, "bought", g.Blast(4, 0), true)
}

func TestScale(t *testing.T) {
	top := func(n int) int { return n - 1 }
	low := func(int) int { return 0 }
	want(t, "target", [2]int{NewScale(low).Target, NewScale(top).Target}, [2]int{2600, 3400})
	for kind, w := range map[int][2]int{1: {50, 50}, 2: {100, 100}, 3: {150, 150}, 4: {200, 200}, 5: {300, 300}, 6: {400, 400}, 7: {1, 100}, 8: {50, 150}, 9: {100, 300}, 10: {200, 500}, 11: {1, 600}} {
		g := NewScale(low)
		want(t, "put", g.Put(kind, low) && g.Put(kind, top), true)
		want(t, fmt.Sprint("weights of ", kind), [2]int{g.Stones[0].Weight, g.Stones[1].Weight}, w)
	}
	g := NewScale(low)
	want(t, "unknown stone", g.Put(0, low) || g.Put(12, low), false)
	for i := 0; i < 10; i++ {
		want(t, "place", g.Put(6, low), true)
	}
	want(t, "full", g.Put(1, low), false)
	want(t, "count", g.Count(), 10)
	want(t, "wrong stone", g.Dig(5, 1), false)
	want(t, "wrong place", g.Dig(6, 0) || g.Dig(6, 11), false)
	want(t, "kept", g.Turns, Turns{3, 3})
	want(t, "dig", g.Dig(6, 4), true)
	want(t, "empty place", g.Dig(0, 4), false)
	want(t, "after digging", [3]int{g.Count(), g.Weight(), g.Left}, [3]int{9, 3600, 2})
	want(t, "put into the gap", g.Put(1, low) && g.Kinds()[3] == 1, true)
	g.Left = 0
	want(t, "no shovel", g.Dig(6, 1), false)
	want(t, "still there", g.Kinds()[0], 6)
}

func TestScaleCovered(t *testing.T) {
	weigh := func(w int) *ScaleGame { return &ScaleGame{Stones: [10]Stone{{Kind: 11, Weight: w}}} }
	for w, shown := range map[int]int{1999: 1999, 2000: 2000, 2019: 2010, 2499: 2490, 2500: 2500, 2699: 2600} {
		g := weigh(w)
		want(t, fmt.Sprint("shown ", w), g.Shown(false), shown)
		want(t, fmt.Sprint("shown at the end ", w), g.Shown(true), w)
		want(t, fmt.Sprint("peek at ", w), g.Peek(), w >= 2000)
		want(t, fmt.Sprint("after a peek ", w), g.Shown(false), w)
		want(t, "second peek", g.Peek(), false)
	}
	g := weigh(2699)
	g.Peek()
	g.Put(1, dice(1))
	want(t, "covered by a new stone", g.Shown(false), 2700)
	g.Peek()
	g.Left = 1
	g.Dig(1, 2)
	want(t, "covered by digging", g.Shown(false), 2600)
}

func TestScalePoints(t *testing.T) {
	want(t, "no stone", (&ScaleGame{}).Points(), 0)
	for gap, points := range map[int]int{0: 50, 1: 40, 10: 40, 11: 30, 30: 30, 31: 20, 60: 20, 61: 10, 150: 10, 151: 5, 2000: 5} {
		for _, w := range []int{3000 - gap, 3000 + gap} {
			g := &ScaleGame{Target: 3000, Stones: [10]Stone{{Kind: 11, Weight: w}}}
			want(t, fmt.Sprint("points of ", w), g.Points(), points)
		}
	}
}

func colours(g *CubeGame) (out [5]int) {
	for _, f := range []Face{g.Middle, g.West, g.East, g.North, g.South} {
		for _, row := range f {
			for _, c := range row {
				out[c]++
			}
		}
	}
	return out
}

func TestCubeDeal(t *testing.T) {
	first := *NewCube(dice(1))
	want(t, "colours", colours(&first), [5]int{9, 9, 9, 9, 9})
	want(t, "turns", first.Turns, Turns{15, 15})
	want(t, "another deal", *NewCube(dice(2)) == first, false)
}

func TestCubeMove(t *testing.T) {
	deal := func() *CubeGame {
		g := &CubeGame{Turns: Turns{15, 15}}
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				g.West[i][j], g.Middle[i][j], g.East[i][j] = 100+10*i+j, 200+10*i+j, 300+10*i+j
				g.North[i][j], g.South[i][j] = 400+10*i+j, 500+10*i+j
			}
		}
		return g
	}
	g := deal()
	want(t, "row to the left", g.Move(0, 1, 0), true)
	want(t, "west", g.West[1], [3]int{111, 112, 210})
	want(t, "middle", g.Middle[1], [3]int{211, 212, 310})
	want(t, "east", g.East[1], [3]int{311, 312, 110})
	want(t, "other row", g.Middle[0], [3]int{200, 201, 202})
	want(t, "used", g.Turns, Turns{14, 15})
	want(t, "and back", g.Move(0, 1, 1), true)
	g.Turns = deal().Turns
	want(t, "same as before", *g, *deal())
	want(t, "column up", g.Move(1, 2, 0), true)
	want(t, "north", [3]int{g.North[0][2], g.North[1][2], g.North[2][2]}, [3]int{412, 422, 202})
	want(t, "middle column", [3]int{g.Middle[0][2], g.Middle[1][2], g.Middle[2][2]}, [3]int{212, 222, 502})
	want(t, "south", [3]int{g.South[0][2], g.South[1][2], g.South[2][2]}, [3]int{512, 522, 402})
	g = deal()
	for _, m := range [][3]int{{2, 0, 0}, {-1, 0, 0}, {0, 3, 0}, {0, -1, 0}, {1, 0, 2}, {1, 0, -1}} {
		want(t, fmt.Sprint("move ", m), g.Move(m[0], m[1], m[2]), false)
	}
	want(t, "untouched", *g, *deal())
	g.Left = 0
	want(t, "no move left", g.Move(0, 0, 0), false)
}

func TestCubeSwapAndRecolour(t *testing.T) {
	g := &CubeGame{Spare: 3}
	want(t, "outside", g.Swap(3, 0) || g.Swap(-1, 0) || g.Swap(0, 3) || g.Swap(0, -1), false)
	want(t, "swap", g.Swap(1, 2), true)
	want(t, "changed places", [2]int{g.Middle[1][2], g.Spare}, [2]int{3, 0})
	want(t, "same colour", g.Swap(0, 0), false)
	seen := map[int]bool{}
	for n := 0; n < 4; n++ {
		g.Spare = 3
		g.Recolour(func(sides int) int { want(t, "sides", sides, 4); return n })
		seen[g.Spare] = true
	}
	want(t, "the other four", len(seen) == 4 && !seen[3], true)
}

func TestCubePoints(t *testing.T) {
	for same, points := range map[int]int{9: 50, 8: 40, 7: 30, 6: 20, 5: 12, 4: 8, 3: 5, 2: 5} {
		g := &CubeGame{}
		for i := 0; i < 9; i++ {
			colour := 1 + (i-same)%4
			if i < same {
				colour = 0
			}
			g.Middle[i/3][i%3] = colour
		}
		if same >= 3 {
			want(t, "same", g.Same(), same)
		}
		want(t, fmt.Sprint("points of ", same), g.Points(), points)
	}
}

func TestBoards(t *testing.T) {
	at := time.Date(2026, 3, 30, 0, 0, 1, 0, gametime.ICT)
	period := func(b Board) string { return fmt.Sprint(b.Name, b.From, b.To, b.Needed) }
	want(t, "today", period(Daily(at)), "day2026-03-302026-03-3060")
	want(t, "yesterday", period(LastDaily(at)), "day2026-03-292026-03-2960")
	want(t, "week", period(Weekly(at)), "week2026-03-302026-04-05300")
	want(t, "last week", period(LastWeekly(at)), "week2026-03-232026-03-29300")
	want(t, "sunday", period(Weekly(at.Add(-time.Minute))), "week2026-03-232026-03-29300")
	for place, pack := range map[int][2]int{0: {0, 0}, 1: {5739, 5754}, 2: {5740, 5755}, 3: {5741, 5756}, 4: {5742, 5757}, 5: {5742, 5757}, 6: {5743, 5758}, 10: {5743, 5758}, 11: {0, 0}} {
		want(t, fmt.Sprint("packs of ", place), [2]int{Daily(at).Pack(place, 60), Weekly(at).Pack(place, 300)}, pack)
	}
	want(t, "too few points", Daily(at).Pack(1, 59)+Weekly(at).Pack(1, 299), 0)
}
