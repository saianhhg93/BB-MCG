// Readers for the jsonb payload of TBL_ITEM_AWARD rows.
package item

import "mcgame-server/internal/gamedata/models"

func hasChooseAward(awards []*models.ItemAwardTemplate) bool {
	for _, a := range awards {
		if a != nil && awardPayloadBool(a.Payload, "choose") {
			return true
		}
	}
	return false
}

func awardPayloadBool(payload map[string]interface{}, key string) bool {
	if payload == nil {
		return false
	}
	v, ok := payload[key]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

func awardPayloadInt(payload map[string]interface{}, key string) (int, bool) {
	if payload == nil {
		return 0, false
	}
	value, ok := payload[key]
	if !ok {
		return 0, false
	}

	switch typed := value.(type) {
	case float64:
		return int(typed), true
	case int:
		return typed, true
	case int32:
		return int(typed), true
	case int64:
		return int(typed), true
	default:
		return 0, false
	}
}

func awardPayloadOptionalInt(payload map[string]interface{}, key string) *int {
	value, ok := awardPayloadInt(payload, key)
	if !ok {
		return nil
	}
	result := value
	return &result
}

func awardPayloadString(payload map[string]interface{}, key string, fallback string) string {
	if payload == nil {
		return fallback
	}
	value, ok := payload[key]
	if !ok {
		return fallback
	}
	text, ok := value.(string)
	if !ok || text == "" {
		return fallback
	}
	return text
}

func awardExpireMinutes(payload map[string]interface{}) int {
	minutes, _ := awardPayloadInt(payload, awardPayloadExpireMinutes)
	return minutes
}
