// Open-sourced by BaoLT

package star

import (
	"encoding/json"
	"strconv"
)

func StarFlagLoginJSON(state StarsState, warMap map[string]interface{}) string {
	stars := make(map[string]interface{}, len(state))
	for t, slot := range state {
		if slot == nil {
			continue
		}
		rec := SlotToWire(slot, true)
		delete(rec, "level")
		stars[strconv.Itoa(t)] = rec
	}
	if warMap == nil {
		warMap = map[string]interface{}{}
	}
	obj := map[string]interface{}{
		"stars":  stars,
		"warMap": warMap,
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return "{}"
	}
	return string(b)
}
