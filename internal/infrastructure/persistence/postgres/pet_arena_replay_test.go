// Stored replays must decode whole numbers as int64, or the clients drop iconCode and resCode.
package postgres

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/domain/petarena"
)

func TestDecodeArenaReplayKeepsIntegers(t *testing.T) {
	raw, err := json.Marshal(petarena.DuelReplay{
		Start:  map[string]interface{}{"cList": map[string]interface{}{"5": map[string]interface{}{"resCode": int64(123456789), "name": "x"}}},
		Rounds: []interface{}{[]map[string]interface{}{{"result": 12, "rate": 1.5, "end": true}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	replay, err := decodeArenaReplay(raw)
	if err != nil {
		t.Fatal(err)
	}
	fighter := replay.Start["cList"].(map[string]interface{})["5"].(map[string]interface{})
	frame := replay.Rounds[0].([]interface{})[0].(map[string]interface{})
	if fighter["resCode"] != int64(123456789) || frame["result"] != int64(12) || frame["rate"] != 1.5 || frame["end"] != true {
		t.Fatalf("fighter = %v frame = %v", fighter, frame)
	}
	if legacy, err := decodeArenaReplay([]byte("[]")); err == nil && len(legacy.Rounds) != 0 {
		t.Fatalf("legacy log = %v", legacy)
	}
}
