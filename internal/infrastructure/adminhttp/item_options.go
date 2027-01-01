// Admin send-item option validation and shared property validator for send_item and update_item.
package adminhttp

import (
	"fmt"
	"strings"

	appwing "mcgame-server/internal/application/wing"
	domainitem "mcgame-server/internal/domain/item"
)

func validateAdminSendItemOptions(tpl *adminSendItemTemplate, opts *adminSendItemOptions, tplProv ItemTemplateProvider) error {
	if opts == nil {
		return nil
	}
	if _, _, err := resolveRawColorAndStar(opts); err != nil {
		return err
	}
	if opts.Color != nil && (*opts.Color < 0 || *opts.Color > 5) {
		return fmt.Errorf("color=%d phải trong khoảng 0-5", *opts.Color)
	}
	if opts.PreNameType != nil && (*opts.PreNameType < 0 || *opts.PreNameType > 5) {
		return fmt.Errorf("preNameType=%d phải trong khoảng 0-5", *opts.PreNameType)
	}

	effColor := effectiveColorForOptions(tpl, opts)
	if opts.StrengthenLevel != nil {
		maxStar := maxStarForKind(tpl.Kind)
		if tpl.TemplateTableID != 19 {
			maxStar = 0
		}
		if *opts.StrengthenLevel < 0 || *opts.StrengthenLevel > maxStar {
			if maxStar == 0 {
				return fmt.Errorf("strengthenLevel=%d không áp dụng cho loại vật phẩm này (chỉ nhận 0)", *opts.StrengthenLevel)
			}
			return fmt.Errorf("strengthenLevel=%d phải trong khoảng 0-%d", *opts.StrengthenLevel, maxStar)
		}
	}

	if opts.Element != nil {
		allowElem := tpl.TemplateTableID == 19 && (isStandardEquipKind(tpl.Kind) || tpl.Kind == 9)
		if *opts.Element < 0 || *opts.Element > 6 {
			return fmt.Errorf("element=%d phải trong khoảng 0-6", *opts.Element)
		}
		if !allowElem && *opts.Element != 0 {
			return fmt.Errorf("element=%d không áp dụng cho loại vật phẩm này (chỉ nhận 0)", *opts.Element)
		}
	}

	if opts.HoleNum != nil {
		if tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
			if !isValidWingHoleNum(*opts.HoleNum, effColor) {
				return fmt.Errorf("lỗ cánh (holeNum=%d) không hợp lệ cho cánh màu %d (tối đa %d, mở xen kẽ)", *opts.HoleNum, effColor, appwing.MaxWingHoleNum(effColor))
			}
		} else if tpl.TemplateTableID == 19 && isStandardEquipKind(tpl.Kind) {
			limit := equipHoleLimit(tpl)
			if *opts.HoleNum < 0 || *opts.HoleNum > limit {
				return fmt.Errorf("holeNum=%d phải trong khoảng 0-%d", *opts.HoleNum, limit)
			}
		} else if *opts.HoleNum != 0 {
			return fmt.Errorf("holeNum=%d không áp dụng cho loại vật phẩm này (chỉ nhận 0)", *opts.HoleNum)
		}
	}

	if len(opts.Gems) > 0 {
		if tpl.TemplateTableID != 19 || !isStandardEquipKind(tpl.Kind) {
			return fmt.Errorf("gems chỉ áp dụng cho trang bị thường (kind 1-4)")
		}
		limit := equipHoleLimit(tpl)
		if opts.HoleNum != nil && *opts.HoleNum < len(opts.Gems) {
			return fmt.Errorf("số ngọc (%d) vượt quá số lỗ (%d)", len(opts.Gems), *opts.HoleNum)
		}
		if len(opts.Gems) > limit {
			return fmt.Errorf("số ngọc (%d) vượt quá giới hạn lỗ (%d)", len(opts.Gems), limit)
		}
		for _, gemID := range opts.Gems {
			gemTpl := tplProv.GetItemTemplate(gemID)
			if gemTpl == nil || int(gemTpl.Type) != 503 {
				return fmt.Errorf("ngọc itemId=%d không tồn tại hoặc không phải bảo thạch (type 503)", gemID)
			}
		}
	}

	if opts.Maker != nil {
		if err := validateMakerString(*opts.Maker); err != nil {
			return err
		}
	}

	bindLimit := tpl.BindPropNum
	if tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
		bindLimit = domainitem.WingMaxBindPercent
	}
	for _, entry := range []struct {
		name string
		val  *int
	}{{"bindMainPropNum1", opts.BindMainPropNum1}, {"bindMainPropNum2", opts.BindMainPropNum2}} {
		if entry.val == nil {
			continue
		}
		if tpl.TemplateTableID != 19 {
			if *entry.val != 0 {
				return fmt.Errorf("%s=%d không áp dụng cho vật phẩm bảng 29 (chỉ nhận 0)", entry.name, *entry.val)
			}
			continue
		}
		if *entry.val < 0 || *entry.val > bindLimit {
			return fmt.Errorf("%s=%d phải trong khoảng 0-%d", entry.name, *entry.val, bindLimit)
		}
	}

	for _, line := range opts.PropLines {
		if line.Slot == "active" {
			if err := validateSoulPair(tpl, line.Type, line.Value); err != nil {
				return err
			}
		}
	}

	if opts.WingLevel != nil {
		if tpl.TemplateTableID != 19 || tpl.Kind != domainitem.WingKind {
			if *opts.WingLevel != 0 {
				return fmt.Errorf("wingLevel=%d chỉ áp dụng cho cánh (kind 13)", *opts.WingLevel)
			}
		} else {
			if *opts.WingLevel < 0 || *opts.WingLevel > 10 {
				return fmt.Errorf("wingLevel=%d phải trong khoảng 0-10", *opts.WingLevel)
			}
			if *opts.WingLevel > 0 && effColor < adminWingMinLvlColor {
				return fmt.Errorf("cấp cánh wingLevel=%d yêu cầu màu cánh từ tím trở lên (color >= 3)", *opts.WingLevel)
			}
			if opts.Flag != nil && strings.TrimSpace(*opts.Flag) != "" {
				return fmt.Errorf("không được gửi đồng thời wingLevel và flag")
			}
		}
	}

	if err := validateFlagJSONObject("flag", ptrStrValue(opts.Flag)); err != nil {
		return err
	}
	if err := validateFlagJSONObject("flag2", ptrStrValue(opts.Flag2)); err != nil {
		return err
	}
	if err := validateFlagJSONObject("flag3", ptrStrValue(opts.Flag3)); err != nil {
		return err
	}

	if opts.ExpiresInMinutes != nil {
		if *opts.ExpiresInMinutes < 0 || *opts.ExpiresInMinutes > adminMaxExpiryMinutes {
			return fmt.Errorf("expiresInMinutes=%d phải trong khoảng 0-%d", *opts.ExpiresInMinutes, adminMaxExpiryMinutes)
		}
		if opts.RawProperties != nil {
			if _, hasT := opts.RawProperties["t"]; hasT {
				return fmt.Errorf("không được gửi đồng thời expiresInMinutes và rawProperties.t")
			}
		}
		if tpl.TemplateTableID == 29 && *opts.ExpiresInMinutes > 0 && tpl.MaxStack > 1 && tpl.TemplateT <= 0 {
			return fmt.Errorf("vật phẩm xếp chồng (maxStack=%d) không thể đặt hạn dùng riêng", tpl.MaxStack)
		}
	}

	if len(opts.RawProperties) > 0 {
		if err := validateRawPropertyKeys(tpl.TemplateTableID, opts.RawProperties); err != nil {
			return err
		}
	}
	return nil
}

func validateAdminItemProperties(tpl *adminSendItemTemplate, props map[string]interface{}, changedKeys map[string]bool, tplProv ItemTemplateProvider) error {
	if props == nil {
		return nil
	}
	shouldCheck := func(key string) bool {
		return changedKeys == nil || changedKeys[key]
	}

	effColor := tpl.ColorCode
	if rawCC, exists := props["colorCode"]; exists && rawCC != nil {
		cc, ok := parseStrictPropInt(rawCC)
		if !ok {
			if shouldCheck("colorCode") {
				return fmt.Errorf("colorCode=%v phải là số nguyên", rawCC)
			}
		} else {
			maxCC := 5
			if tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
				maxCC = domainitem.WingMaxColor
			}
			isTplDefault := changedKeys == nil && cc == tpl.ColorCode
			if shouldCheck("colorCode") && !isTplDefault && (cc < 0 || cc > maxCC) {
				return fmt.Errorf("colorCode=%d phải trong khoảng 0-%d", cc, maxCC)
			}
			effColor = cc
		}
	}

	if rawColor, exists := props["color"]; exists && rawColor != nil && shouldCheck("color") {
		c, ok := parseStrictPropInt(rawColor)
		maxColor := 4
		if isMaterialItemTemplate(tpl) {
			maxColor = 5
		}
		isTplDefault := changedKeys == nil && ok && c == displayColorForTemplate(tpl, tpl.ColorCode)
		if !isTplDefault && (!ok || c < 0 || c > maxColor) {
			return fmt.Errorf("color=%v phải trong khoảng 0-%d", rawColor, maxColor)
		}
	}

	if rawPre, exists := props["preNameType"]; exists && rawPre != nil && shouldCheck("preNameType") {
		pre, ok := parseStrictPropInt(rawPre)
		isTplDefault := changedKeys == nil && ok && pre == domainitem.EquipmentPrefixTypeFromColorCode(tpl.ColorCode)
		if !isTplDefault && (!ok || pre < 0 || pre > 5) {
			return fmt.Errorf("preNameType=%v phải trong khoảng 0-5", rawPre)
		}
	}

	if rawUp, exists := props["upgradeNum"]; exists && rawUp != nil && shouldCheck("upgradeNum") {
		up, ok := parseStrictPropInt(rawUp)
		maxStar := 0
		if tpl.TemplateTableID == 19 {
			maxStar = maxStarForKind(tpl.Kind)
		}
		if !ok || up < 0 || up > maxStar {
			return fmt.Errorf("upgradeNum=%v phải trong khoảng 0-%d", rawUp, maxStar)
		}
	}

	if rawElem, exists := props["element"]; exists && rawElem != nil && shouldCheck("element") {
		elem, ok := parseStrictPropInt(rawElem)
		if !ok || elem < 0 || elem > 6 {
			return fmt.Errorf("element=%v phải trong khoảng 0-6", rawElem)
		}
		if (tpl.TemplateTableID != 19 || (!isStandardEquipKind(tpl.Kind) && tpl.Kind != 9)) && elem != 0 {
			return fmt.Errorf("element=%d không áp dụng cho loại vật phẩm này (chỉ nhận 0)", elem)
		}
	}

	effHoleNum := tpl.HoleNum
	checkSockets := changedKeys == nil || shouldCheck("holeNum")
	if rawHole, exists := props["holeNum"]; exists && rawHole != nil {
		hole, ok := parseStrictPropInt(rawHole)
		if !ok {
			if shouldCheck("holeNum") {
				return fmt.Errorf("holeNum=%v phải là số nguyên", rawHole)
			}
		} else {
			isTplDefault := changedKeys == nil && hole == tpl.HoleNum
			if shouldCheck("holeNum") && !isTplDefault {
				if tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
					if !isValidWingHoleNum(hole, effColor) {
						return fmt.Errorf("lỗ cánh (holeNum=%d) không hợp lệ cho cánh màu %d (tối đa %d, mở xen kẽ)", hole, effColor, appwing.MaxWingHoleNum(effColor))
					}
				} else if tpl.TemplateTableID == 19 && isStandardEquipKind(tpl.Kind) {
					limit := equipHoleLimit(tpl)
					if hole < 0 || hole > limit {
						return fmt.Errorf("holeNum=%d phải trong khoảng 0-%d", hole, limit)
					}
				} else if hole != 0 {
					return fmt.Errorf("holeNum=%d không áp dụng cho loại vật phẩm này (chỉ nhận 0)", hole)
				}
			}
			effHoleNum = hole
		}
	}

	for idx := 1; idx <= 10; idx++ {
		if shouldCheck(fmt.Sprintf("t%d", idx)) {
			checkSockets = true
			break
		}
	}
	if checkSockets && tpl.TemplateTableID == 19 {
		if err := validateEquipSockets(tpl, props, changedKeys, effHoleNum, effColor, tplProv); err != nil {
			return err
		}
	}

	bindLimit := tpl.BindPropNum
	if tpl.TemplateTableID == 19 && tpl.Kind == domainitem.WingKind {
		bindLimit = domainitem.WingMaxBindPercent
	}
	for _, key := range []string{"bindMainPropNum1", "bindMainPropNum2"} {
		if rawBind, exists := props[key]; exists && rawBind != nil && shouldCheck(key) {
			bv, ok := parseStrictPropInt(rawBind)
			isTplDefault := changedKeys == nil && bv == tpl.BindPropNum
			if !ok {
				return fmt.Errorf("%s=%v phải là số nguyên", key, rawBind)
			}
			if !isTplDefault {
				if tpl.TemplateTableID != 19 && bv != 0 {
					return fmt.Errorf("%s=%d không áp dụng cho vật phẩm bảng 29 (chỉ nhận 0)", key, bv)
				}
				if tpl.TemplateTableID == 19 && (bv < 0 || bv > bindLimit) {
					return fmt.Errorf("%s=%d phải trong khoảng 0-%d", key, bv, bindLimit)
				}
			}
		}
	}

	for _, key := range []string{"mainPropNum1", "mainPropNum2", "propNum1", "propNum2"} {
		if rawNum, exists := props[key]; exists && rawNum != nil && shouldCheck(key) {
			val, ok := parseStrictPropInt(rawNum)
			if !ok || val < 0 {
				return fmt.Errorf("%s=%v phải là số nguyên không âm", key, rawNum)
			}
		}
	}

	for _, flagKey := range []string{"flag", "flag2", "flag3"} {
		if shouldCheck(flagKey) {
			if err := validateFlagJSONObject(flagKey, props[flagKey]); err != nil {
				return err
			}
		}
	}

	if shouldCheck("maker") {
		if rawMaker, exists := props["maker"]; exists && rawMaker != nil {
			makerStr, ok := rawMaker.(string)
			if !ok {
				return fmt.Errorf("maker phải là chuỗi")
			}
			if err := validateMakerString(makerStr); err != nil {
				return err
			}
		}
	}

	if shouldCheck("activeProp") || shouldCheck("activePropNum") {
		ap, hasAP := props["activeProp"]
		apn, hasAPN := props["activePropNum"]
		if hasAP || hasAPN {
			soulType, _ := parseStrictPropInt(ap)
			soulVal, _ := parseStrictPropInt(apn)
			isTplDefault := changedKeys == nil && soulType == tpl.ActiveProp && soulVal == tpl.ActivePropNum
			if !isTplDefault {
				if err := validateSoulPair(tpl, soulType, soulVal); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
