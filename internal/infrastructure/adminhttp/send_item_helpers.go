// Shared low-level helpers moved from send_item.go without behavioral changes.
package adminhttp

import (
	"errors"
	"math"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/pkg/gametime"
)

func validateAdminSendItemRequest(req *adminSendItemRequest) error {
	if req.PlayerID <= 0 {
		return errors.New("playerId phải lớn hơn 0")
	}
	if req.ItemID <= 0 {
		return errors.New("itemId phải lớn hơn 0")
	}
	if req.TemplateTableID != 19 && req.TemplateTableID != 29 {
		return errors.New("templateTableId phải là 19 hoặc 29")
	}
	if req.Count <= 0 {
		return errors.New("count phải lớn hơn 0")
	}
	if req.Count > adminSendItemMaxCount {
		return errors.New("count vượt quá giới hạn cho phép")
	}
	if req.Options == nil {
		return nil
	}

	for _, value := range []*int{
		req.Options.Color,
		req.Options.StrengthenLevel,
		req.Options.EndureLeft,
		req.Options.EndureMax,
		req.Options.Element,
		req.Options.PreNameType,
		req.Options.HoleNum,
		req.Options.BindMainPropNum1,
		req.Options.BindMainPropNum2,
	} {
		if value != nil && *value < 0 {
			return errors.New("giá trị option không được âm")
		}
	}

	if req.Options.Element != nil && (*req.Options.Element < 0 || *req.Options.Element > 6) {
		return errors.New("element phải trong khoảng 0-6")
	}

	validSlots := map[string]struct{}{
		"main1":  {},
		"main2":  {},
		"prop1":  {},
		"prop2":  {},
		"active": {},
	}
	for _, line := range req.Options.PropLines {
		if _, ok := validSlots[line.Slot]; !ok {
			return errors.New("propLines chứa slot không hợp lệ")
		}
		if line.Type <= 0 {
			return errors.New("propLines chứa type không hợp lệ")
		}
		if line.Value < 0 {
			return errors.New("propLines chứa value không hợp lệ")
		}
	}

	if len(req.Options.Gems) > 10 {
		return errors.New("gems không được vượt quá 10 lỗ")
	}
	for _, gemID := range req.Options.Gems {
		if gemID <= 0 {
			return errors.New("gems chứa itemId không hợp lệ")
		}
	}

	return nil
}

func normalizeAdminItemExpiry(raw interface{}, templateT int64) string {
	if raw != nil {
		if ms, ok := appitem.ParseInstanceExpiryMs(map[string]interface{}{"t": raw}); ok {
			if ms > 0 {
				return strconv.FormatInt(ms, 10)
			}
			if templateT <= 0 {
				return "-1"
			}
		}
	}
	return buildTemplateTimeValue(templateT)
}

func buildTemplateTimeValue(templateValue int64) string {
	return appitem.ComputeTemplateExpiryValue(float64(templateValue), gametime.Now())
}

func templateTimeToInt64(value float64) int64 {
	return int64(math.Trunc(value))
}

func defaultBoundFromTemplate(bindType int) bool {
	return bindType > 0
}

func clampBagSlots(value int) int {
	return clamp(value, adminMinBagSlots, adminMaxBagSlots)
}

func clamp(value int, minValue int, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func findNextEmptyBagSlot(usedSlots map[int]struct{}, bagSlots int) int {
	for slotIndex := 0; slotIndex < bagSlots; slotIndex++ {
		if _, ok := usedSlots[slotIndex]; !ok {
			return slotIndex
		}
	}
	return -1
}

func boolToFlagString(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func intPointer(value int) *int {
	v := value
	return &v
}

func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxOptionInt(value *int) int {
	if value == nil {
		return 0
	}
	return max(0, *value)
}

func optionsValue[T any](options *adminSendItemOptions, getter func(*adminSendItemOptions) *T) *T {
	if options == nil {
		return nil
	}
	return getter(options)
}
