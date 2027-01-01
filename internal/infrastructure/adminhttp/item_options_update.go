// Validation and notice helpers for admin update_item, expiry overrides, and onAddItem popup notices.
package adminhttp

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"
)

func resolveRawColorAndStar(opts *adminSendItemOptions) (rawColor *int, rawStar *int, err error) {
	if opts == nil || len(opts.RawProperties) == 0 {
		return nil, nil, nil
	}
	if v, exists := opts.RawProperties["colorCode"]; exists && v != nil {
		parsed, ok := parseStrictPropInt(v)
		if !ok {
			return nil, nil, fmt.Errorf("rawProperties.colorCode phải là số nguyên")
		}
		if opts.Color != nil && *opts.Color != parsed {
			return nil, nil, fmt.Errorf("color (%d) không khớp với rawProperties.colorCode (%d)", *opts.Color, parsed)
		}
		rawColor = &parsed
	}
	if v, exists := opts.RawProperties["upgradeNum"]; exists && v != nil {
		parsed, ok := parseStrictPropInt(v)
		if !ok {
			return nil, nil, fmt.Errorf("rawProperties.upgradeNum phải là số nguyên")
		}
		if opts.StrengthenLevel != nil && *opts.StrengthenLevel != parsed {
			return nil, nil, fmt.Errorf("strengthenLevel (%d) không khớp với rawProperties.upgradeNum (%d)", *opts.StrengthenLevel, parsed)
		}
		rawStar = &parsed
	}
	return rawColor, rawStar, nil
}

func hasPerInstanceOptions(opts *adminSendItemOptions) bool {
	if opts == nil {
		return false
	}
	if opts.StrengthenLevel != nil && *opts.StrengthenLevel > 0 {
		return true
	}
	if opts.EndureLeft != nil || opts.EndureMax != nil {
		return true
	}
	if opts.Maker != nil && strings.TrimSpace(*opts.Maker) != "" {
		return true
	}
	if opts.Element != nil && *opts.Element > 0 {
		return true
	}
	if opts.PreNameType != nil && *opts.PreNameType > 0 {
		return true
	}
	if opts.HoleNum != nil && *opts.HoleNum > 0 {
		return true
	}
	if opts.BindMainPropNum1 != nil || opts.BindMainPropNum2 != nil {
		return true
	}
	if len(opts.PropLines) > 0 || len(opts.Gems) > 0 {
		return true
	}
	if opts.Flag != nil && strings.TrimSpace(*opts.Flag) != "" {
		return true
	}
	if opts.Flag2 != nil && strings.TrimSpace(*opts.Flag2) != "" {
		return true
	}
	if opts.Flag3 != nil && strings.TrimSpace(*opts.Flag3) != "" {
		return true
	}
	if opts.WingLevel != nil && *opts.WingLevel > 0 {
		return true
	}
	if opts.ExpiresInMinutes != nil {
		return true
	}
	return len(opts.RawProperties) > 0
}

func resolveAdminExpiryOverride(opts *adminSendItemOptions, current interface{}, templateT int64) string {
	if opts != nil && opts.ExpiresInMinutes != nil {
		if *opts.ExpiresInMinutes == 0 {
			return "-1"
		}
		return appitem.ComputeTemplateExpiryValue(float64(*opts.ExpiresInMinutes), gametime.Now())
	}
	return normalizeAdminItemExpiry(current, templateT)
}

func buildTemplateFromTargetItem(target *domainitem.Item, tplProv ItemTemplateProvider) *adminSendItemTemplate {
	tpl := &adminSendItemTemplate{
		ItemID:          target.TemplateID,
		ItemType:        target.ItemType,
		TemplateTableID: 29,
		ColorCode:       target.ColorCode,
	}
	if target.ItemType == domainitem.ItemTypeEquipment {
		tpl.TemplateTableID = 19
		if tplProv != nil {
			if eq := tplProv.GetEquipmentTemplate(target.TemplateID); eq != nil {
				tpl.Kind = int(math.Trunc(eq.Kind))
				tpl.TemplateType = int(math.Trunc(eq.Type))
				tpl.Position = int(math.Trunc(eq.Position))
				tpl.HoleNum = max(0, int(math.Trunc(eq.HoleNum)))
				tpl.BindPropNum = max(0, int(math.Trunc(eq.BindPropNum)))
				tpl.ColorCode = max(0, int(math.Trunc(eq.ColorCode)))
				if tpl.ColorCode == 0 {
					tpl.ColorCode = max(0, int(math.Trunc(eq.Color)))
				}
				tpl.ActiveProp = int(math.Trunc(eq.ActivePropType))
				tpl.ActivePropNum = max(0, int(math.Trunc(eq.ActivePropNum)))
			}
		}
		return tpl
	}
	if tplProv != nil {
		if it := tplProv.GetItemTemplate(target.TemplateID); it != nil {
			tpl.Kind = max(0, int(math.Trunc(it.Kind)))
			tpl.TemplateType = max(0, int(math.Trunc(it.Type)))
		}
	}
	return tpl
}

func isMaterialItemTemplate(tpl *adminSendItemTemplate) bool {
	return tpl != nil && tpl.TemplateTableID == 29 && tpl.TemplateType >= 600 && tpl.TemplateType <= 605
}

func displayColorForTemplate(tpl *adminSendItemTemplate, colorCode int) int {
	if tpl != nil && tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
		return domainitem.ClampWingColor(colorCode)
	}
	if isMaterialItemTemplate(tpl) {
		return colorCode
	}
	return domainitem.EquipmentDisplayColorFromColorCode(colorCode)
}

func validateUpdateItemPayload(target *domainitem.Item, payload *updateItemPayload, tplProv ItemTemplateProvider) (map[string]bool, error) {
	if payload.StackCount != nil && *payload.StackCount < 1 {
		return nil, fmt.Errorf("stackCount=%d phải lớn hơn hoặc bằng 1", *payload.StackCount)
	}
	tpl := buildTemplateFromTargetItem(target, tplProv)
	maxStar := 0
	maxColor := 5
	if tpl.TemplateTableID == 19 {
		maxStar = maxStarForKind(tpl.Kind)
		if tpl.Kind == domainitem.WingKind {
			maxColor = domainitem.WingMaxColor
		}
	}

	if payload.ColorCode != nil && (*payload.ColorCode < 0 || *payload.ColorCode > maxColor) {
		return nil, fmt.Errorf("colorCode=%d phải trong khoảng 0-%d", *payload.ColorCode, maxColor)
	}
	if payload.PreNameType != nil && (*payload.PreNameType < 0 || *payload.PreNameType > 5) {
		return nil, fmt.Errorf("preNameType=%d phải trong khoảng 0-5", *payload.PreNameType)
	}
	if payload.StarLevel != nil && (*payload.StarLevel < 0 || *payload.StarLevel > maxStar) {
		return nil, fmt.Errorf("starLevel=%d phải trong khoảng 0-%d", *payload.StarLevel, maxStar)
	}
	if payload.EnchantLevel != nil && (*payload.EnchantLevel < 0 || *payload.EnchantLevel > maxStar) {
		return nil, fmt.Errorf("enchantLevel=%d phải trong khoảng 0-%d", *payload.EnchantLevel, maxStar)
	}
	if payload.Durability != nil && *payload.Durability < 0 {
		return nil, fmt.Errorf("durability=%d không được âm", *payload.Durability)
	}
	if payload.MaxDurability != nil && *payload.MaxDurability < 0 {
		return nil, fmt.Errorf("maxDurability=%d không được âm", *payload.MaxDurability)
	}
	if payload.Durability != nil || payload.MaxDurability != nil {
		effDur := 0
		hasDur := false
		if payload.Durability != nil {
			effDur, hasDur = *payload.Durability, true
		} else if target.Durability != nil {
			effDur, hasDur = *target.Durability, true
		}
		effMax := 0
		hasMax := false
		if payload.MaxDurability != nil {
			effMax, hasMax = *payload.MaxDurability, true
		} else if target.MaxDurability != nil {
			effMax, hasMax = *target.MaxDurability, true
		}
		if hasDur && hasMax && effDur > effMax {
			return nil, fmt.Errorf("durability=%d không được vượt quá maxDurability=%d", effDur, effMax)
		}
	}

	changedKeys := make(map[string]bool)
	if len(payload.Properties) > 0 {
		changedProps := make(map[string]interface{})
		for k, v := range payload.Properties {
			if target.Properties != nil {
				if prev, exists := target.Properties[k]; exists && propValuesEqual(prev, v) {
					continue
				}
			}
			changedKeys[k] = true
			if v != nil {
				changedProps[k] = v
			}
		}
		if len(changedProps) > 0 {
			if err := validateRawPropertyKeys(tpl.TemplateTableID, changedProps); err != nil {
				return nil, err
			}
		}
		if changedKeys["colorCode"] && payload.ColorCode != nil {
			rawCC, ok := parseStrictPropInt(payload.Properties["colorCode"])
			if !ok || rawCC != *payload.ColorCode {
				return nil, fmt.Errorf("colorCode (%d) không khớp với properties.colorCode (%v)", *payload.ColorCode, payload.Properties["colorCode"])
			}
		}
		if changedKeys["upgradeNum"] && payload.StarLevel != nil {
			rawUp, ok := parseStrictPropInt(payload.Properties["upgradeNum"])
			if !ok || rawUp != *payload.StarLevel {
				return nil, fmt.Errorf("starLevel (%d) không khớp với properties.upgradeNum (%v)", *payload.StarLevel, payload.Properties["upgradeNum"])
			}
		}
		if changedKeys["preNameType"] && payload.PreNameType != nil {
			rawPre, ok := parseStrictPropInt(payload.Properties["preNameType"])
			if !ok || rawPre != *payload.PreNameType {
				return nil, fmt.Errorf("preNameType (%d) không khớp với properties.preNameType (%v)", *payload.PreNameType, payload.Properties["preNameType"])
			}
		}
		if changedKeys["color"] && payload.Properties["color"] != nil {
			rawC, ok := parseStrictPropInt(payload.Properties["color"])
			if !ok {
				return nil, fmt.Errorf("properties.color phải là số nguyên")
			}
			effCC := target.ColorCode
			if payload.ColorCode != nil {
				effCC = *payload.ColorCode
			} else if changedKeys["colorCode"] {
				if parsedCC, okCC := parseStrictPropInt(payload.Properties["colorCode"]); okCC {
					effCC = parsedCC
				}
			}
			wantC := displayColorForTemplate(tpl, effCC)
			if rawC != wantC {
				return nil, fmt.Errorf("properties.color (%d) không khớp với colorCode (%d, mong đợi %d)", rawC, effCC, wantC)
			}
		}
	}

	colorChanged := payload.ColorCode != nil || changedKeys["colorCode"]
	wingColorLowerCheck := tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind && colorChanged
	if payload.Properties != nil || wingColorLowerCheck {
		merged := make(map[string]interface{}, len(target.Properties)+len(payload.Properties))
		for k, v := range target.Properties {
			merged[k] = v
		}
		if payload.Properties != nil && payload.ReplaceProperties {
			for k := range merged {
				if _, stillPresent := payload.Properties[k]; !stillPresent {
					delete(merged, k)
				}
			}
		}
		for k, v := range payload.Properties {
			if v == nil {
				delete(merged, k)
			} else {
				merged[k] = normalizeRawPropertyValue(k, v)
			}
		}
		if payload.ColorCode != nil {
			merged["colorCode"] = *payload.ColorCode
			merged["color"] = displayColorForTemplate(tpl, *payload.ColorCode)
		}
		if payload.StarLevel != nil {
			merged["upgradeNum"] = *payload.StarLevel
		}
		if payload.PreNameType != nil {
			merged["preNameType"] = *payload.PreNameType
		}
		validationKeys := changedKeys
		if wingColorLowerCheck {
			validationKeys = make(map[string]bool, len(changedKeys)+1)
			for k, v := range changedKeys {
				validationKeys[k] = v
			}
			validationKeys["holeNum"] = true
		}
		if err := validateAdminItemProperties(tpl, merged, validationKeys, tplProv); err != nil {
			return nil, err
		}
	}
	return changedKeys, nil
}

func buildAdminSendItemNotice(tpl *adminSendItemTemplate, grantedCount, colorCode int, preNameType interface{}) map[string]interface{} {
	tableType := domainitem.TableItemInstance
	noticeColor := domainitem.PopupNoticeColor(tpl.ItemType, colorCode)
	displayName := tpl.Name
	if tpl.TemplateTableID == 19 {
		tableType = domainitem.TableEquiptInstance
		if tpl.Kind == domainitem.WingKind {
			noticeColor = domainitem.ClampWingColor(colorCode)
		} else {
			displayName = domainitem.FormatEquipmentDisplayNameWithCurrentForKind(tpl.Name, preNameType, colorCode, tpl.Kind)
		}
	}
	return domainitem.BuildAddItemNotice(tpl.ItemID, grantedCount, grantedCount, noticeColor, tableType, displayName, tpl.Kind)
}

func formatExpiryTimestampLabel(raw interface{}) string {
	ms, ok := appitem.ParseInstanceExpiryMs(map[string]interface{}{"t": raw})
	if !ok || ms <= 0 {
		return ""
	}
	return strconv.FormatInt(ms, 10)
}
