// Item guard: a player marks gear as guarded so that it cannot leave the character by mistake (sold, dropped, traded, mailed, used up).
// It is one key inside the "flag" JSON of the piece, the place the client reads it from, next to sublimation and wing looks.
package item

import (
	"encoding/json"
	"strings"
)

const guardKey = "isLock"

func (i *Item) flagValues() map[string]interface{} {
	out := make(map[string]interface{})
	if raw, ok := i.Properties["flag"].(string); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

func (i *Item) Guarded() bool {
	if i == nil || !i.IsEquipment() {
		return false
	}
	raw, _ := i.Properties["flag"].(string)
	if !strings.Contains(raw, guardKey) {
		return false
	}
	on, _ := i.flagValues()[guardKey].(float64)
	return on == 1
}

func (i *Item) SetGuarded(on bool) {
	values := i.flagValues()
	delete(values, guardKey)
	if on {
		values[guardKey] = 1
	}
	flag := ""
	if len(values) > 0 {
		raw, err := json.Marshal(values)
		if err != nil {
			return
		}
		flag = string(raw)
	}
	if i.Properties == nil {
		i.Properties = make(map[string]interface{})
	}
	i.Properties["flag"] = flag
}
