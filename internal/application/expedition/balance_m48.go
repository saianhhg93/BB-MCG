// M48 balance table of Viễn Chinh Vô Ưu. Sourced from the original NPC scripts (npc 2022-2051): Điểm Anh Linh, EXP, item plans, talent
// stones, seal points and their chances; from the client: attempts, cooldown, prices, 3 and 1 battle points and the 90 points needed.
// Server choices, tune them here only: strength and number of the guards, and what the three awards after the event pay.
package expedition

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domain "mcgame-server/internal/domain/expedition"
)

const (
	DailyFights  = 20
	DailySpars   = 25
	Cooldown     = 10 * time.Minute
	FightGold    = 200
	CooldownGold = 10

	WinPoints       = 3
	LossPoints      = 1
	ScoreAwardFloor = 90

	firstAwardPve   = 10
	timeAwardPve    = 1
	timeAwardPer    = time.Hour
	scoreAwardPve   = 500
	scoreAwardItem  = directionItem
	scoreAwardCount = 1

	directionItem = 4181
	heroMedal     = 4179
)

type stone struct {
	page, level int
}

type prize struct {
	pve      int
	expPct   int64
	plan     string
	planPct  int
	seal     int
	stonePct int
	stones   []stone
	direct   int
	medal    bool
}

type force struct {
	scale dungeonrun.StatScale
	size  int
}

var fortForces = [domain.Kinds + 1]force{
	{},
	{dungeonrun.StatScale{HP: 2, Atk: 5, Def: 6}, 3},
	{dungeonrun.StatScale{HP: 2, Atk: 5, Def: 6}, 4},
	{dungeonrun.StatScale{HP: 3, Atk: 6, Def: 7}, 4},
	{dungeonrun.StatScale{HP: 3, Atk: 6, Def: 7}, 5},
	{dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8}, 5},
}

const colourStepPct = 10

var bossForces = [domain.Kinds + 1]force{
	{},
	{dungeonrun.StatScale{HP: 7, Atk: 8, Def: 8}, 5},
	{dungeonrun.StatScale{HP: 8, Atk: 8, Def: 8}, 5},
	{dungeonrun.StatScale{HP: 9, Atk: 9, Def: 9}, 5},
	{dungeonrun.StatScale{HP: 10, Atk: 10, Def: 9}, 5},
	{dungeonrun.StatScale{HP: 12, Atk: 11, Def: 10}, 5},
}

var bossLevels = [domain.Kinds + 1]int{0, 70, 90, 110, 130, 150}

var plans = [domain.Kinds + 1]string{"", "3-1402", "3-1403", "3-1404", "3-1405", "3-1406"}

var fortPve = [domain.Kinds + 1][domain.Colours]int{{}, {10, 12, 15, 18, 20}, {15, 18, 20, 23, 30}, {18, 23, 28, 30, 40}, {25, 30, 35, 45, 60}, {40, 50, 60, 80, 110}}

var fortExpPct = [domain.Kinds + 1][domain.Colours]int64{{}, {30, 50, 80, 100, 120}, {50, 80, 100, 120, 150}, {80, 100, 120, 150, 180}, {100, 120, 150, 180, 200}, {120, 150, 180, 200, 220}}

var fortPlanPct = [domain.Kinds + 1]int{0, 1, 2, 3, 4, 5}

var fortSeal = [domain.Kinds + 1]int{0, 20, 30, 40, 45, 50}

var bossPrizes = [domain.Kinds + 1]prize{
	{},
	{pve: 150, expPct: 500, seal: 30, direct: 1, stones: hundred(stone{1, 1}, 100)},
	{pve: 325, expPct: 1000, seal: 40, direct: 2, stones: hundred(stone{2, 1}, 5, stone{1, 2})},
	{pve: 450, expPct: 1500, seal: 50, direct: 3, stones: hundred(stone{3, 1}, 5, stone{2, 2})},
	{pve: 650, expPct: 2000, seal: 60, direct: 4, stones: hundred(stone{4, 1}, 5, stone{3, 2})},
	{pve: 900, expPct: 2500, seal: 70, direct: 4, medal: true, stones: append(hundred(stone{4, 1}, 4, stone{4, 2})[:99:99], stone{4, 3})},
}

func hundred(first stone, share int, rest ...stone) []stone {
	out := make([]stone, 100)
	for i := range out {
		out[i] = first
		if i >= share {
			out[i] = rest[0]
		}
	}
	return out
}

func prizeOf(area, fort int) prize {
	kind := domain.Kind(area)
	if fort == domain.BossFort {
		p := bossPrizes[kind]
		p.plan, p.planPct, p.stonePct = plans[kind], 100, 100
		return p
	}
	colour := domain.Colour(area, fort)
	p := prize{pve: fortPve[kind][colour-1], expPct: fortExpPct[kind][colour-1], plan: plans[kind], planPct: fortPlanPct[kind], seal: fortSeal[kind], stonePct: 15}
	if kind >= 4 || kind == 3 && colour == domain.Colours {
		p.stonePct = 10
	}
	level := 1
	if kind > 1 && colour >= 4 {
		level = 2
	}
	p.stones = []stone{{max(1, kind-1), level}}
	return p
}

func creaturesOf(area, fort int) []int {
	kind := domain.Kind(area)
	first, kinds := 1491+(kind-1)*5, [domain.Kinds + 1]int{0, 4, 2, 4, 4, 4}[kind]
	size := bossForces[kind].size
	if fort != domain.BossFort {
		first, kinds = 1516+((kind-1)*domain.Colours+domain.Colour(area, fort)-1)*5, [domain.Kinds + 1]int{0, 2, 2, 3, 3, 4}[kind]
		size = fortForces[kind].size
	}
	out := make([]int, size)
	for i := range out {
		out[i] = first + min(i, kinds-1)
	}
	return out
}
