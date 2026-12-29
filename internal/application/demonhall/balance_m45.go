// M45 balance table of Chu Ma Điện. Sourced from the original NPC scripts: the EXP, silver and medal shares and the five minutes of
// respawn. Server choices, tune them here only: strength, formations, number and place of the monsters, loot 883/884, the chest, ambushes.
package demonhall

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domain "mcgame-server/internal/domain/demonhall"
)

const (
	medalID         = 56
	medalAboveLevel = 144
	chestCount      = 25
	chestExpPct     = 300
	chestSilverPct  = 100
	firstFormula    = 3162
	formulaCount    = 16

	AmbushEvery = 30 * time.Second
	AmbushPct   = 25
)

type foe struct {
	lead      int
	followers []int
	scale     dungeonrun.StatScale
	expPct    int64
	silverPct int64
	medalPct  int
	loot      []loot
}

type loot struct {
	itemID int
	count  int
	weight int
	rare   bool
}

var foes = map[int]foe{
	domain.EliteNPC: {lead: 1240, followers: []int{1241, 1241}, scale: dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8}, expPct: 120, silverPct: 40},
	domain.GuardNPC: {lead: 1242, followers: []int{1250, 1250}, scale: dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8}, expPct: 120, silverPct: 40},
	domain.WarNPC:   {lead: 1243, followers: []int{1251, 1251}, scale: dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8}, expPct: 120, silverPct: 40},
	domain.LeaderNPC: {lead: 1244, followers: []int{1241, 1250, 1251, 1241}, scale: dungeonrun.StatScale{HP: 6, Atk: 8, Def: 8}, expPct: 400, silverPct: 150,
		medalPct: 35, loot: leaderLoot},
	domain.KingNPC: {lead: 1245, followers: []int{1246, 1247, 1248, 1249}, scale: dungeonrun.StatScale{HP: 10, Atk: 10, Def: 9}, expPct: 1200, silverPct: 400,
		medalPct: 100, loot: kingLoot},
}

var leaderLoot = []loot{{1661, 1, 50, false}, {3245, 1, 30, false}, {2843, 1, 20, false}}

var kingLoot = []loot{{1661, 2, 40, false}, {3427, 1, 30, false}, {2843, 2, 20, false}, {1662, 1, 10, true}}

var chestLoot = []loot{
	{1662, 1, 25, false}, {firstFormula, 1, 24, false}, {2843, 3, 20, false}, {2937, 1, 15, false}, {3428, 1, 10, true}, {3859, 1, 5, true}, {5032, 1, 1, true},
}

type post struct {
	npcID    int
	x, y     int
	from, to time.Duration
}

var posts = []post{
	{domain.EliteNPC, 380, 420, domain.MobsAfter, domain.HallSpan}, {domain.EliteNPC, 520, 380, domain.MobsAfter, domain.HallSpan}, {domain.EliteNPC, 990, 480, domain.MobsAfter, domain.HallSpan},
	{domain.GuardNPC, 440, 490, domain.MobsAfter, domain.HallSpan}, {domain.GuardNPC, 850, 420, domain.MobsAfter, domain.HallSpan}, {domain.GuardNPC, 1030, 290, domain.MobsAfter, domain.HallSpan},
	{domain.WarNPC, 590, 540, domain.MobsAfter, domain.HallSpan}, {domain.WarNPC, 910, 380, domain.MobsAfter, domain.HallSpan}, {domain.WarNPC, 1120, 410, domain.MobsAfter, domain.HallSpan},
	{domain.LeaderNPC, 270, 570, domain.LeadersAfter, domain.KingAfter}, {domain.LeaderNPC, 970, 700, domain.LeadersAfter, domain.KingAfter}, {domain.LeaderNPC, 1170, 520, domain.LeadersAfter, domain.KingAfter},
	{domain.LeaderNPC, 370, 590, domain.KingAfter, domain.HallSpan}, {domain.LeaderNPC, 860, 720, domain.KingAfter, domain.HallSpan}, {domain.LeaderNPC, 1100, 610, domain.KingAfter, domain.HallSpan},
	{domain.KingNPC, 640, 680, domain.KingAfter, domain.HallSpan},
}

var chestSpots = [chestCount][2]int{
	{720, 490}, {870, 480}, {990, 480}, {850, 420}, {910, 380}, {730, 410}, {700, 340}, {590, 430}, {520, 380}, {550, 500}, {440, 490}, {590, 540}, {520, 590},
	{740, 580}, {730, 650}, {740, 730}, {640, 680}, {550, 770}, {490, 690}, {350, 680}, {370, 590}, {270, 570}, {270, 470}, {380, 420}, {310, 340},
}
