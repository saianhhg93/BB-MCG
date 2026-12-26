// Reads the guarding fairy out of the persisted roster {"fairy": {"<id>": {...}}}: what it gives to its owner.
// The attribute names are the client's: ste Lực, agi Xảo, sta Nhẫn, inte Trí, ener Thần.
package fairy

import (
	"sort"
	"strconv"
)

const (
	StateRest  = 0
	StateGuard = 1

	rosterKey = "fairy"
)

type Attributes struct {
	Strength     int
	Agility      int
	Stamina      int
	Intelligence int
	Spirit       int
}

type Guard struct {
	ID         int64
	Attributes Attributes
	SkillIDs   []int
}

func GuardOf(state map[string]interface{}) *Guard {
	roster, ok := state[rosterKey].(map[string]interface{})
	if !ok {
		roster = state
	}
	var chosen map[string]interface{}
	var chosenID int64
	for key, raw := range roster {
		id, err := strconv.ParseInt(key, 10, 64)
		entry, ok := raw.(map[string]interface{})
		if err != nil || !ok || int(number(entry["state"])) != StateGuard {
			continue
		}
		if chosen == nil || id < chosenID {
			chosen, chosenID = entry, id
		}
	}
	if chosen == nil {
		return nil
	}
	exp := NormalizeExp(int64(number(chosen["exp"])))
	growExp := NormalizeGrowExp(int64(number(chosen["gexp"])))
	satiety := NormalizeSatiety(int(number(chosen["doh"])))
	bonus := func(name string) int {
		return AttributeBonus(number(chosen[name]), number(chosen[name+"G"]), exp, growExp, satiety)
	}
	guard := &Guard{ID: chosenID, Attributes: Attributes{
		Strength: bonus("ste"), Agility: bonus("agi"), Stamina: bonus("sta"), Intelligence: bonus("inte"), Spirit: bonus("ener"),
	}}
	if learned, ok := chosen["skillFlag"].(map[string]interface{}); ok {
		for _, raw := range learned {
			if id := int(number(raw)); id > 0 {
				guard.SkillIDs = append(guard.SkillIDs, id)
			}
		}
	}
	sort.Ints(guard.SkillIDs)
	return guard
}

func number(value interface{}) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int32:
		return float64(typed)
	case int64:
		return float64(typed)
	case string:
		parsed, err := strconv.ParseFloat(typed, 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		return 0
	}
}
