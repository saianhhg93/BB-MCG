// Reads and writes the activeFlag document of a decoration slot: r marks the 16 rune holes, s the appearance end times.
package dress

import (
	"encoding/json"
	"strconv"
	"strings"
)

func intFromAny(v interface{}) (int, bool) {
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
	case json.Number:
		n, err := typed.Int64()
		if err == nil {
			return int(n), true
		}
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil {
			return n, true
		}
	}
	return 0, false
}

type activeFlagDoc struct {
	R []int          `json:"r"`
	S map[string]int `json:"s"`
}

func parseActiveFlagDoc(raw string) activeFlagDoc {
	doc := activeFlagDoc{
		R: make([]int, 16),
		S: make(map[string]int),
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{r:{},s:{}}" {
		return doc
	}
	var parsed struct {
		R interface{}    `json:"r"`
		S map[string]int `json:"s"`
	}
	if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
		if arr, ok := parsed.R.([]interface{}); ok {
			for i := 0; i < 16 && i < len(arr); i++ {
				if v, okInt := intFromAny(arr[i]); okInt {
					doc.R[i] = v
				}
			}
		}
		if parsed.S != nil {
			doc.S = parsed.S
		}
		return doc
	}
	return doc
}

func normalizeActiveFlag(raw string) string {
	doc := parseActiveFlagDoc(raw)
	b, err := json.Marshal(doc)
	if err != nil {
		return defaultActiveFlag
	}
	return string(b)
}
