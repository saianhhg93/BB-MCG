// Typed value snapshots backing the live config Store.
// Public surface for handlers that need runtime-tunable values.
package store

import (
	"encoding/json"
	"strings"
	"time"

	"mcgame-server/internal/domain/gmevent"
)

type GatewayLine struct {
	ID         int
	Name       string
	URL        string
	MaxClients int
	Auction    bool
	Guild      bool
	Status     string
	SortOrder  int
	UpdatedAt  time.Time
}

func (g GatewayLine) IsOnline() bool { return g.Status == "online" }

type snapshot struct {
	Lines  []GatewayLine
	Events []gmevent.Event

	MaintenanceMode       bool
	LoginEnabled          bool
	AnnouncementBanner    string
	GlobalMaxPlayers      int
	ServerOpenDate        string
	WorldBossStrictWindow bool

	ExpMultiplier       float64
	DropMultiplier      float64
	GoldMultiplier      float64
	Rates               RateTuning
	ScheduleBossEnabled bool
	ScheduleBossTick    time.Duration
	FeaturesEnabled     map[string]bool

	AuditRetentionDays   int
	LoginLockoutAttempts int
	LoginLockoutWindow   time.Duration
	RepeatSysMsgs        []map[string]interface{}
	Headline             string
}

func defaultSnapshot() snapshot {
	return snapshot{
		Lines:                nil,
		MaintenanceMode:      false,
		LoginEnabled:         true,
		AnnouncementBanner:   "",
		GlobalMaxPlayers:     0,
		ExpMultiplier:        1.0,
		DropMultiplier:       1.0,
		GoldMultiplier:       1.0,
		Rates:                DefaultRateTuning(),
		ScheduleBossEnabled:  true,
		ScheduleBossTick:     30 * time.Second,
		FeaturesEnabled:      map[string]bool{},
		AuditRetentionDays:   90,
		LoginLockoutAttempts: 5,
		LoginLockoutWindow:   15 * time.Minute,
	}
}

func decodeBool(raw json.RawMessage, fallback bool) bool {
	if len(raw) == 0 {
		return fallback
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return fallback
	}
	return v
}

func decodeString(raw json.RawMessage, fallback string) string {
	if len(raw) == 0 {
		return fallback
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return fallback
	}
	return v
}

func decodeFloat(raw json.RawMessage, fallback float64) float64 {
	if len(raw) == 0 {
		return fallback
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return fallback
	}
	return v
}

func decodeInt(raw json.RawMessage, fallback int) int {
	if len(raw) == 0 {
		return fallback
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return fallback
	}
	return int(v)
}

func decodeRepeatSysMsgs(raw json.RawMessage) []map[string]interface{} {
	if len(raw) == 0 {
		return nil
	}
	var list []map[string]interface{}
	if err := json.Unmarshal(raw, &list); err == nil {
		return normalizeRepeatSysMsgs(list)
	}
	var strs []string
	if err := json.Unmarshal(raw, &strs); err == nil {
		out := make([]map[string]interface{}, 0, len(strs))
		for _, s := range strs {
			trimmed := strings.TrimSpace(s)
			if trimmed != "" {
				out = append(out, map[string]interface{}{
					"info":     trimmed,
					"t":        300,
					"end":      0,
					"msg":      trimmed,
					"interval": 300,
				})
			}
		}
		return out
	}
	return nil
}

func normalizeRepeatSysMsgs(list []map[string]interface{}) []map[string]interface{} {
	if len(list) == 0 {
		return nil
	}
	out := make([]map[string]interface{}, 0, len(list))
	for _, entry := range list {
		if norm, ok := normalizeRepeatSysMsgEntry(entry); ok {
			out = append(out, norm)
		}
	}
	return out
}

func normalizeRepeatSysMsgEntry(entry map[string]interface{}) (map[string]interface{}, bool) {
	if entry == nil {
		return nil, false
	}
	info := trimStringVal(entry["info"])
	if info == "" {
		info = trimStringVal(entry["msg"])
	}
	if info == "" {
		return nil, false
	}
	tSec := positiveIntVal(entry["t"])
	if tSec <= 0 {
		tSec = positiveIntVal(entry["interval"])
	}
	if tSec <= 0 {
		tSec = 300
	}
	endMs := nonNegInt64Val(entry["end"])
	return map[string]interface{}{
		"info":     info,
		"t":        tSec,
		"end":      endMs,
		"msg":      info,
		"interval": tSec,
	}, true
}

func trimStringVal(v interface{}) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func positiveIntVal(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func nonNegInt64Val(v interface{}) int64 {
	switch n := v.(type) {
	case int:
		if n > 0 {
			return int64(n)
		}
	case int64:
		if n > 0 {
			return n
		}
	case float64:
		if n > 0 {
			return int64(n)
		}
	}
	return 0
}

const (
	TableGateway        = "gateway_config"
	TableServerSettings = "server_settings"
	TableGameTuning     = "game_tuning"
	TableGMSettings     = "gm_settings"
	NotifyChannel       = "config_change"
)
