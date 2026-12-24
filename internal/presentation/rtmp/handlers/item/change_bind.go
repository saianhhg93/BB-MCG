// Open-sourced by BaoLT

// "Đổi khóa" page: changeBind(equSlotId, materialRef, tempBagFlag) pays one level 5 or better material and 30000 silver
// for new bound stats, sureChangeBind(1 or -1) applies or drops them (EQUIPTFUNCPANEL_S[57]).
package item

import (
	"math/rand"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	changeBindMoneyCost     int64 = 30000
	changeBindMaterialLevel       = 5
)

type pendingBind struct {
	equipmentID int64
	bind1       int
	bind2       int
}

func changeBindRollValue(maxVal int) int {
	if maxVal <= 0 {
		return 0
	}
	return rand.Intn(maxVal) + 1
}

func sureDecision(ctx *rtmp.RPCContext, args []interface{}) (charID int64, accepted bool, err error) {
	if len(args) < 1 {
		return 0, false, pkgerrors.ErrInvalidArgs
	}
	decision, ok := parseFlexibleInt64(args[0])
	if !ok {
		return 0, false, pkgerrors.ErrInvalidArgs
	}
	charID, err = strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false, pkgerrors.ErrUnauthorized
	}
	return charID, decision > 0, nil
}

func (h *Handler) ChangeBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	request, ok := parseChangeRequest(args)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	fail := map[string]interface{}{"f": false}
	gear, tpl, notice := table.boundGear(request.equipID, 0)
	if notice != "" {
		h.notify(ctx, notice)
		return fail, nil
	}
	material := table.recipeMaterial(request.ref, int(tpl.RequireItem2), changeBindMaterialLevel)
	if material == nil || tpl.BindPropNum < 1 {
		h.notify(ctx, noticeCraftWrongItems)
		return fail, nil
	}
	if !table.take(material.ID, 1) || !table.payMoney(changeBindMoneyCost) {
		return fail, nil
	}
	rolled := pendingBind{
		equipmentID: gear.ID,
		bind1:       changeBindRollValue(int(tpl.BindPropNum)),
		bind2:       changeBindRollValue(int(tpl.BindPropNum)),
	}
	h.pendingBinds.put(table.charID, rolled)
	table.finish(nil)
	h.logger.Info("ChangeBind: preview", zap.Int64("char_id", table.charID), zap.Int64("equip_id", gear.ID), zap.Int("bind1", rolled.bind1), zap.Int("bind2", rolled.bind2))

	return map[string]interface{}{
		"f":         true,
		"ii":        float64(request.ref.idx),
		"n":         float64(table.ledger.Left(material.ID)),
		"b1":        changeSoulPropertyInt(gear.Properties["bindMainPropNum1"]),
		"b11":       rolled.bind1,
		"b2":        changeSoulPropertyInt(gear.Properties["bindMainPropNum2"]),
		"b12":       rolled.bind2,
		"mainProp1": int(tpl.MainProp1),
		"mainProp2": int(tpl.MainProp2),
	}, nil
}

func (h *Handler) SureChangeBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, accepted, err := sureDecision(ctx, args)
	if err != nil {
		return nil, err
	}
	refused := map[string]interface{}{"f": "false"}
	pending, ok := h.pendingBinds.take(charID)
	if !ok || !accepted {
		return refused, nil
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	gear, _ := table.gear(pending.equipmentID)
	if gear == nil {
		return refused, nil
	}
	gear.Properties["bindMainPropNum1"] = pending.bind1
	gear.Properties["bindMainPropNum2"] = pending.bind2
	if !table.save(gear) {
		return refused, nil
	}
	table.finish(gear)
	return map[string]interface{}{"f": "sure", "b1": pending.bind1, "b2": pending.bind2}, nil
}
