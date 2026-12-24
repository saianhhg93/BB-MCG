// Reading rules of the persisted stone seal map, shared by the seal service, the login payload and the stat bonus.
// A bored empty hole is 0 and a seal starts at level 1; states saved before FIX_51 used -1 and could miss the level.
package statfeature

const (
	StoneSealMinLevel  = 1
	StoneSealEmptyHole = 0
)

func NormalizeStoneMap(stone map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(stone))
	for sid, raw := range stone {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		clean := make(map[string]interface{}, len(entry)+1)
		for key, value := range entry {
			clean[key] = value
		}
		if level, ok := stoneNumber(entry["lvl"]); !ok || level < StoneSealMinLevel {
			clean["lvl"] = StoneSealMinLevel
		}
		holes := map[string]interface{}{}
		if data, ok := entry["data"].(map[string]interface{}); ok {
			for key, value := range data {
				if held, ok := stoneNumber(value); ok && held < StoneSealEmptyHole {
					value = StoneSealEmptyHole
				}
				holes[key] = value
			}
		}
		clean["data"] = holes
		out[sid] = clean
	}
	return out
}

func stoneNumber(raw interface{}) (float64, bool) {
	switch v := raw.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}
