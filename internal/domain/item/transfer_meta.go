// Metadata packing and extraction helpers that preserve item type, color, star, enchant, and durability across auction and mail transfers.
package item

import (
	"encoding/json"
	"strconv"
	"strings"
)

const (
	MetaKeyItemType      = "__mcg_meta_item_type"
	MetaKeyColorCode     = "__mcg_meta_color_code"
	MetaKeyStarLevel     = "__mcg_meta_star_level"
	MetaKeyEnchantLevel  = "__mcg_meta_enchant_level"
	MetaKeyDurability    = "__mcg_meta_durability"
	MetaKeyMaxDurability = "__mcg_meta_max_durability"
)

type TransferMeta struct {
	HasItemType   bool
	ItemType      ItemType
	HasColorCode  bool
	ColorCode     int
	HasStarLevel  bool
	StarLevel     int
	HasEnchantLv  bool
	EnchantLevel  int
	Durability    *int
	MaxDurability *int
}

func IsInternalTransferMetaKey(key string) bool {
	return strings.HasPrefix(key, "__mcg_meta_")
}

func PackTransferProperties(it *Item, extra map[string]interface{}) map[string]interface{} {
	size := len(extra) + 6
	if it != nil {
		size += len(it.Properties)
	}
	out := make(map[string]interface{}, size)
	if it != nil {
		for k, v := range it.Properties {
			if IsInternalTransferMetaKey(k) {
				continue
			}
			out[k] = v
		}
		out[MetaKeyItemType] = int(it.ItemType)
		out[MetaKeyColorCode] = it.ColorCode
		out[MetaKeyStarLevel] = it.StarLevel
		out[MetaKeyEnchantLevel] = it.EnchantLevel
		if it.Durability != nil {
			out[MetaKeyDurability] = *it.Durability
		}
		if it.MaxDurability != nil {
			out[MetaKeyMaxDurability] = *it.MaxDurability
		}
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

func ExtractTransferMeta(src map[string]interface{}) (map[string]interface{}, TransferMeta) {
	var meta TransferMeta
	if len(src) == 0 {
		return nil, meta
	}
	out := make(map[string]interface{}, len(src))
	legacyColor := 0
	hasLegacyColor := false

	for k, v := range src {
		switch k {
		case "wants":
			continue
		case "colorCode":
			if c, ok := parseMetaInt(v); ok {
				legacyColor = c
				hasLegacyColor = true
			}
			continue
		case MetaKeyItemType:
			if t, ok := parseMetaInt(v); ok && t > 0 {
				meta.HasItemType = true
				meta.ItemType = ItemType(t)
			}
			continue
		case MetaKeyColorCode:
			if c, ok := parseMetaInt(v); ok {
				meta.HasColorCode = true
				meta.ColorCode = c
			}
			continue
		case MetaKeyStarLevel:
			if s, ok := parseMetaInt(v); ok {
				meta.HasStarLevel = true
				meta.StarLevel = s
			}
			continue
		case MetaKeyEnchantLevel:
			if e, ok := parseMetaInt(v); ok {
				meta.HasEnchantLv = true
				meta.EnchantLevel = e
			}
			continue
		case MetaKeyDurability:
			if d, ok := parseMetaInt(v); ok {
				dur := d
				meta.Durability = &dur
			}
			continue
		case MetaKeyMaxDurability:
			if d, ok := parseMetaInt(v); ok {
				maxDur := d
				meta.MaxDurability = &maxDur
			}
			continue
		}
		if IsInternalTransferMetaKey(k) {
			continue
		}
		out[k] = v
	}

	if !meta.HasColorCode && hasLegacyColor {
		meta.HasColorCode = true
		meta.ColorCode = legacyColor
	}
	if len(out) == 0 {
		return nil, meta
	}
	return out, meta
}

func StripWantsOnly(src map[string]interface{}) map[string]interface{} {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]interface{}, len(src))
	for k, v := range src {
		if k == "wants" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func parseMetaInt(v interface{}) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int8:
		return int(x), true
	case int16:
		return int(x), true
	case int32:
		return int(x), true
	case int64:
		return int(x), true
	case float32:
		return int(x), true
	case float64:
		return int(x), true
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return int(i), true
		}
		if f, err := x.Float64(); err == nil {
			return int(f), true
		}
		return 0, false
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(x))
		return i, err == nil
	default:
		return 0, false
	}
}
