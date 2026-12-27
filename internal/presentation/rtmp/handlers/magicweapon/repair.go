// Open-sourced by BaoLT
package magicweapon

import (
	"fmt"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) MagicWeaponRepair(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 2)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	out, err := h.mwService.Repair(ctx.Context, charID, ids[0], ids[1])
	if err != nil {
		h.refuse(ctx, "magicWeaponRepair", out, err)
		return nil, nil
	}
	h.push(ctx, out)
	return map[string]interface{}{"succ": true, "num": out.StoneLeft}, nil
}

func (h *Handler) MagicWeaponAllRepair(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 2 {
		return nil, nil
	}
	done, missing := h.mwService.RepairAll(ctx.Context, charID, unwrapInt64Array(args[0]), unwrapInt64Array(args[1]))
	for _, out := range done {
		h.push(ctx, out)
	}
	if missing > 0 {
		h.notify(ctx, fmt.Sprintf("Không đủ đá, còn %d Thần khí chưa sửa.", missing))
	}
	return nil, nil
}

func (h *Handler) MagicWeaponAutoRepair(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 2)
	if !ok {
		return nil, nil
	}
	out, err := h.mwService.Repair(ctx.Context, charID, ids[0], ids[1])
	if err != nil {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onChangeEquiptInst", h.itemDTO(out.Gear))
	}
	h.push(ctx, out)
	return nil, nil
}

func unwrapInt64Array(arg interface{}) []int64 {
	if arg == nil {
		return nil
	}
	if arr, ok := arg.([]interface{}); ok {
		out := make([]int64, 0, len(arr))
		for _, v := range arr {
			if n, ok := parseFlexibleInt64(v); ok {
				out = append(out, n)
			}
		}
		return out
	}
	if m, ok := arg.(map[string]interface{}); ok {
		out := make([]int64, 0, len(m))
		for _, v := range m {
			if n, ok := parseFlexibleInt64(v); ok {
				out = append(out, n)
			}
		}
		return out
	}
	return nil
}
