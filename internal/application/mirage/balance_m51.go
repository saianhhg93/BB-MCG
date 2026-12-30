// M51 balance table of Ảo Cảnh Tầm Bảo. Sourced from the original NPC scripts 2072-2074 and the plan table: EXP and silver shares, what the
// leader finds (3-1446 half of the time, a key of 3-1447..1449 always), what the chests hold (2-1455..1458) and the prize bags. Server
// choices, tune them here only: strength and number of the monsters, which floors they live on, how many chests of which kind, the falls.
package mirage

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domain "mcgame-server/internal/domain/mirage"
)

const (
	charmPlan = "3-1446"
	charmPct  = 50

	fallPct       = 10
	respawnAfter  = time.Minute
	CharmDuration = 15 * time.Minute
	LureGuard     = time.Minute

	rareRate    = 0.1
	maxMonsters = 10
	maxChests   = 5
)

type tier struct {
	upTo      int
	npcID     int
	creatures []int
	scale     dungeonrun.StatScale
	expPct    int64
	silverPct int64
	keyPlan   string
	chests    [domain.ChestKinds]int
}

var tiers = []tier{
	{upTo: 6, npcID: domain.ImpNPC, creatures: []int{1780, 1781, 1782, 1783}, scale: dungeonrun.StatScale{HP: 3, Atk: 6, Def: 7}, expPct: 100, silverPct: 50, keyPlan: "3-1447", chests: [4]int{60, 30, 9, 1}},
	{upTo: 13, npcID: domain.GuardNPC, creatures: []int{1784, 1785, 1786, 1787, 1788}, scale: dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8}, expPct: 200, silverPct: 100, keyPlan: "3-1448", chests: [4]int{35, 40, 20, 5}},
	{upTo: domain.Floors, npcID: domain.EliteNPC, creatures: []int{1789, 1790, 1791, 1792, 1793}, scale: dungeonrun.StatScale{HP: 5, Atk: 8, Def: 8}, expPct: 300, silverPct: 150, keyPlan: "3-1449", chests: [4]int{15, 35, 35, 15}},
}

var chestPlans = [domain.ChestKinds]string{"2-1458", "2-1457", "2-1456", "2-1455"}

func tierOf(floor int) tier {
	for _, t := range tiers {
		if floor <= t.upTo {
			return t
		}
	}
	return tiers[len(tiers)-1]
}

func tierOfNPC(npcID int) tier {
	for _, t := range tiers {
		if t.npcID == npcID {
			return t
		}
	}
	return tiers[0]
}
