// The battlefield as the client draws it. Every position is the one in DotaPanel.as, times ten. Health, damage, speed on the server, ranges
// and which soldiers march at which level have no source: they are server choices, tune them here only.
package asura

const (
	Lanes     = 3
	SquadSize = 5
	MaxLevel  = 2

	CityHP    = int64(100_000_000)
	TowerHP   = int64(40_000)
	SoldierHP = int64(1_000)

	TowerShare = 4
	CityShare  = 20

	Speed = 4.08

	soldierHit     = 40.0
	buildingHit    = 300.0
	cityScale      = 1_000.0
	soldierReach   = 150
	buildingReach  = 400
	soldierAlert   = 200
	buildingAlert  = 350
	AttackReach    = 500
	springReach    = 200
	towersPerLevel = 2

	SupportPct = 10
)

type Kind int

const (
	Soldier Kind = iota
	Tower
	City
)

const (
	towerSerial   = 1
	citySerial    = 21
	springSerial  = 31
	soldierSerial = 1000
	perWave       = 2 * Lanes * SquadSize
)

type spot [2]int

var (
	levelAttack  = [MaxLevel + 1]int{100, 130, 160}
	levelDefence = [MaxLevel + 1]int{100, 150, 250}

	laneY = [Lanes]int{400, 1500, 2650}

	squadX = [3][SquadSize]int{Alliance: {1300, 1300, 1300, 1250, 1250}, Demons: {4900, 4900, 4900, 4950, 4950}}
	squadY = [SquadSize]int{-20, 0, 20, -10, 10}

	towerX = [3][2]int{Alliance: {2550, 1650}, Demons: {3550, 4450}}
	cityX  = [3]int{Alliance: 850, Demons: 5250}

	springs = [3][2]spot{Alliance: {{300, 1000}, {300, 2100}}, Demons: {{5950, 1000}, {5950, 2100}}}

	towerNPC  = [3][2]int{Alliance: {2145, 2155}, Demons: {2148, 2156}}
	cityNPC   = [3]int{Alliance: 2152, Demons: 2151}
	springNPC = [3]int{Alliance: 2153, Demons: 2154}

	squads = [3][MaxLevel + 1][2]int{
		Alliance: {{2146, 2147}, {2157, 2158}, {2159, 2158}},
		Demons:   {{2149, 2150}, {2160, 2161}, {2162, 2161}},
	}
)

const SquadFront = 3

type Spring struct {
	Serial int
	NPC    int
	Side   int
	Line   int
}

func Springs() []Spring {
	var out []Spring
	for _, side := range []int{Alliance, Demons} {
		for i := range springs[side] {
			out = append(out, Spring{Serial: springSerial + (side-1)*2 + i, NPC: springNPC[side], Side: side, Line: i + 1})
		}
	}
	return out
}

func Base(side, turn int) (int, int) {
	at := springs[side][turn%2]
	return at[0], at[1]
}

func AtSpring(side, x, y int) bool {
	for _, at := range springs[side] {
		if near(x, y, at[0], at[1], springReach) {
			return true
		}
	}
	return false
}

func near(x, y, toX, toY, reach int) bool {
	dx, dy := x-toX, y-toY
	return dx*dx+dy*dy <= reach*reach
}

func Near(x, y, toX, toY int) bool { return near(x, y, toX, toY, AttackReach) }
