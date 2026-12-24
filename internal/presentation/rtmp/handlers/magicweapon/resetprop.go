// Open-sourced by BaoLT
package magicweapon

import (
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

const tableEquiptInstance = 18

func (h *Handler) QueryMWResetPropMax(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	hp, speed, err := h.mwService.ResetPropMax(ctx.Context, charID, ids[0])
	if err != nil {
		return map[string]interface{}{"succ": false}, nil
	}
	return map[string]interface{}{"succ": true, "maxMainPropNum1": hp, "maxMainPropNum2": speed}, nil
}

func (h *Handler) MagicWeaponResetProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 2)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	preview, out, err := h.mwService.ResetProp(ctx.Context, charID, ids[0], ids[1])
	if err != nil {
		h.refuse(ctx, "magicWeaponResetProp", out, err)
		return map[string]interface{}{"succ": false}, nil
	}
	h.push(ctx, out)
	_ = ctx.Connection.SendCallback("onMagicWeaponResetProp", map[string]interface{}{
		"type":            tableEquiptInstance,
		"itemId":          preview.ItemID,
		"newMainPropNum1": preview.NewHP,
		"oldMainPropNum1": preview.OldHP,
		"newMainPropNum2": preview.NewSpd,
		"oldMainPropNum2": preview.OldSpd,
	})
	return map[string]interface{}{"succ": true, "num": out.StoneLeft}, nil
}

func (h *Handler) ApplyMWResetProp(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok {
		return nil, pkgerrors.ErrUnauthorized
	}
	preview, out, err := h.mwService.ApplyReset(ctx.Context, charID)
	if err != nil {
		h.refuse(ctx, "applyMWResetProp", out, err)
		return nil, nil
	}
	if preview == nil {
		return nil, nil
	}
	h.push(ctx, out)
	_ = ctx.Connection.SendCallback("updateMWResetView", map[string]interface{}{
		"itemId":       preview.ItemID,
		"mainPropNum1": preview.NewHP,
		"mainPropNum2": preview.NewSpd,
	})
	return nil, nil
}
