// Dungeon run static specification registry shared across classic and scripted instances.
package dungeonrun

import "time"

const (
	DesertTreasureKey        = "kho_bau_dai_mac"
	StageKeyDesertTreasure   = "dungeon_kho_bau_dai_mac"
	DesertTreasureMinPlayers = 1
	DesertTreasureDuration   = 180 * time.Minute
	DesertTreasureEntryMap   = 500
	DesertTreasureExitMap    = 14
	SafeReturnMapID          = 9
	DesertTreasureMinLevel   = 60
	DesertTreasureTicketID   = 293
	DesertTreasureTicketName = "Nghi Thức Thạch Bản"
)

type DungeonSpec struct {
	Key        string
	Name       string
	StageKey   string
	Maps       []int
	EntryMap   int
	ExitMap    int
	MinLevel   int
	TicketID   int
	TicketName string
	MinPlayers int
	Duration   time.Duration
}

var specRegistry = map[string]DungeonSpec{}
var mapToSpec = map[int]string{}

func init() {
	RegisterSpec(DungeonSpec{
		Key:        DesertTreasureKey,
		Name:       "Kho Báu Đại Mạc",
		StageKey:   StageKeyDesertTreasure,
		Maps:       []int{500, 501, 502, 503, 504},
		EntryMap:   DesertTreasureEntryMap,
		ExitMap:    DesertTreasureExitMap,
		MinLevel:   DesertTreasureMinLevel,
		TicketID:   DesertTreasureTicketID,
		TicketName: DesertTreasureTicketName,
		MinPlayers: DesertTreasureMinPlayers,
		Duration:   DesertTreasureDuration,
	})
}

func RegisterSpec(spec DungeonSpec) {
	if spec.Key == "" {
		return
	}
	specRegistry[spec.Key] = spec
	for _, m := range spec.Maps {
		mapToSpec[m] = spec.Key
	}
}

func SpecByKey(key string) (DungeonSpec, bool) {
	s, ok := specRegistry[key]
	return s, ok
}

func SpecByMap(mapID int) (DungeonSpec, bool) {
	key, ok := mapToSpec[mapID]
	if !ok {
		return DungeonSpec{}, false
	}
	return SpecByKey(key)
}

func IsDungeonMap(mapID int) bool {
	_, ok := mapToSpec[mapID]
	return ok
}

func (s DungeonSpec) HasMap(mapID int) bool {
	for _, m := range s.Maps {
		if m == mapID {
			return true
		}
	}
	return false
}
