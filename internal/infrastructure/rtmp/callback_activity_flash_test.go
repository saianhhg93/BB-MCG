// Open-sourced by BaoLT

// Tests for the Flash ActivityCanvas adapter: ids above 83 are disabled for Flash
// connections and untouched for H5 WebSocket connections.
package rtmp

import "testing"

func fix26ActivityList() []interface{} {
	return []interface{}{
		map[string]interface{}{"id": 81, "name": "HMT", "sortType": 0, "type": 2, "flag": 50},
		map[string]interface{}{"id": 84, "name": "Ma Pháp Chi Vương", "sortType": 0, "type": 2, "flag": 50},
		map[string]interface{}{"id": float64(85), "name": "Thành Phố Chìm Đắm", "sortType": 0, "type": 2, "flag": 50},
	}
}

func TestAdaptActivityCallbackArgsFlashHidesUnstyledIDs(t *testing.T) {
	out := adaptActivityCallbackArgs("updateActivityList", []interface{}{fix26ActivityList()}, false)
	list := out[0].([]interface{})
	if len(list) != 3 {
		t.Fatalf("len = %d, want 3", len(list))
	}
	if list[0].(map[string]interface{})["flag"] != 50 {
		t.Fatalf("id 81 changed: %+v", list[0])
	}
	for _, idx := range []int{1, 2} {
		entry := list[idx].(map[string]interface{})
		if entry["flag"] != false {
			t.Fatalf("entry %d flag = %v, want false", idx, entry["flag"])
		}
		if _, ok := entry["type"]; ok {
			t.Fatalf("entry %d should not carry type", idx)
		}
	}
}

func TestAdaptActivityCallbackArgsWebSocketUntouched(t *testing.T) {
	in := fix26ActivityList()
	out := adaptActivityCallbackArgs("updateActivityList", []interface{}{in}, true)
	list := out[0].([]interface{})
	if list[1].(map[string]interface{})["flag"] != 50 || list[2].(map[string]interface{})["flag"] != 50 {
		t.Fatalf("H5 payload must stay untouched: %+v", list)
	}
}

func TestAdaptActivityCallbackArgsLoginPayload(t *testing.T) {
	data := map[string]interface{}{"startedActList": fix26ActivityList(), "name": "x"}
	out := adaptActivityCallbackArgs("onChooseCharactor", []interface{}{data}, false)
	adapted := out[0].(map[string]interface{})
	if adapted["name"] != "x" {
		t.Fatalf("other cData keys lost")
	}
	list := adapted["startedActList"].([]interface{})
	if list[1].(map[string]interface{})["flag"] != false {
		t.Fatalf("login startedActList not adapted: %+v", list[1])
	}
	orig := data["startedActList"].([]interface{})
	if orig[1].(map[string]interface{})["flag"] != 50 {
		t.Fatalf("original payload mutated")
	}
}

func TestAdaptActivityCallbackArgsStateEntry(t *testing.T) {
	entry := map[string]interface{}{"id": 84, "name": "MK", "sortType": 1, "type": 3, "flag": 1}
	out := adaptActivityCallbackArgs("updateActivityState", []interface{}{entry}, false)
	if out[0].(map[string]interface{})["flag"] != 0 {
		t.Fatalf("flash state entry flag = %v, want 0", out[0])
	}
	keep := map[string]interface{}{"id": 22, "type": 3, "flag": 1}
	out = adaptActivityCallbackArgs("updateActivityState", []interface{}{keep}, false)
	if out[0].(map[string]interface{})["flag"] != 1 {
		t.Fatalf("styled entry must stay")
	}
	out = adaptActivityCallbackArgs("onSay", []interface{}{"hi"}, false)
	if out[0] != "hi" {
		t.Fatalf("unrelated method changed")
	}
}
