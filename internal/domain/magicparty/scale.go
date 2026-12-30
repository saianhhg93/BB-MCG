// Cân Lượng Đại Sư: put up to ten stones on the scale and come as close to the target as possible. Six kinds of stone have a fixed weight,
// five get a new one each time they are put down. From 2000 on the client covers the last digit and from 2500 on the last two, until the
// player pays for a look; the covered digits are not even sent.
package magicparty

const (
	ScaleSize   = 10
	StoneKinds  = 11
	ShovelPrice = 20
	PeekPrice   = 50

	freeShovels  = 3
	targetFrom   = 2600
	targetSpread = 801
	coverOne     = 2000
	coverTwo     = 2500
)

var weights = [StoneKinds + 1][2]int{1: {50, 50}, 2: {100, 100}, 3: {150, 150}, 4: {200, 200}, 5: {300, 300}, 6: {400, 400},
	7: {1, 100}, 8: {50, 150}, 9: {100, 300}, 10: {200, 500}, 11: {1, 600}}

var closeness = []struct{ gap, points int }{{0, 50}, {10, 40}, {30, 30}, {60, 20}, {150, 10}}

const farPoints = 5

type Stone struct {
	Kind   int `json:"kind"`
	Weight int `json:"weight"`
}

type ScaleGame struct {
	Turns
	Stones [ScaleSize]Stone `json:"stones"`
	Target int              `json:"target"`
	Seen   bool             `json:"seen"`
}

func NewScale(roll Roll) *ScaleGame {
	return &ScaleGame{Turns: Turns{freeShovels, freeShovels}, Target: targetFrom + roll(targetSpread)}
}

func (g *ScaleGame) Count() int {
	n := 0
	for _, s := range g.Stones {
		if s.Kind != 0 {
			n++
		}
	}
	return n
}

func (g *ScaleGame) Weight() int {
	sum := 0
	for _, s := range g.Stones {
		sum += s.Weight
	}
	return sum
}

func (g *ScaleGame) Shown(over bool) int {
	w := g.Weight()
	switch {
	case over || g.Seen || w < coverOne:
		return w
	case w < coverTwo:
		return w / 10 * 10
	}
	return w / 100 * 100
}

func (g *ScaleGame) Peek() bool {
	if g.Seen || g.Weight() < coverOne {
		return false
	}
	g.Seen = true
	return true
}

func (g *ScaleGame) Kinds() []int {
	out := make([]int, ScaleSize)
	for i, s := range g.Stones {
		out[i] = s.Kind
	}
	return out
}

func (g *ScaleGame) Put(kind int, roll Roll) bool {
	if kind < 1 || kind > StoneKinds {
		return false
	}
	for i := range g.Stones {
		if g.Stones[i].Kind == 0 {
			from, to := weights[kind][0], weights[kind][1]
			g.Stones[i], g.Seen = Stone{Kind: kind, Weight: from + roll(to-from+1)}, false
			return true
		}
	}
	return false
}

func (g *ScaleGame) Holds(kind, place int) bool {
	return place >= 1 && place <= ScaleSize && kind != 0 && g.Stones[place-1].Kind == kind
}

func (g *ScaleGame) Dig(kind, place int) bool {
	if !g.Holds(kind, place) || !g.use() {
		return false
	}
	g.Stones[place-1], g.Seen = Stone{}, false
	return true
}

func (g *ScaleGame) Gap() int { return max(g.Weight()-g.Target, g.Target-g.Weight()) }

func (g *ScaleGame) Points() int {
	if g.Count() == 0 {
		return 0
	}
	for _, c := range closeness {
		if g.Gap() <= c.gap {
			return c.points
		}
	}
	return farPoints
}
