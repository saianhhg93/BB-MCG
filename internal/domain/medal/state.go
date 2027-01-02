// Medal (Ấn Chương) domain state model, wire encoding, and slot classification helpers.
package medal

import (
	"strconv"

	"mcgame-server/internal/gamedata/models"
)

const (
	ExpStateKey       = "exp"
	BagStateKey       = "bag"
	PetBuffStateKey   = "petBuff"
	CharBuffStateKey  = "charBuff"
	CheckFlagStateKey = "checkFlag"

	BagMaxID      = 600
	BagDisplayCap = 320

	PetBaseSlot     = 1000
	PetEquipMin     = 1001
	PetEquipMax     = 1005
	PetEngraveSlot  = 1006
	CharBaseSlot    = 2000
	CharEquipMin    = 2001
	CharEquipMax    = 2005
	CharEngraveSlot = 2006

	MoveTypeChar = 1
	MoveTypePet  = 2
)

type BagEntry struct {
	I int
	T int
	N int
}

type State struct {
	Exp       int
	Bag       map[int]BagEntry
	PetBuffT  int
	CharBuffT int
	CheckFlag bool
}

func DefaultState() *State {
	return &State{Bag: map[int]BagEntry{}}
}

func IsPetEquipSlot(sid int) bool  { return sid >= PetEquipMin && sid <= PetEquipMax }
func IsCharEquipSlot(sid int) bool { return sid >= CharEquipMin && sid <= CharEquipMax }
func IsEquipSlot(sid int) bool     { return IsPetEquipSlot(sid) || IsCharEquipSlot(sid) }
func IsEngraveSlot(sid int) bool   { return sid == PetEngraveSlot || sid == CharEngraveSlot }
func IsInventorySlot(sid int) bool { return sid >= 1 && sid <= BagMaxID }

func IsEquippableMedal(tpl *models.MedalTemplate) bool {
	return tpl != nil && IsEquipSlot(int(tpl.Sid))
}

func IsEngraveMedal(tpl *models.MedalTemplate) bool {
	return tpl != nil && IsEngraveSlot(int(tpl.Sid)) && tpl.JoinTid != ""
}

func StateFromMap(raw map[string]interface{}) *State {
	state := DefaultState()
	if len(raw) == 0 {
		return state
	}
	if v, ok := intFrom(raw[ExpStateKey]); ok {
		state.Exp = v
	}
	if bag, ok := raw[BagStateKey].(map[string]interface{}); ok {
		for key, val := range bag {
			slot, err := strconv.Atoi(key)
			if err != nil {
				continue
			}
			entry, ok := bagEntryFrom(val)
			if !ok {
				continue
			}
			entry.I = slot
			state.Bag[slot] = entry
		}
	}
	state.PetBuffT = buffTFrom(raw[PetBuffStateKey])
	state.CharBuffT = buffTFrom(raw[CharBuffStateKey])
	if b, ok := raw[CheckFlagStateKey].(bool); ok {
		state.CheckFlag = b
	}
	return state
}

func bagEntryFrom(val interface{}) (BagEntry, bool) {
	m, ok := val.(map[string]interface{})
	if !ok {
		return BagEntry{}, false
	}
	entry := BagEntry{}
	if v, ok := intFrom(m["i"]); ok {
		entry.I = v
	}
	if v, ok := intFrom(m["t"]); ok {
		entry.T = v
	}
	if v, ok := intFrom(m["n"]); ok {
		entry.N = v
	}
	if entry.T <= 0 {
		return BagEntry{}, false
	}
	if entry.N <= 0 {
		if _, hasN := m["n"]; hasN {
			return BagEntry{}, false
		}
		entry.N = 1
	}
	return entry, true
}

func buffTFrom(val interface{}) int {
	m, ok := val.(map[string]interface{})
	if !ok {
		return 0
	}
	if v, ok := intFrom(m["t"]); ok {
		return v
	}
	return 0
}

func (s *State) BagToWire() map[string]interface{} {
	out := make(map[string]interface{}, len(s.Bag))
	for slot, entry := range s.Bag {
		out[strconv.Itoa(slot)] = EntryToWire(entry)
	}
	return out
}

func EntryToWire(entry BagEntry) map[string]interface{} {
	return map[string]interface{}{
		"i": entry.I,
		"t": entry.T,
		"n": entry.N,
	}
}

func (s *State) ToPersist() map[string]interface{} {
	return map[string]interface{}{
		ExpStateKey:       s.Exp,
		BagStateKey:       s.BagToWire(),
		PetBuffStateKey:   map[string]interface{}{"t": s.PetBuffT},
		CharBuffStateKey:  map[string]interface{}{"t": s.CharBuffT},
		CheckFlagStateKey: s.CheckFlag,
	}
}

func (s *State) InfoWire() map[string]interface{} {
	return map[string]interface{}{
		"medalExp": s.Exp,
		"medalBag": s.BagToWire(),
		"petBuff":  map[string]interface{}{"t": s.PetBuffT},
		"charBuff": map[string]interface{}{"t": s.CharBuffT},
	}
}

func (s *State) FirstFreeInventorySlot() int {
	for i := 1; i <= BagMaxID; i++ {
		if _, taken := s.Bag[i]; !taken {
			return i
		}
	}
	return 0
}

func (s *State) FindInventoryStackSlot(tid int) int {
	for i := 1; i <= BagMaxID; i++ {
		if entry, ok := s.Bag[i]; ok && entry.T == tid {
			return i
		}
	}
	return 0
}

func (s *State) PlaceInBag(tid, count int) (int, int, bool) {
	if tid <= 0 || count <= 0 {
		return 0, 0, false
	}
	if slot := s.FindInventoryStackSlot(tid); slot > 0 {
		entry := s.Bag[slot]
		entry.N += count
		s.Bag[slot] = entry
		return slot, entry.N, true
	}
	slot := s.FirstFreeInventorySlot()
	if slot == 0 {
		return 0, 0, false
	}
	entry := BagEntry{I: slot, T: tid, N: count}
	s.Bag[slot] = entry
	return slot, entry.N, true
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
