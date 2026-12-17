// Deep copy helper for Character entities to isolate cache snapshots from caller mutations.
package character

import "time"

func (c *Character) Clone() *Character {
	if c == nil {
		return nil
	}
	copied := *c
	if c.GuildID != nil {
		guildID := *c.GuildID
		copied.GuildID = &guildID
	}
	if c.VIPExpiresAt != nil {
		expires := *c.VIPExpiresAt
		copied.VIPExpiresAt = &expires
	}
	copied.PMProcessData = cloneAnyMap(c.PMProcessData)
	copied.PetGuardData = cloneAnyMap(c.PetGuardData)
	copied.BossDaily = cloneAnyMap(c.BossDaily)
	if c.GuideLog != nil {
		copied.GuideLog = make(map[int]bool, len(c.GuideLog))
		for k, v := range c.GuideLog {
			copied.GuideLog[k] = v
		}
	}
	return &copied
}

func cloneAnyMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return nil
	}
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = cloneAnyValue(v)
	}
	return dst
}

func cloneAnyValue(v interface{}) interface{} {
	switch typed := v.(type) {
	case map[string]interface{}:
		return cloneAnyMap(typed)
	case []interface{}:
		out := make([]interface{}, len(typed))
		for i, elem := range typed {
			out[i] = cloneAnyValue(elem)
		}
		return out
	case []string:
		return append([]string(nil), typed...)
	case []int:
		return append([]int(nil), typed...)
	case []int64:
		return append([]int64(nil), typed...)
	case time.Time:
		return typed
	default:
		return v
	}
}
