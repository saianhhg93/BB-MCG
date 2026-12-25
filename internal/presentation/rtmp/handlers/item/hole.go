// Open-sourced by BaoLT

// "Đục lỗ" page: getHoleNum and holeDig(diamondSlotId, equSlotId). Only bound gear can be drilled, every hole needs the
// diamond of its grade (EQUIPTFUNCPANEL_S[46]: level 1 for holes 1-2 up to level 5 for holes 9-10) and never fails.
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	noticeHoleNeedBound = "Chỉ có trang bị khóa mới có thể đục lỗ!"
	noticeHoleDiamond   = "Kim cương không đúng cấp yêu cầu!"
	noticeHoleFull      = "Số lỗ đã đạt giới hạn!"
)

func (h *Handler) GetHoleNum(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	equSlotID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	it, err := h.itemService.GetItemByID(ctx.Context, characterID, equSlotID)
	if err != nil || it == nil || !it.IsEquipment() || !it.IsBound {
		return map[string]interface{}{"holeNum": 0, "flag": false}, nil
	}
	if domainmw.IsMWTemplate(h.itemService.GetEquipmentTemplate(it.TemplateID)) {
		return map[string]interface{}{"holeNum": 0, "flag": false}, nil
	}
	return map[string]interface{}{"holeNum": appitem.GetDrilledHoleCount(it.Properties), "flag": true}, nil
}

func (h *Handler) HoleDig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	diamondID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	equipID, ok := parseFlexibleInt64(args[1])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	refused := map[string]interface{}{"flag": false}
	refuse := func(notice string) (interface{}, error) {
		h.notify(ctx, notice)
		return refused, nil
	}
	gear, tpl := table.gear(equipID)
	diamond := table.material(craftMaterialRef{idx: diamondID})
	if gear == nil || diamond == nil || !appitem.IsRemodelGear(tpl) || !h.itemService.IsDiamondItem(diamond.TemplateID) {
		return refuse(noticeCraftWrongItems)
	}
	if !gear.IsBound {
		return refuse(noticeHoleNeedBound)
	}
	limit := int(tpl.HoleNum)
	if limit <= 0 || limit > appitem.MaxHoles {
		limit = appitem.MaxHoles
	}
	hole := appitem.GetNextUndrilledSlot(gear.Properties)
	if hole < 1 || appitem.GetTotalDrilledSlots(gear.Properties) >= limit {
		return refuse(noticeHoleFull)
	}
	if diamond.ColorCode < appitem.RequiredDiamondColorForSlot(hole) {
		return refuse(noticeHoleDiamond)
	}

	gear.Properties["t"+strconv.Itoa(hole)] = 0
	if !table.take(diamond.ID, 1) || !table.payMoney(appitem.HoleDigCost) || !table.save(gear) {
		return refused, nil
	}
	left := table.ledger.Left(diamond.ID)
	table.finish(gear)
	h.logger.Info("HoleDig: hole opened", zap.Int64("char_id", table.charID), zap.Int64("equip_id", equipID), zap.Int("hole", hole))

	return map[string]interface{}{
		"equSlotId":     float64(equipID),
		"diamondSlotId": float64(diamondID),
		"num":           float64(left),
		"flag":          true,
	}, nil
}
