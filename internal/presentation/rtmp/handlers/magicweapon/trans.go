// Open-sourced by BaoLT
// MWTrans(target, source, stone, password): both clients put "Thần khí mục tiêu" (slot MWTransFrom) first.
package magicweapon

import (
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) MWTrans(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 3)
	if !ok || len(args) < 4 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	if !h.passwordOK(ctx, args[3]) {
		return map[string]interface{}{"succ": false}, nil
	}
	out, err := h.mwService.Transfer(ctx.Context, charID, ids[0], ids[1], ids[2])
	if err != nil {
		h.refuse(ctx, "MWTrans", out, err)
		return map[string]interface{}{"succ": false}, nil
	}
	h.push(ctx, out)
	return map[string]interface{}{"succ": true, "msg": "Hoán chuyển thành công", "num": out.StoneLeft}, nil
}
