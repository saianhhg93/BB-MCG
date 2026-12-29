// Không Gian Ma Chiến (map 47): one floor of random monsters for 60 minutes. Mysterious Monsters (creature 591) drop the four parts of
// Dê Con here and nowhere else. Two doors lead in: 1094 against a fee, and 242, free, after the boss Ma Chiến has fallen.
package dungeonrun

import domainbuff "mcgame-server/internal/domain/buff"

const (
	WarSpaceKey      = "khong_gian_ma_chien"
	StageKeyWarSpace = "dungeon_khong_gian_ma_chien"
	WarSpaceName     = "Không Gian Ma Chiến"

	WarSpaceMapID      = 47
	WarSpaceExitMapID  = 30
	WarSpacePaidNPCID  = 1094
	WarSpaceGateNPCID  = 242
	WarSpaceThinAirID  = domainbuff.ThinAirBuffID
	WarSpaceMonsterCID = 591
)

var WarSpacePartIDs = [...]int{1879, 1880, 1881, 1882}

func init() {
	RegisterSpec(warSpaceSpec())
}

func warSpaceSpec() DungeonSpec {
	return DungeonSpec{
		Key:          WarSpaceKey,
		Name:         WarSpaceName,
		StageKey:     StageKeyWarSpace,
		Maps:         []int{WarSpaceMapID},
		EntryMap:     WarSpaceMapID,
		ExitMap:      WarSpaceExitMapID,
		MinLevel:     WarSpacePaidLevel,
		EntryGold:    WarSpacePaidGold,
		MinPlayers:   1,
		Duration:     WarSpaceStay,
		EntryBuffID:  WarSpaceThinAirID,
		EntryBuffFor: WarSpaceThinAirFor,
	}
}

func WarSpaceFreeEntry() DungeonSpec {
	spec := warSpaceSpec()
	spec.MinLevel, spec.EntryGold = WarSpaceFreeLevel, 0
	return spec
}

func WarSpaceLootRate(mapID, creatureID, itemID, rate int) int {
	if mapID != WarSpaceMapID || creatureID != WarSpaceMonsterCID {
		return rate
	}
	for _, id := range WarSpacePartIDs {
		if id == itemID {
			return WarSpacePartRate
		}
	}
	return rate
}
