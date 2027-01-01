// M54 balance table of Công Viên Trên Không. Sourced from the play video: who stands in each fight, 3 rounds in stage 1, 3 wrong
// answers in stage 2, a gap of 3 rounds in stage 3, and that the creatures of stages 1 and 2 have half the life of the others.
//
// Server choices, tune them here only: the strength (percent of creature 2192 at the highest level of the team), what an easier
// stage takes off, the share of life a smaller team faces, the number of boxes, and which creature casts which skill.
// A creature casts once in three rounds, one step apart from its neighbours. Skills 71063, 71067, 71072, 71079 and 72005 exist in
// the data but nothing shows who used them, so nobody does.
package skypark

import "mcgame-server/internal/application/dungeonrun"

const (
	SpeedRounds   = 3
	QuizQuestions = 10
	QuizMistakes  = 3
	RoundGap      = 3
	BoxCount      = 15
	BoxColumns    = 5

	EasyCutPct = 30

	knockOutSkill = 71069
)

var (
	teamLifePct = [TeamMax]int{50, 65, 80, 90, 100}

	boxOrigin = dungeonrun.Point{X: 520, Y: 690}
	boxStep   = dungeonrun.Point{X: 142, Y: 105}

	chestOffset = dungeonrun.Point{X: -160, Y: 90}
	chestStep   = dungeonrun.Point{X: 80, Y: 0}

	unitScale = dungeonrun.StatScale{HP: 1, Atk: 4, Def: 8}
)

type unit struct {
	CreatureID int
	Count      int
	LifePct    int
	AtkPct     int
	Target     bool
}

var formations = map[int][]unit{
	2603: {{CreatureID: 2323, Count: 5, LifePct: 30, AtkPct: 50}, {CreatureID: 2324, Count: 5, LifePct: 30, AtkPct: 50}},
	2604: {{CreatureID: 2325, Count: 5, LifePct: 30, AtkPct: 50}, {CreatureID: 2326, Count: 5, LifePct: 30, AtkPct: 50}},
	2598: {{CreatureID: 2314, Count: 1, LifePct: 120, AtkPct: 100}, {CreatureID: 2315, Count: 1, LifePct: 60, AtkPct: 60}, {CreatureID: 2316, Count: 1, LifePct: 60, AtkPct: 80}},
	2599: {{CreatureID: 2317, Count: 1, LifePct: 120, AtkPct: 100}, {CreatureID: 2318, Count: 1, LifePct: 60, AtkPct: 60}, {CreatureID: 2319, Count: 1, LifePct: 60, AtkPct: 80}},
	2606: {{CreatureID: 2320, Count: 5, LifePct: 60, AtkPct: 60}},
	2602: {{CreatureID: 2321, Count: 1, LifePct: 200, AtkPct: 100, Target: true}, {CreatureID: 2322, Count: 9, LifePct: 60, AtkPct: 60}},
	2605: {
		{CreatureID: 2327, Count: 1, LifePct: 200, AtkPct: 150, Target: true},
		{CreatureID: 2328, Count: 3, LifePct: 60, AtkPct: 60}, {CreatureID: 2329, Count: 3, LifePct: 60, AtkPct: 60}, {CreatureID: 2330, Count: 3, LifePct: 60, AtkPct: 60},
	},
}

var enemySkills = map[int][]int{
	2323: {71055, 0, 0},
	2324: {71056, 0, 0},
	2325: {71057, 0, 0},
	2326: {71058, 0, 0},
	2314: {71059, 0, 71060, 0},
	2315: {71061, 0, 0},
	2316: {71062, 0, 0},
	2317: {71075, 0, 71076, 0},
	2318: {71077, 0, 0},
	2319: {71078, 0, 0},
	2320: {71064, 0, 71065, 0},
	2321: {71066, 0, 0},
	2322: {71068, 0, 0},
	2327: {71070, 0, 71070, knockOutSkill},
	2328: {71071, 0, 0},
	2329: {71073, 0, 0},
	2330: {71074, 0, 0},
}

var healSkills = []int{71061, 71066, 71074, 71077}

const innocentID = 2322
