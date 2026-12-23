// Decodes stored arena replays. Whole numbers come back as int64: the clients need integer iconCode and resCode values.
package postgres

import (
	"bytes"
	"encoding/json"

	"mcgame-server/internal/domain/petarena"
)

func decodeArenaReplay(raw []byte) (petarena.DuelReplay, error) {
	var replay petarena.DuelReplay
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&replay); err != nil {
		return petarena.DuelReplay{}, err
	}
	for key, value := range replay.Start {
		replay.Start[key] = replayNumbers(value)
	}
	for i, value := range replay.Rounds {
		replay.Rounds[i] = replayNumbers(value)
	}
	return replay, nil
}

func replayNumbers(value interface{}) interface{} {
	switch v := value.(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
		f, _ := v.Float64()
		return f
	case map[string]interface{}:
		for key, item := range v {
			v[key] = replayNumbers(item)
		}
	case []interface{}:
		for i, item := range v {
			v[i] = replayNumbers(item)
		}
	}
	return value
}
