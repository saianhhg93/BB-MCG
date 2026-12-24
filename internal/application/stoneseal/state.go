// Open-sourced by BaoLT

// Stone Seal (Ấn Thạch DURRAS) persisted state model + client cost tables.
//
// State persists under character_feature_states feature_key='stone_seal' as
// {"stone": { "<equipSid 1-12>": {"lvl":<int 1-5>, "data": {"s1".."s10": <int>}, "bind": {"s1":true}}}}.
//
// Hole values as both clients read them (StoneSealPanel.charFlag, H5 isBored: value > -1):
//   absent key    -> locked hole
//   EmptyHole (0) -> bored hole without a stone
//   > 0           -> item template id of the seal stone in the hole
// Before FIX_51 the server stored -1 for a bored empty hole, which both clients draw as locked. NormalizeStoneMap turns
// those values into 0 and a missing level into 1 whenever a state is read, so holes already paid for open at once.
//
// Cost tables are copied from StoneSealBoreCanvas.as. The bore cost and the diamond colour are indexed by the number
// of bored holes, the level cost by the current level (the client starts at level 1).
package stoneseal

import (
	"strconv"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

const (
	MinEquipSid  = 1
	MaxEquipSid  = 12
	MinSealIndex = 1
	MaxSealIndex = 10
	MaxSealLevel = 5
	MinSealLevel = domainfeature.StoneSealMinLevel
	EmptyHole    = domainfeature.StoneSealEmptyHole

	boreDiamondTemplate = 16

	stoneStateKey = "stone"

	PayModeGold     = 1
	PayModeBoreDust = 2
	PayModeSuccDust = 3
)

var (
	boreDustCost     = []int{50, 60, 77, 102, 136, 180, 234, 299, 375, 463}
	boreGoldCost     = []int{71, 86, 110, 146, 195, 258, 335, 428, 537, 663}
	boreDiamondColor = []int{0, 0, 1, 1, 2, 2, 3, 3, 4, 4}
	succinctDustCost = []int{110, 110, 275, 529, 582}
	succinctGoldCost = []int{157, 157, 390, 751, 826}
)

func costAt(table []int, idx int) int {
	if len(table) == 0 {
		return 0
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(table) {
		idx = len(table) - 1
	}
	return table[idx]
}

type StoneEntry struct {
	Lvl   int
	Data  map[int]int
	Bound map[int]bool
}

func newStoneEntry() *StoneEntry {
	return &StoneEntry{Lvl: MinSealLevel, Data: map[int]int{}, Bound: map[int]bool{}}
}

func (e *StoneEntry) put(sealIndex, templateID int, bound bool) {
	e.Data[sealIndex] = templateID
	delete(e.Bound, sealIndex)
	if bound {
		e.Bound[sealIndex] = true
	}
}

type State struct {
	Slots map[int]*StoneEntry
}

func defaultState() *State {
	return &State{Slots: map[int]*StoneEntry{}}
}

func (s *State) entry(sid int) *StoneEntry {
	if e, ok := s.Slots[sid]; ok && e != nil {
		return e
	}
	e := newStoneEntry()
	s.Slots[sid] = e
	return e
}

func stateFromMap(raw map[string]interface{}) *State {
	state := defaultState()
	if len(raw) == 0 {
		return state
	}
	stoneRaw, ok := raw[stoneStateKey].(map[string]interface{})
	if !ok {
		return state
	}
	for sidKey, entryRaw := range domainfeature.NormalizeStoneMap(stoneRaw) {
		sid, err := strconv.Atoi(sidKey)
		if err != nil {
			continue
		}
		entryMap, ok := entryRaw.(map[string]interface{})
		if !ok {
			continue
		}
		entry := newStoneEntry()
		if lvl, ok := intFrom(entryMap["lvl"]); ok {
			entry.Lvl = lvl
		}
		if dataRaw, ok := entryMap["data"].(map[string]interface{}); ok {
			for holeKey, holeVal := range dataRaw {
				idx, ok := sealIndexFromKey(holeKey)
				if !ok {
					continue
				}
				if v, ok := intFrom(holeVal); ok {
					entry.Data[idx] = v
				}
			}
		}
		if bindRaw, ok := entryMap["bind"].(map[string]interface{}); ok {
			for holeKey, raw := range bindRaw {
				if idx, ok := sealIndexFromKey(holeKey); ok && raw == true {
					entry.Bound[idx] = true
				}
			}
		}
		state.Slots[sid] = entry
	}
	return state
}

func (s *State) toStone() map[string]interface{} {
	out := make(map[string]interface{}, len(s.Slots))
	for sid, entry := range s.Slots {
		if entry == nil {
			continue
		}
		data := make(map[string]interface{}, len(entry.Data))
		for idx, v := range entry.Data {
			data["s"+strconv.Itoa(idx)] = v
		}
		out[strconv.Itoa(sid)] = map[string]interface{}{
			"lvl":  entry.Lvl,
			"data": data,
		}
	}
	return out
}

func (s *State) toPersist() map[string]interface{} {
	stone := s.toStone()
	for sid, entry := range s.Slots {
		if entry == nil || len(entry.Bound) == 0 {
			continue
		}
		bind := make(map[string]interface{}, len(entry.Bound))
		for idx := range entry.Bound {
			bind["s"+strconv.Itoa(idx)] = true
		}
		stone[strconv.Itoa(sid)].(map[string]interface{})["bind"] = bind
	}
	return map[string]interface{}{stoneStateKey: stone}
}

func sealIndexFromKey(key string) (int, bool) {
	if len(key) < 2 || key[0] != 's' {
		return 0, false
	}
	idx, err := strconv.Atoi(key[1:])
	if err != nil || idx < MinSealIndex || idx > MaxSealIndex {
		return 0, false
	}
	return idx, true
}

func intFrom(v interface{}) (int, bool) {
	switch typed := v.(type) {
	case int:
		return typed, true
	case int32:
		return int(typed), true
	case int64:
		return int(typed), true
	case float32:
		return int(typed), true
	case float64:
		return int(typed), true
	case string:
		n, err := strconv.Atoi(typed)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}
