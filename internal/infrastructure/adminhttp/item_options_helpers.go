// Option allow-lists, strict parsers, socket/feather checks, maker/flag/soul validators, and helper predicates for admin item endpoints.
package adminhttp

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	appitem "mcgame-server/internal/application/item"
	appwing "mcgame-server/internal/application/wing"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata/models"
)

const (
	adminMaxExpiryMinutes = int64(5_256_000)
	adminMaxMakerRunes    = 20
	adminMaxEquipStar     = 10
	adminMaxArtifactStar  = 20
	adminWingMinLvlColor  = 3
)

var adminEquipRawPropKeys = map[string]struct{}{
	"mainProp1": {}, "mainProp2": {}, "mainPropNum1": {}, "mainPropNum2": {},
	"prop1": {}, "prop2": {}, "propNum1": {}, "propNum2": {},
	"activeProp": {}, "activePropNum": {},
	"bindMainPropNum1": {}, "bindMainPropNum2": {},
	"element": {}, "t": {}, "holeNum": {}, "tid": {}, "maker": {},
	"endureLeft": {}, "endureMax": {}, "flag": {}, "flag2": {}, "flag3": {},
	"upgradeNum": {}, "binded": {}, "colorCode": {}, "color": {},
	"preNameType": {}, "q": {}, "quality": {}, "timeStamp": {},
	"t1": {}, "t2": {}, "t3": {}, "t4": {}, "t5": {},
	"t6": {}, "t7": {}, "t8": {}, "t9": {}, "t10": {},
}

var adminItemRawPropKeys = map[string]struct{}{
	"tid": {}, "t": {}, "binded": {}, "colorCode": {}, "color": {},
}

var adminIntPropKeys = map[string]struct{}{
	"mainProp1": {}, "mainProp2": {}, "mainPropNum1": {}, "mainPropNum2": {},
	"prop1": {}, "prop2": {}, "propNum1": {}, "propNum2": {},
	"activeProp": {}, "activePropNum": {},
	"bindMainPropNum1": {}, "bindMainPropNum2": {},
	"element": {}, "holeNum": {}, "tid": {}, "upgradeNum": {},
	"colorCode": {}, "color": {}, "preNameType": {}, "q": {}, "quality": {},
	"t1": {}, "t2": {}, "t3": {}, "t4": {}, "t5": {},
	"t6": {}, "t7": {}, "t8": {}, "t9": {}, "t10": {},
}

func isStandardEquipKind(kind int) bool {
	return kind >= 1 && kind <= 4
}

func isStarAllowedKind(kind int) bool {
	return isStandardEquipKind(kind) || kind == 9 || kind == 12 || kind == domainitem.WingKind || kind == domainmw.ItemKind
}

func maxStarForKind(kind int) int {
	if kind == domainmw.ItemKind {
		return adminMaxArtifactStar
	}
	if isStarAllowedKind(kind) {
		return adminMaxEquipStar
	}
	return 0
}

func isValidWingHoleNum(holeNum, color int) bool {
	if holeNum == 0 {
		return true
	}
	if holeNum < 0 || holeNum > appwing.MaxWingHoleNum(color) {
		return false
	}
	charHoles := holeNum / 10
	petHoles := holeNum % 10
	if charHoles < 0 || petHoles < 0 || charHoles > 5 || petHoles > 5 {
		return false
	}
	diff := charHoles - petHoles
	return diff == 0 || diff == 1
}

func equipHoleLimit(tpl *adminSendItemTemplate) int {
	if tpl == nil {
		return appitem.MaxHoles
	}
	if tpl.HoleNum >= 1 && tpl.HoleNum <= appitem.MaxHoles {
		return tpl.HoleNum
	}
	return appitem.MaxHoles
}

func validateMakerString(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > adminMaxMakerRunes {
		return fmt.Errorf("chữ ký (maker) tối đa %d ký tự", adminMaxMakerRunes)
	}
	for _, r := range trimmed {
		if r == '<' || r == '>' || unicode.IsControl(r) {
			return fmt.Errorf("chữ ký (maker) không được chứa '<', '>' hoặc ký tự điều khiển")
		}
	}
	return nil
}

func validateFlagJSONObject(name string, raw interface{}) error {
	if raw == nil {
		return nil
	}
	s, ok := raw.(string)
	if !ok {
		return fmt.Errorf("%s phải là chuỗi JSON object hợp lệ hoặc rỗng", name)
	}
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil || obj == nil {
		return fmt.Errorf("%s phải là JSON object hợp lệ (ví dụ: {})", name)
	}
	return nil
}

func parseStrictPropInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		if math.Trunc(v) != v || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return int(v), true
	case json.Number:
		parsed, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	default:
		return 0, false
	}
}

func propValuesEqual(a, b interface{}) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if ai, aok := parseStrictPropInt(a); aok {
		if bi, bok := parseStrictPropInt(b); bok {
			return ai == bi
		}
		return false
	}
	switch av := a.(type) {
	case float64:
		if bv, ok := b.(float64); ok {
			return av == bv
		}
	case string:
		if bv, ok := b.(string); ok {
			return av == bv
		}
	case bool:
		if bv, ok := b.(bool); ok {
			return av == bv
		}
	}
	return reflect.DeepEqual(a, b)
}

func isAllowedRawScalar(value interface{}) bool {
	switch value.(type) {
	case nil, bool, string, int, int32, int64, float64, json.Number:
		return true
	default:
		return false
	}
}

func validateRawPropertyKeys(tableID int, raw map[string]interface{}) error {
	allowed := adminItemRawPropKeys
	if tableID == 19 {
		allowed = adminEquipRawPropKeys
	}
	for k, v := range raw {
		if _, ok := allowed[k]; !ok {
			return fmt.Errorf("rawProperties chứa khóa không được phép: %s", k)
		}
		if !isAllowedRawScalar(v) {
			return fmt.Errorf("rawProperties.%s chỉ nhận số, chuỗi, bool hoặc null", k)
		}
		if _, isIntKey := adminIntPropKeys[k]; isIntKey && v != nil {
			if _, ok := parseStrictPropInt(v); !ok {
				return fmt.Errorf("rawProperties.%s phải là số nguyên", k)
			}
		}
	}
	return nil
}

func normalizeRawPropertyValue(key string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	if _, isIntKey := adminIntPropKeys[key]; isIntKey {
		if parsed, ok := parseStrictPropInt(value); ok {
			return parsed
		}
	}
	return value
}

func validateSoulPair(tpl *adminSendItemTemplate, soulType, soulValue int) error {
	if soulType == 0 && soulValue == 0 {
		return nil
	}
	if tpl.TemplateTableID != 19 || !isStandardEquipKind(tpl.Kind) {
		if soulType > 0 || soulValue > 0 {
			return fmt.Errorf("linh hồn (activeProp/activePropNum) chỉ áp dụng cho trang bị thường (kind 1-4)")
		}
		return nil
	}
	if soulType <= 0 {
		if soulValue > 0 {
			return fmt.Errorf("activePropNum=%d không hợp lệ khi chưa chọn loại linh hồn (activeProp)", soulValue)
		}
		return nil
	}
	if tpl.ActiveProp > 0 && tpl.ActivePropNum > 0 && soulType == tpl.ActiveProp && soulValue == tpl.ActivePropNum {
		return nil
	}
	if !appitem.SoulPropAllowedForEquip(tpl.Position, tpl.TemplateType, soulType) {
		return fmt.Errorf("linh hồn (activeProp=%d) không thuộc nhóm hợp lệ cho vị trí %d loại %d", soulType, tpl.Position, tpl.TemplateType)
	}
	minVal, maxVal, ok := appitem.SoulPropRange(soulType)
	if !ok {
		return fmt.Errorf("linh hồn (activeProp=%d) không hợp lệ", soulType)
	}
	if soulValue < minVal || soulValue > maxVal {
		return fmt.Errorf("giá trị linh hồn (activePropNum=%d) cho loại %d phải trong khoảng %d-%d", soulValue, soulType, minVal, maxVal)
	}
	return nil
}

func validateEquipSockets(
	tpl *adminSendItemTemplate,
	props map[string]interface{},
	changedKeys map[string]bool,
	effHoleNum int,
	effColor int,
	tplProv ItemTemplateProvider,
) error {
	shouldCheck := func(key string) bool {
		return changedKeys == nil || changedKeys[key]
	}

	if tpl.Kind == domainitem.WingKind {
		oddTypes, oddStats := map[int]int{}, map[int]bool{}
		evenTypes, evenStats := map[int]int{}, map[int]bool{}
		for idx := 1; idx <= appitem.MaxHoles; idx++ {
			key := "t" + strconv.Itoa(idx)
			val, exists := props[key]
			if !exists || val == nil {
				continue
			}
			tid, ok := parseStrictPropInt(val)
			if !ok {
				if shouldCheck(key) {
					return fmt.Errorf("%s phải là số nguyên", key)
				}
				continue
			}
			if tid == -1 || tid == 0 {
				continue
			}
			if tid < -1 {
				if shouldCheck(key) {
					return fmt.Errorf("%s=%d không hợp lệ", key, tid)
				}
				continue
			}
			var ft *models.ItemTemplateTemplate
			if tplProv != nil {
				ft = tplProv.GetItemTemplate(tid)
			}
			if shouldCheck(key) {
				if ft == nil || int(ft.Kind) != 14 || int(ft.Type) == 1400 || int(ft.Color) > effColor {
					return fmt.Errorf("%s=%d không phải lông vũ hợp lệ cho cánh màu %d", key, tid, effColor)
				}
				if !appwing.IsFeatherHoleUnlocked(effHoleNum, idx) {
					return fmt.Errorf("lỗ cánh %s chưa được mở với holeNum=%d", key, effHoleNum)
				}
			}
			if ft == nil {
				continue
			}
			typeCounts, statUsed := evenTypes, evenStats
			if idx%2 == 1 {
				typeCounts, statUsed = oddTypes, oddStats
			}
			ftype := int(ft.Type)
			limit := 1
			if ftype == 1404 {
				limit = 2
			}
			typeCounts[ftype]++
			if shouldCheck(key) && typeCounts[ftype] > limit {
				return fmt.Errorf("lông vũ loại %d vượt giới hạn %d ở cùng phía trên cánh", ftype, limit)
			}
			for _, sid := range []int{int(ft.I1), int(ft.I2), int(ft.I3)} {
				if sid <= 0 {
					continue
				}
				if shouldCheck(key) && statUsed[sid] {
					return fmt.Errorf("lông vũ %s=%d trùng thuộc tính với lông vũ khác cùng phía", key, tid)
				}
				statUsed[sid] = true
			}
		}
		return nil
	}

	gemCount := 0
	for idx := 1; idx <= appitem.MaxHoles; idx++ {
		key := "t" + strconv.Itoa(idx)
		val, exists := props[key]
		if !exists || val == nil {
			continue
		}
		tid, ok := parseStrictPropInt(val)
		if !ok {
			if shouldCheck(key) {
				return fmt.Errorf("%s phải là số nguyên", key)
			}
			continue
		}
		if tid == -1 || tid == 0 {
			continue
		}
		if tid < -1 {
			if shouldCheck(key) {
				return fmt.Errorf("%s=%d không hợp lệ", key, tid)
			}
			continue
		}
		if !isStandardEquipKind(tpl.Kind) {
			if shouldCheck(key) {
				return fmt.Errorf("%s=%d không áp dụng cho loại vật phẩm này (chỉ nhận -1 hoặc 0)", key, tid)
			}
			continue
		}
		gemCount++
		if shouldCheck(key) {
			if tplProv == nil {
				return fmt.Errorf("không thể kiểm tra ngọc %s=%d", key, tid)
			}
			gt := tplProv.GetItemTemplate(tid)
			if gt == nil || int(gt.Type) != 503 {
				return fmt.Errorf("ngọc %s=%d không tồn tại hoặc không phải bảo thạch (type 503)", key, tid)
			}
		}
	}
	if isStandardEquipKind(tpl.Kind) && gemCount > effHoleNum {
		return fmt.Errorf("số ngọc (%d) vượt quá số lỗ (%d)", gemCount, effHoleNum)
	}
	return nil
}

func effectiveColorForOptions(tpl *adminSendItemTemplate, opts *adminSendItemOptions) int {
	color := tpl.ColorCode
	if opts != nil && opts.Color != nil {
		color = *opts.Color
	}
	if tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
		return domainitem.ClampWingColor(color)
	}
	return color
}

func ptrStrValue(p *string) interface{} {
	if p == nil {
		return nil
	}
	return *p
}
