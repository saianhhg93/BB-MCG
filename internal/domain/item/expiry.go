// Pure item expiry helpers: only Unix millisecond timestamps above 100_000_000_000 count as real expiries.
package item

import (
	"fmt"
	"strconv"
	"strings"
)

const expiryAbsoluteThreshold = int64(100_000_000_000)

func HasRealExpiry(props map[string]interface{}) (int64, bool) {
	if props == nil {
		return 0, false
	}
	raw, ok := props["t"]
	if !ok || raw == nil {
		return 0, false
	}
	var val int64
	switch v := raw.(type) {
	case int:
		val = int64(v)
	case int64:
		val = v
	case float64:
		val = int64(v)
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return 0, false
		}
		parsed, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil {
			parsedFloat, fErr := strconv.ParseFloat(trimmed, 64)
			if fErr != nil {
				return 0, false
			}
			parsed = int64(parsedFloat)
		}
		val = parsed
	default:
		parsed, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(v)), 10, 64)
		if err != nil {
			return 0, false
		}
		val = parsed
	}
	if val > expiryAbsoluteThreshold {
		return val, true
	}
	return 0, false
}

func IsExpiredAt(it *Item, nowMs int64) bool {
	if it == nil {
		return false
	}
	ms, real := HasRealExpiry(it.Properties)
	return real && ms > 0 && nowMs >= ms
}
