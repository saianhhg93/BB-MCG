// Không Gian Đa Chiều declaration: two floors, 60 minutes, ticket 2352 checked for expiry, no final boss or battles.
package dungeonrun

import "time"

const (
	KhongGianKey      = "khong_gian_da_chieu"
	StageKeyKhongGian = "dungeon_khong_gian_da_chieu"

	KhongGianEntryNPCID    = 1172
	KhongGianDownGateNPCID = 2199
	KhongGianUpGateNPCID   = 2200
	KhongGianExitNPCID     = 2201

	KhongGianFloor1MapID = 516
	KhongGianFloor2MapID = 577
	KhongGianExitMapID   = 55

	KhongGianMinLevel   = 50
	KhongGianTicketID   = 2352
	KhongGianTicketName = "Sách Không Gian Đa Chiều"
	KhongGianDuration   = 60 * time.Minute
)

func init() {
	RegisterSpec(DungeonSpec{
		Key:               KhongGianKey,
		Name:              "Không Gian Đa Chiều",
		StageKey:          StageKeyKhongGian,
		Maps:              []int{KhongGianFloor1MapID, KhongGianFloor2MapID},
		EntryMap:          KhongGianFloor1MapID,
		ExitMap:           KhongGianExitMapID,
		MinLevel:          KhongGianMinLevel,
		TicketID:          KhongGianTicketID,
		TicketName:        KhongGianTicketName,
		CheckTicketExpiry: true,
		MinPlayers:        1,
		Duration:          KhongGianDuration,
		Gates: map[int]GateRule{
			KhongGianDownGateNPCID: {GateID: KhongGianDownGateNPCID, MapID: KhongGianFloor1MapID, ToMap: KhongGianFloor2MapID},
			KhongGianUpGateNPCID:   {GateID: KhongGianUpGateNPCID, MapID: KhongGianFloor2MapID, ToMap: KhongGianFloor1MapID},
		},
	})
}
