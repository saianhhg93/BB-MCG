// Dungeon run static specification registry shared across classic and scripted instances.
// A dungeon declares its gates, battles, NPC actions, quests and final reward; handlers only read these declarations.
package dungeonrun

import (
	"sort"
	"time"

	"mcgame-server/pkg/gametime"
)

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
	Key                  string
	Name                 string
	StageKey             string
	Maps                 []int
	EntryMap             int
	ExitMap              int
	MinLevel             int
	TicketID             int
	TicketName           string
	CheckTicketExpiry    bool
	MinPlayers           int
	Duration             time.Duration
	EntryGold            int64
	OpenHourICT          int
	CloseHourICT         int
	DailyEntryLimit      int
	DailyEntryCounterKey int
	ScaleEnemyToMaxLevel bool
	UseMapExpMulti       bool

	QuestIDs    []int
	Gates       map[int]GateRule
	Battles     map[int]BattleRule
	Actions     map[int]ActionRule
	HiddenUntil map[int]RevealRule
	Final       *FinalReward

	EnemyLevel   int
	Spawns       []SpawnRule
	Timed        *TimedGroup
	Hunts        []HuntRule
	QuestNeeds   map[int]QuestNeed
	Difficulties []Difficulty
	Rejoin       bool
	FixedLeader  bool
	DailyTask    string
	EntryBuffID  int
	EntryBuffFor time.Duration
}

var (
	specRegistry  = map[string]DungeonSpec{}
	mapToSpec     = map[int]string{}
	stageToSpec   = map[string]string{}
	questToSpec   = map[int]string{}
	battleToSpec  = map[int]string{}
	npcGateToSpec = map[int]string{}
	actionToSpec  = map[int]string{}
)

func RegisterSpec(spec DungeonSpec) {
	if spec.Key == "" {
		return
	}
	specRegistry[spec.Key] = spec
	if spec.StageKey != "" {
		stageToSpec[spec.StageKey] = spec.Key
	}
	for _, m := range spec.Maps {
		mapToSpec[m] = spec.Key
	}
	for _, q := range spec.QuestIDs {
		questToSpec[q] = spec.Key
	}
	for npcID := range spec.Battles {
		battleToSpec[npcID] = spec.Key
	}
	for gateID, rule := range spec.Gates {
		if rule.ToMap > 0 {
			npcGateToSpec[gateID] = spec.Key
		}
	}
	registerSpawns(spec)
	for npcID := range spec.Actions {
		actionToSpec[npcID] = spec.Key
	}
}

func SpecByKey(key string) (DungeonSpec, bool) {
	s, ok := specRegistry[key]
	return s, ok
}

func AllSpecs() []DungeonSpec {
	out := make([]DungeonSpec, 0, len(specRegistry))
	for _, s := range specRegistry {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func SpecByMap(mapID int) (DungeonSpec, bool) {
	return SpecByKey(mapToSpec[mapID])
}

func SpecByStageKey(stageKey string) (DungeonSpec, bool) {
	return SpecByKey(stageToSpec[stageKey])
}

func SpecByQuest(questID int) (DungeonSpec, bool) {
	return SpecByKey(questToSpec[questID])
}

func BattleByNPC(npcID int) (DungeonSpec, BattleRule, bool) {
	spec, ok := SpecByKey(battleToSpec[npcID])
	if !ok {
		return DungeonSpec{}, BattleRule{}, false
	}
	return spec, spec.Battles[npcID], true
}

func GateByNPC(npcID int) (DungeonSpec, GateRule, bool) {
	spec, ok := SpecByKey(npcGateToSpec[npcID])
	if !ok {
		return DungeonSpec{}, GateRule{}, false
	}
	return spec, spec.Gates[npcID], true
}

func ActionByNPC(npcID int) (DungeonSpec, ActionRule, bool) {
	spec, ok := SpecByKey(actionToSpec[npcID])
	if !ok {
		return DungeonSpec{}, ActionRule{}, false
	}
	return spec, spec.Actions[npcID], true
}

func IsDungeonMap(mapID int) bool {
	_, ok := mapToSpec[mapID]
	return ok
}

func IsMapExpMultiEnabled(mapID int) bool {
	spec, ok := SpecByMap(mapID)
	return ok && spec.UseMapExpMulti
}

func (s DungeonSpec) HasMap(mapID int) bool {
	for _, m := range s.Maps {
		if m == mapID {
			return true
		}
	}
	return false
}

func (s DungeonSpec) IsOpenAt(now time.Time) bool {
	if s.OpenHourICT == 0 && s.CloseHourICT == 0 {
		return true
	}
	h := gametime.InICT(now).Hour()
	return h >= s.OpenHourICT && h < s.CloseHourICT
}

func (s DungeonSpec) DailyCounterKey() int {
	if s.DailyEntryCounterKey != 0 {
		return s.DailyEntryCounterKey
	}
	return -s.EntryMap
}
