// Nông Dân Chính Hiệu: a rabbit starts in the lower left corner of a 7x7 field and plants every cell it jumps on. It never enters a planted
// cell, and a rock only after it was blown up. One point for each planted cell.
package magicparty

const (
	FieldSize     = 7
	DynamitePrice = 50

	freeDynamite = 3
	rockCount    = 8
)

const (
	Land = iota
	Planted
	Rock
	Next
)

const (
	up = iota
	down
	left
	right
)

var steps = [4][2]int{up: {-1, 0}, down: {1, 0}, left: {0, -1}, right: {0, 1}}

type FarmGame struct {
	Turns
	Field [FieldSize][FieldSize]int `json:"field"`
	Row   int                       `json:"row"`
	Col   int                       `json:"col"`
	Dir   int                       `json:"dir"`
}

func NewFarm(roll Roll) *FarmGame {
	g := &FarmGame{Turns: Turns{freeDynamite, freeDynamite}, Row: FieldSize - 1}
	g.Field[g.Row][g.Col] = Planted
	var free [][2]int
	for row := range g.Field {
		for col, cell := range g.Field[row] {
			if cell == Land && g.toward(row, col) < 0 {
				free = append(free, [2]int{row, col})
			}
		}
	}
	for i := 0; i < rockCount; i++ {
		j := i + roll(len(free)-i)
		free[i], free[j] = free[j], free[i]
		g.Field[free[i][0]][free[i][1]] = Rock
	}
	return g
}

func inField(row, col int) bool { return row >= 0 && row < FieldSize && col >= 0 && col < FieldSize }

func (g *FarmGame) toward(row, col int) int {
	for dir, step := range steps {
		if g.Row+step[0] == row && g.Col+step[1] == col {
			return dir
		}
	}
	return -1
}

func (g *FarmGame) Jump(row, col int) bool {
	dir := g.toward(row, col)
	if !inField(row, col) || dir < 0 || g.Field[row][col] != Land {
		return false
	}
	g.Row, g.Col, g.Dir = row, col, dir
	g.Field[row][col] = Planted
	return true
}

func (g *FarmGame) IsRock(row, col int) bool { return inField(row, col) && g.Field[row][col] == Rock }

func (g *FarmGame) Blast(row, col int) bool {
	if !g.IsRock(row, col) || !g.use() {
		return false
	}
	g.Field[row][col] = Land
	return true
}

func (g *FarmGame) Map(over bool) [][]int {
	out := make([][]int, FieldSize)
	for row := range out {
		out[row] = make([]int, FieldSize)
		for col := range out[row] {
			out[row][col] = g.Field[row][col]
			if !over && out[row][col] == Land && g.toward(row, col) >= 0 {
				out[row][col] = Next
			}
		}
	}
	return out
}

func (g *FarmGame) Points() int {
	planted := 0
	for _, row := range g.Field {
		for _, cell := range row {
			if cell == Planted {
				planted++
			}
		}
	}
	return planted
}
