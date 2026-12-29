// Mật Đạo Phản Kích Chiến declaration: 3 floors, 21:00-22:00 ICT window, 20 gold fee, 1 entry/day via NPC 61, enemy scaling and map exp_multi.
package dungeonrun

import "time"

const (
	MatDaoKey            = "mat_dao"
	StageKeyMatDao       = "dungeon_mat_dao"
	MatDaoEntryNPCID     = 61
	MatDaoFloor3GateNPC  = 1119
	MatDaoExitNPCID      = 300
	MatDaoFloor1MapID    = 140106
	MatDaoFloor2MapID    = 140105
	MatDaoFloor3MapID    = 140104
	MatDaoExitMapID      = 15
	MatDaoMinLevel       = 30
	MatDaoEntryGold      = 20
	MatDaoOpenHourICT    = 21
	MatDaoCloseHourICT   = 22
	MatDaoDailyLimit     = 1
	MatDaoDailyKey       = -140106
	MatDaoDuration       = 60 * time.Minute
	MatDaoScroll1HItemID = 128
	MatDaoScroll4HItemID = 2137
	MatDaoScrollMinLevel = 10
	MatDaoScroll4HDur    = 240 * time.Minute
)

func init() {
	RegisterSpec(DungeonSpec{
		Key:                  MatDaoKey,
		Name:                 "Mật Đạo",
		StageKey:             StageKeyMatDao,
		Maps:                 []int{MatDaoFloor1MapID, MatDaoFloor2MapID, MatDaoFloor3MapID},
		EntryMap:             MatDaoFloor1MapID,
		ExitMap:              MatDaoExitMapID,
		MinLevel:             MatDaoMinLevel,
		MinPlayers:           1,
		Duration:             MatDaoDuration,
		EntryGold:            MatDaoEntryGold,
		OpenHourICT:          MatDaoOpenHourICT,
		CloseHourICT:         MatDaoCloseHourICT,
		DailyEntryLimit:      MatDaoDailyLimit,
		DailyEntryCounterKey: MatDaoDailyKey,
		ScaleEnemyToMaxLevel: true,
		UseMapExpMulti:       true,
		Gates: map[int]GateRule{
			MatDaoFloor3GateNPC: {GateID: MatDaoFloor3GateNPC, MapID: MatDaoFloor2MapID, ToMap: MatDaoFloor3MapID},
		},
	})
}
