// Siêu Trí Tuệ: five faces of nine cells in five colours. A row runs through the left, middle and right face and comes back on the other side, a
// column through the top, middle and bottom face. The more cells of the middle face share one colour at the end, the more points.
package magicparty

const (
	Colours      = 5
	MovePrice    = 10
	ColourPrice  = 10
	ReplacePrice = 100
	freeMoves    = 15
	Side         = 3
	ring         = 3 * Side
	facesInCube  = 5
	cellsOfAFace = Side * Side
	MoveRow      = 0
	MoveColumn   = 1
	TowardStart  = 0
	TowardEnd    = 1
)

var sameColour = [cellsOfAFace + 1]int{0, 5, 5, 5, 8, 12, 20, 30, 40, 50}

type Face [Side][Side]int

type CubeGame struct {
	Turns
	Middle Face `json:"middle"`
	West   Face `json:"west"`
	East   Face `json:"east"`
	North  Face `json:"north"`
	South  Face `json:"south"`
	Spare  int  `json:"spare"`
}

func NewCube(roll Roll) *CubeGame {
	g := &CubeGame{Turns: Turns{freeMoves, freeMoves}, Spare: roll(Colours)}
	var cells [facesInCube * cellsOfAFace]int
	for i := range cells {
		cells[i] = i % Colours
	}
	for i := len(cells) - 1; i > 0; i-- {
		j := roll(i + 1)
		cells[i], cells[j] = cells[j], cells[i]
	}
	for f, face := range []*Face{&g.Middle, &g.West, &g.East, &g.North, &g.South} {
		for i := 0; i < cellsOfAFace; i++ {
			face[i/Side][i%Side] = cells[f*cellsOfAFace+i]
		}
	}
	return g
}

func (g *CubeGame) line(kind, index int) [ring]*int {
	var out [ring]*int
	faces := [Side]*Face{&g.West, &g.Middle, &g.East}
	if kind == MoveColumn {
		faces = [Side]*Face{&g.North, &g.Middle, &g.South}
	}
	for i := range out {
		if kind == MoveColumn {
			out[i] = &faces[i/Side][i%Side][index]
		} else {
			out[i] = &faces[i/Side][index][i%Side]
		}
	}
	return out
}

func (g *CubeGame) Move(kind, index, direction int) bool {
	if kind != MoveRow && kind != MoveColumn || index < 0 || index >= Side || direction != TowardStart && direction != TowardEnd || !g.use() {
		return false
	}
	cells, shift := g.line(kind, index), 1
	if direction == TowardEnd {
		shift = ring - 1
	}
	var old [ring]int
	for i, c := range cells {
		old[i] = *c
	}
	for i, c := range cells {
		*c = old[(i+shift)%ring]
	}
	return true
}

func (g *CubeGame) Swap(row, col int) bool {
	if row < 0 || row >= Side || col < 0 || col >= Side || g.Middle[row][col] == g.Spare {
		return false
	}
	g.Middle[row][col], g.Spare = g.Spare, g.Middle[row][col]
	return true
}

func (g *CubeGame) Recolour(roll Roll) { g.Spare = (g.Spare + 1 + roll(Colours-1)) % Colours }

func (g *CubeGame) Same() int {
	var count [Colours]int
	best := 0
	for _, row := range g.Middle {
		for _, colour := range row {
			count[colour]++
			best = max(best, count[colour])
		}
	}
	return best
}

func (g *CubeGame) Points() int { return sameColour[g.Same()] }
