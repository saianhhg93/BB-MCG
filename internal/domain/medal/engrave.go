// Pure medal (Ấn Chương) engrave computation, legacy state normalization, and active stat slot projection.
package medal

import (
	"fmt"

	"mcgame-server/internal/gamedata/models"
)

type Lookup interface {
	GetMedal(id int) *models.MedalTemplate
	FindMedalByJoin(joinTid string, sid, level int) *models.MedalTemplate
}

var allEquipSlots = [10]int{
	PetEquipMin, PetEquipMin + 1, PetEquipMin + 2, PetEquipMin + 3, PetEquipMax,
	CharEquipMin, CharEquipMin + 1, CharEquipMin + 2, CharEquipMin + 3, CharEquipMax,
}

func ComputeEngrave(bag map[int]BagEntry, baseSlot int, lookup Lookup) int {
	if len(bag) == 0 || lookup == nil {
		return 0
	}
	var basics [5]int
	minLevel := -1
	for i := 0; i < 5; i++ {
		slot := baseSlot + i + 1
		entry, ok := bag[slot]
		if !ok || entry.T <= 0 || entry.N <= 0 {
			return 0
		}
		tpl := lookup.GetMedal(entry.T)
		if tpl == nil || int(tpl.Sid) != slot {
			return 0
		}
		basic := int(tpl.BasicTid)
		if basic <= 0 {
			return 0
		}
		lv := int(tpl.Level)
		if minLevel < 0 || lv < minLevel {
			minLevel = lv
		}
		basics[i] = basic
	}
	if minLevel <= 0 {
		return 0
	}
	joinKey := fmt.Sprintf("|%d|%d|%d|%d|%d|", basics[0], basics[1], basics[2], basics[3], basics[4])
	engrave := lookup.FindMedalByJoin(joinKey, baseSlot+6, minLevel)
	if engrave == nil {
		return 0
	}
	return int(engrave.ID)
}

func NormalizeState(state *State, lookup Lookup) bool {
	if state == nil {
		return false
	}
	if state.Bag == nil {
		state.Bag = map[int]BagEntry{}
	}
	changed := false
	for _, slot := range allEquipSlots {
		entry, ok := state.Bag[slot]
		if !ok {
			continue
		}
		if entry.T <= 0 || entry.N <= 0 {
			delete(state.Bag, slot)
			changed = true
			continue
		}
		if lookup != nil {
			tpl := lookup.GetMedal(entry.T)
			if tpl == nil || int(tpl.Sid) != slot {
				if _, _, placed := state.PlaceInBag(entry.T, entry.N); placed {
					delete(state.Bag, slot)
					changed = true
				}
				continue
			}
		}
		if entry.N > 1 {
			excess := entry.N - 1
			if _, _, placed := state.PlaceInBag(entry.T, excess); placed {
				entry.N = 1
				entry.I = slot
				state.Bag[slot] = entry
				changed = true
			}
		}
	}

	petPreserved := false
	if lookup != nil && state.PetBuffT > 0 && IsEquippableMedal(lookup.GetMedal(state.PetBuffT)) {
		if _, _, placed := state.PlaceInBag(state.PetBuffT, 1); placed {
			state.PetBuffT = 0
			changed = true
		} else {
			petPreserved = true
		}
	}
	if !petPreserved {
		computedPet := ComputeEngrave(state.Bag, PetBaseSlot, lookup)
		if state.PetBuffT != computedPet {
			state.PetBuffT = computedPet
			changed = true
		}
	}

	charPreserved := false
	if lookup != nil && state.CharBuffT > 0 && IsEquippableMedal(lookup.GetMedal(state.CharBuffT)) {
		if _, _, placed := state.PlaceInBag(state.CharBuffT, 1); placed {
			state.CharBuffT = 0
			changed = true
		} else {
			charPreserved = true
		}
	}
	if !charPreserved {
		computedChar := ComputeEngrave(state.Bag, CharBaseSlot, lookup)
		if state.CharBuffT != computedChar {
			state.CharBuffT = computedChar
			changed = true
		}
	}

	return changed
}

func ActiveEquippedMedalIDs(raw map[string]interface{}, baseSlot int, lookup Lookup) []int {
	if len(raw) == 0 || lookup == nil {
		return nil
	}
	state := StateFromMap(raw)
	ids := make([]int, 0, 6)
	for i := 1; i <= 5; i++ {
		slot := baseSlot + i
		entry, ok := state.Bag[slot]
		if !ok || entry.T <= 0 || entry.N <= 0 {
			continue
		}
		tpl := lookup.GetMedal(entry.T)
		if tpl == nil || int(tpl.Sid) != slot {
			continue
		}
		ids = append(ids, entry.T)
	}
	if engraveID := ComputeEngrave(state.Bag, baseSlot, lookup); engraveID > 0 {
		ids = append(ids, engraveID)
	}
	return ids
}
