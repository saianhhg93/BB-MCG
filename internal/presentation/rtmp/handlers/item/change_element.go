// Open-sourced by BaoLT

// "Đổi ng.tố" page: changeElement(equSlotId, materialRef, tempBagFlag) pays one level 5 or better material and 30000
// silver for another element, sureChangeElement(1 or -1) applies or drops it (EQUIPTFUNCPANEL_S[51]).
// H5 answers with (material slot, element) or (-1, -1): the element decides, a temporary bag slot can be 0.
package item

import (
	"math/rand"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	changeElementMoneyCost     int64 = 30000
	changeElementMaterialLevel       = 5
)

type pendingElement struct {
	equipmentID int64
	element     int
}

func changeElementRoll(currentElement int) int {
	for {
		if e := rand.Intn(6) + 1; e != currentElement {
			return e
		}
	}
}

func (h *Handler) ChangeElement(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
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
	material := table.recipeMaterial(request.ref, int(tpl.RequireItem1), changeElementMaterialLevel)
	if material == nil {
		h.notify(ctx, noticeCraftWrongItems)
		return fail, nil
	}
	if !table.take(material.ID, 1) || !table.payMoney(changeElementMoneyCost) {
		return fail, nil
	}
	current := changeSoulPropertyInt(gear.Properties["element"])
	rolled := changeElementRoll(current)
	h.pendingElements.put(table.charID, pendingElement{equipmentID: gear.ID, element: rolled})
	table.finish(nil)
	h.logger.Info("ChangeElement: preview", zap.Int64("char_id", table.charID), zap.Int64("equip_id", gear.ID), zap.Int("from", current), zap.Int("to", rolled))

	return map[string]interface{}{
		"f":  true,
		"ii": float64(request.ref.idx),
		"n":  float64(table.ledger.Left(material.ID)),
		"e":  rolled,
		"b":  current,
		"ei": rolled,
	}, nil
}

func (h *Handler) SureChangeElement(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) >= 2 {
		args = args[1:]
	}
	charID, accepted, err := sureDecision(ctx, args)
	if err != nil {
		return nil, err
	}
	refused := map[string]interface{}{"f": "false"}
	pending, ok := h.pendingElements.take(charID)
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
	gear.Properties["element"] = pending.element
	if !table.save(gear) {
		return refused, nil
	}
	table.finish(gear)
	return map[string]interface{}{"f": "true", "e": pending.element}, nil
}
