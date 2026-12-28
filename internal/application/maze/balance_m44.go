// M26, M27 and M44 balance tables of Mê Trận: guardians, EXP, the final chest, prices and prizes. Tune numbers here only.
package maze

import (
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/predef"
)

const (
	StartActs     = 25
	StartSkips    = 3
	StartRecovers = 3
	QuizTotal     = 5

	FreeRefreshes  = 2
	DailyEntries   = 1
	MaxColour      = 5
	RefreshGold    = 5
	RefreshPct     = 70
	ExtraSkipGold  = 5
	ExtraRecover   = 5
	MaxDrops       = 4
	DropGoldStep   = 5
	VitalsPct      = 20
	LuckPct        = 20
	QuizExpPct     = 10
	MedalID        = 122
	mazeSeats      = 5
	fullPct        = 100
	finalExpHalves = 5
)

type cellFight struct {
	Creature int
	Scale    dungeonrun.StatScale
	ExpPct   int64
}

var cellFights = map[int]cellFight{
	CellRiot:   {1389, dungeonrun.StatScale{HP: 1, Atk: 5, Def: 6}, 20},
	CellElite:  {1390, dungeonrun.StatScale{HP: 1, Atk: 7, Def: 8}, 30},
	CellAmbush: {1391, dungeonrun.StatScale{HP: 2, Atk: 7, Def: 8}, 40},
	CellBoss:   {1392, dungeonrun.StatScale{HP: 3, Atk: 8, Def: 10}, 100},
}

var defaultWeights = map[int]int{
	CellHop: 50, CellWarp: 50, CellTire: 50, CellRest: 50, CellSpring: 40, CellTrap: 20, CellLuck: 40, CellShop: 75,
	CellLottery: 75, CellQuiz: 50, CellRiot: 160, CellElite: 200, CellAmbush: 100, CellBoss: 40,
}

type chest struct {
	ExpDoubled int64
	Feed       int
	Evolve     int
	Glory      int
	MedalPct   int
}

const (
	itemFeed   = 3804
	itemEvolve = 3805
	itemGlory  = 3816
)

var chests = [MaxColour + 1]chest{
	1: {2, 1, 0, 1, 30},
	2: {3, 2, 1, 1, 40},
	3: {5, 3, 2, 2, 60},
	4: {8, 4, 5, 3, 80},
	5: {14, 9, 10, 4, 100},
}

type Offer struct {
	SID    int
	ItemID int
	Before int64
	After  int64
}

var Offers = [2]Offer{{1, 4724, 20, 10}, {2, 4674, 30, 15}}

type Prize struct {
	PlanID int
	ItemID int
	Count  int
	Weight int
	Seat   int
}

var prizes = []Prize{
	{PlanID: 20217, ItemID: itemGlory, Count: 1, Weight: 80},
	{PlanID: 20218, ItemID: 3815, Count: 1, Weight: 50},
	{PlanID: 20219, ItemID: itemEvolve, Count: 1, Weight: 100},
	{PlanID: 20220, ItemID: itemFeed, Count: 1, Weight: 100},
	{PlanID: 20230, ItemID: 3427, Count: 1, Weight: 50},
	{PlanID: 20231, ItemID: 3245, Count: 1, Weight: 50},
}

func prizeOf(planID int) (Prize, bool) {
	for _, p := range prizes {
		if p.PlanID == planID {
			return p, true
		}
	}
	return Prize{}, false
}

func basicExp(level int) int64 {
	table := predef.BasicGetExp
	return table[max(0, min(level, len(table)-1))]
}

func FinalReward(level, colour int) (dungeonrun.PendingReward, int) {
	c := chests[max(1, min(colour, MaxColour))]
	out := dungeonrun.PendingReward{Exp: basicExp(level) * c.ExpDoubled * finalExpHalves / 2}
	for _, it := range []dungeonrun.RewardItem{{TemplateID: itemFeed, Qty: c.Feed}, {TemplateID: itemEvolve, Qty: c.Evolve}, {TemplateID: itemGlory, Qty: c.Glory}} {
		if it.Qty > 0 {
			it.IsBound = true
			out.Items = append(out.Items, it)
		}
	}
	return out, c.MedalPct
}
