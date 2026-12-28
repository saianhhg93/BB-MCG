// Registration of the Ảo Ma Tháp tower as a one-player dungeon run, and the fixed numbers of the client and the guides.
package tower

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	DungeonKey = "ao_ma_thap"
	StageKey   = "dungeon_ao_ma_thap"
	Name       = "Ảo Ma Tháp"

	MapID     = 515
	ExitMapID = 38

	KeeperNPC      = 1135
	TransportNPC   = 1136
	firstGuardian  = 1137
	firstCreature  = 763
	guardianKinds  = 6
	guardianX      = 750
	guardianY      = 480
	MaxFloor       = 400
	MilestoneFloor = 252

	MinLevel        = 60
	TicketID        = 2246
	TicketName      = "Lệnh Bài Thông Tháp"
	MeritPerLevel   = 2
	RunMinutes      = 180
	ChallengeOffset = 50

	RankLimit = 10
)

func Spec() dungeonrun.DungeonSpec {
	return dungeonrun.DungeonSpec{
		Key:        DungeonKey,
		Name:       Name,
		StageKey:   StageKey,
		Maps:       []int{MapID},
		EntryMap:   MapID,
		ExitMap:    ExitMapID,
		MinLevel:   MinLevel,
		TicketID:   TicketID,
		TicketName: TicketName,
		MinPlayers: 1,
		Duration:   RunMinutes * time.Minute,
	}
}

func init() {
	dungeonrun.RegisterSpec(Spec())
}

func GuardianNPC(floor int) int {
	return firstGuardian + (floor-1)%guardianKinds
}

func GuardianCreature(floor int) int {
	return firstCreature + (floor-1)%guardianKinds
}
