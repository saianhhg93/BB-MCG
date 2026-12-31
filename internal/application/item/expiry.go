// Item expiry timestamp helpers matching Flash and H5 millisecond Unix timestamp semantics.
package item

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

const expiryAbsoluteThreshold = int64(100_000_000_000)

func ComputeTemplateExpiryValue(templateT float64, baseTime time.Time) string {
	tInt := int64(templateT)
	if tInt <= 0 {
		return "-1"
	}
	if tInt > expiryAbsoluteThreshold {
		raw := strconv.FormatInt(tInt, 10)
		layout := "200601021504"
		if len(raw) >= 14 {
			raw = raw[:14]
			layout = "20060102150405"
		} else if len(raw) > 12 {
			raw = raw[:12]
		}
		if parsed, err := time.ParseInLocation(layout, raw, gametime.ICT); err == nil {
			return strconv.FormatInt(parsed.UnixMilli(), 10)
		}
		return "-1"
	}
	if baseTime.IsZero() {
		baseTime = gametime.Now()
	}
	return strconv.FormatInt(baseTime.Add(time.Duration(tInt)*time.Minute).UnixMilli(), 10)
}

func ParseInstanceExpiryMs(props map[string]interface{}) (int64, bool) {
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
	if val <= 0 {
		return -1, true
	}
	if val > expiryAbsoluteThreshold {
		return val, true
	}
	return 0, false
}

func IsTimedReusableItem(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && tpl.T > 0 && tpl.StackMax <= 1
}

func ResolveItemExpiryMs(it *domainitem.Item, tpl *models.ItemTemplateTemplate) int64 {
	if it != nil {
		if ms, ok := ParseInstanceExpiryMs(it.Properties); ok {
			return ms
		}
	}
	if tpl == nil || tpl.T <= 0 {
		return -1
	}
	base := gametime.Now()
	if it != nil && !it.CreatedAt.IsZero() {
		base = it.CreatedAt
	}
	val := ComputeTemplateExpiryValue(tpl.T, base)
	parsed, err := strconv.ParseInt(val, 10, 64)
	if err != nil || parsed <= 0 {
		return -1
	}
	return parsed
}

func (s *Service) populateItemProperties(it *domainitem.Item, itemTpl *models.ItemTemplateTemplate) {
	if it == nil {
		return
	}
	if it.Properties == nil {
		it.Properties = make(map[string]interface{})
	}
	if itemTpl != nil && itemTpl.T > 0 {
		it.Properties["t"] = ComputeTemplateExpiryValue(itemTpl.T, gametime.Now())
	} else {
		if _, exists := it.Properties["t"]; !exists {
			it.Properties["t"] = "-1"
		}
	}
}

func (s *Service) UseOrConsumePreferredItem(ctx context.Context, charID int64, templateIDs []int) (*domainitem.Item, int, bool, []*domainitem.Item, error) {
	if len(templateIDs) == 0 {
		return nil, 0, false, nil, nil
	}
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
	if err != nil {
		return nil, 0, false, nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i] == nil || items[j] == nil {
			return items[j] != nil
		}
		if items[i].SlotIndex != items[j].SlotIndex {
			return items[i].SlotIndex < items[j].SlotIndex
		}
		return items[i].ID < items[j].ID
	})
	nowMs := gametime.Now().UnixMilli()
	var expired []*domainitem.Item
	for _, templateID := range templateIDs {
		var tpl *models.ItemTemplateTemplate
		if s.gameDataRec != nil {
			tpl = s.gameDataRec.GetItem(templateID)
		}
		if !IsTimedReusableItem(tpl) {
			continue
		}
		for _, it := range items {
			if it == nil || it.Guarded() || it.TemplateID != templateID {
				continue
			}
			expMs := ResolveItemExpiryMs(it, tpl)
			if expMs > 0 && nowMs >= expMs {
				if err := s.itemRepo.Delete(ctx, it.ID); err != nil {
					return nil, 0, false, expired, err
				}
				it.StackCount = 0
				expired = append(expired, it)
				continue
			}
			return it, templateID, false, expired, nil
		}
	}
	for _, templateID := range templateIDs {
		for _, it := range items {
			if it == nil || it.Guarded() || it.TemplateID != templateID {
				continue
			}
			var tpl *models.ItemTemplateTemplate
			if s.gameDataRec != nil {
				tpl = s.gameDataRec.GetItem(templateID)
			}
			if IsTimedReusableItem(tpl) {
				continue
			}
			it.StackCount--
			if it.StackCount <= 0 {
				if err := s.itemRepo.Delete(ctx, it.ID); err != nil {
					return nil, 0, false, expired, err
				}
				it.StackCount = 0
			} else {
				if err := s.itemRepo.UpdateStack(ctx, it.ID, it.StackCount); err != nil {
					return nil, 0, false, expired, err
				}
			}
			return it, templateID, true, expired, nil
		}
	}
	return nil, 0, false, expired, nil
}
