// Open-sourced by BaoLT

// "Thăng cấp" page: changeLevel({e, i1, i2, i3}) turns bound purple or better gear into the next tier with the full
// recipe of that tier in materials of one level (4 to 6, orange gear needs 5 or 6) and reqLevel^2*10 silver.
// Rules of EQUIPTFUNCPANEL_S[48]: level 4 costs one star, holes, gems and signature stay. The row keeps its ID, so worn
// gear stays worn and anything that refers to the item keeps working.
package item

import (
	"math"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	changeLevelMoneyMultiplier int64 = 10
	changeLevelMaterialLevel         = 4
	noticeLevelTop                   = "Trang bị này không thể thăng cấp thêm!"
	noticeLevelMaterial              = "Thăng cấp trang bị cần nguyên liệu cấp 4 trở lên!"
)

type changeLevelRequest struct {
	equipmentID int64
	materials   map[int]craftMaterialRef
}

func parseChangeLevelRequest(arg interface{}) (*changeLevelRequest, bool) {
	data, ok := arg.(map[string]interface{})
	if !ok {
		return nil, false
	}

	eRaw, ok := data["e"]
	if !ok {
		return nil, false
	}
	equipID, ok := parseFlexibleInt64Value(eRaw)
	if !ok || equipID <= 0 {
		return nil, false
	}

	refs := make(map[int]craftMaterialRef)
	for slot := 1; slot <= 3; slot++ {
		key := "i" + strconv.Itoa(slot)
		matRaw, exists := data[key]
		if !exists {
			continue
		}
		matMap, ok := matRaw.(map[string]interface{})
		if !ok {
			continue
		}
		idxRaw, ok := matMap["idx"]
		if !ok {
			continue
		}
		idx, ok := parseFlexibleInt64Value(idxRaw)
		if !ok {
			continue
		}
		ref := craftMaterialRef{idx: idx}
		if v, ok := matMap["flag"].(bool); ok {
			ref.tempBagFlag = v
		}
		refs[slot] = ref
	}

	if len(refs) == 0 {
		return nil, false
	}

	return &changeLevelRequest{
		equipmentID: equipID,
		materials:   refs,
	}, true
}

func parseFlexibleInt64Value(v interface{}) (int64, bool) {
	switch typed := v.(type) {
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return 0, false
		}
		return int64(typed), true
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case string:
		n, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}

func (h *Handler) ChangeLevel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	request, ok := parseChangeLevelRequest(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	refuse := func(notice string) (interface{}, error) {
		if notice != "" {
			h.notify(ctx, notice)
		}
		return map[string]interface{}{"f": false}, nil
	}
	gear, tpl, notice := table.boundGear(request.equipmentID, purpleColorCode)
	if notice != "" {
		return refuse(notice)
	}
	next := h.gameData.GetEquipment(int(tpl.NextEquTid))
	if tpl.NextEquTid <= 0 || next == nil {
		return refuse(noticeLevelTop)
	}
	selections, level, notice := table.recipeSelections(next, request.materials)
	if notice != "" {
		return refuse(notice)
	}
	if level < changeLevelMaterialLevel {
		return refuse(noticeLevelMaterial)
	}
	quality, ok := appitem.RemodelQuality(level, changePrefixCurrentQuality(gear, changePrefixCurrentColorCode(gear)), changePrefixRandomPrefixType)
	if !ok {
		return refuse(noticeCraftOrangeGear)
	}
	cost := int64(next.ReqLevel) * int64(next.ReqLevel) * changeLevelMoneyMultiplier
	if !table.takeSelections(selections) || !table.payMoney(cost) {
		return refuse("")
	}

	oldTemplate := gear.TemplateID
	h.itemService.RaiseEquipment(gear, next)
	h.remodelGear(gear, next, quality)
	if level == changeLevelMaterialLevel {
		appitem.SetGearStar(gear, gear.StarLevel-1)
	}
	if !table.save(gear) {
		return refuse("")
	}
	h.dropPendingChanges(table.charID)
	table.finish(gear)
	h.broadcastOrangeEquipmentNotice(table.char.Name, gear)
	h.logger.Info("ChangeLevel: equipment upgraded", zap.Int64("char_id", table.charID), zap.Int64("equip_id", gear.ID),
		zap.Int("from", oldTemplate), zap.Int("to", gear.TemplateID), zap.Int("material_level", level), zap.Int("quality", quality))

	return map[string]interface{}{
		"f":   true,
		"e":   float64(gear.ID),
		"i":   float64(gear.ID),
		"n":   h.itemDTO(gear),
		"sid": float64(gear.CalculateSID()),
	}, nil
}
