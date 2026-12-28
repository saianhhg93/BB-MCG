// Registration of Sunken City as a dungeon run whose members may step out and rejoin, and the fixed numbers of the client.
package sunken

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	DungeonKey = "thanh_pho_chim"
	StageKey   = "dungeon_thanh_pho_chim"

	FirstMapID = 621
	LastMapID  = 645
	BossMapID  = 628
	PortMapID  = 67

	MinLevel     = 50
	TeamMin      = 3
	TeamMax      = 5
	LivesPerRun  = 5
	RunMinutes   = 120
	PerfectBeans = 100

	RankLimit     = 20
	TopGiftItemID = 4753

	TitleDiver     = 540
	TitleConqueror = 541
	TitleChampion  = 542

	BattleCardType = 41
)

var StageBeans = [StageCount]int{20, 30, 50, 100, 200}

type giftTier struct {
	From, To, Count int
}

var giftTiers = []giftTier{{1, 1, 3}, {2, 5, 2}, {6, RankLimit, 1}}

func Spec() dungeonrun.DungeonSpec {
	maps := make([]int, 0, LastMapID-FirstMapID+1)
	for id := FirstMapID; id <= LastMapID; id++ {
		maps = append(maps, id)
	}
	return dungeonrun.DungeonSpec{
		Key:        DungeonKey,
		Name:       "Thành Phố Chìm Đắm",
		StageKey:   StageKey,
		Maps:       maps,
		ExitMap:    PortMapID,
		MinLevel:   MinLevel,
		MinPlayers: TeamMin,
		Duration:   RunMinutes * time.Minute,
		Rejoin:     true,
	}
}

func init() {
	dungeonrun.RegisterSpec(Spec())
}
