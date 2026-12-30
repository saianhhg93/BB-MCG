// Registration and static identifiers for Sào Huyệt Cương Thi (Vu Lan festival dungeon).
package zombielair

import "mcgame-server/internal/application/dungeonrun"

const (
	DungeonKey = "sao_huyet_cuong_thi"
	StageKey   = "dungeon_sao_huyet_cuong_thi"
	Name       = "Sào Huyệt Cương Thi"

	EntryNPCID             = 1633
	EntryMapOutside        = 9
	ShopID                 = 117
	ExitMapID              = dungeonrun.SafeReturnMapID
	MapFloor1              = 2010
	MapFloor2              = 2011
	MapFloor3              = 2012
	GuideFloor1NPC         = 1938
	GuideFloor2NPC         = 1939
	GuideFloor3NPC         = 1940
	ZombieSpawnNPC         = 1927
	WrongZombieTemplateNPC = 1928
	BossSpawnNPC           = 1942

	TicketItemID          = 3902
	TicketName            = "Giấy Chiêu Mộ Binh Đoàn Cương Thi"
	CoinItemID            = 3901
	Floor3GiftItemID      = 291
	BossGiftItemID        = 6741
	DailyTicketCounterKey = -5468

	MinLevel                = 50
	MaxFloor                = 3
	RequiredCorrectPerFloor = 5
	WrongPerFloor           = 5
	BossSummonCost          = 12
	BossSlot                = 950
)

var (
	FloorMaps = [MaxFloor + 1]int{0, MapFloor1, MapFloor2, MapFloor3}
	GuideNPCs = [MaxFloor + 1]int{0, GuideFloor1NPC, GuideFloor2NPC, GuideFloor3NPC}
)

func FloorOfMap(mapID int) int {
	for f := 1; f <= MaxFloor; f++ {
		if FloorMaps[f] == mapID {
			return f
		}
	}
	return 0
}

func FloorOfGuideNPC(npcID int) int {
	for f := 1; f <= MaxFloor; f++ {
		if GuideNPCs[f] == npcID {
			return f
		}
	}
	return 0
}

func IsGuideNPC(npcID int) bool {
	return FloorOfGuideNPC(npcID) > 0
}

func IsRawSpawnTemplate(npcID int) bool {
	return npcID == ZombieSpawnNPC || npcID == WrongZombieTemplateNPC || npcID == BossSpawnNPC
}

func ZombieSpawnID(runID int64, wave, slot int) int {
	w := wave
	if w < 0 {
		w = -w
	}
	return dungeonrun.SpawnBase(runID) + (w%90)*10 + slot + 1
}

func BossSpawnID(runID int64) int {
	return dungeonrun.SpawnBase(runID) + BossSlot
}

func Spec() dungeonrun.DungeonSpec {
	return dungeonrun.DungeonSpec{
		Key:               DungeonKey,
		Name:              Name,
		StageKey:          StageKey,
		Maps:              []int{MapFloor1, MapFloor2, MapFloor3},
		EntryMap:          MapFloor1,
		ExitMap:           ExitMapID,
		MinLevel:          MinLevel,
		MinPlayers:        1,
		Duration:          RunDuration,
		TicketID:          TicketItemID,
		TicketName:        TicketName,
		CheckTicketExpiry: true,
	}
}

func init() {
	dungeonrun.RegisterSpec(Spec())
}
