// Open-sourced by BaoLT
package magicweapon

import (
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

const tableItemInstance = 28

func (h *Handler) MagicWeaponResolve(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok || len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	refused := map[string]interface{}{"succ": false}
	if !h.passwordOK(ctx, args[1]) {
		return refused, nil
	}
	pack := false
	if len(args) >= 3 {
		kind, _ := parseFlexibleInt64(args[2])
		pack = kind == 1
	}
	res, err := h.mwService.Resolve(ctx.Context, charID, ids[0], pack)
	if err != nil {
		h.refuse(ctx, "magicWeaponResolve", res.Outcome, err)
		return refused, nil
	}
	h.push(ctx, res.Outcome)
	return map[string]interface{}{
		"succ":         true,
		"type":         tableItemInstance,
		"giid":         res.TemplateID,
		"stackNum":     res.Count,
		"temp_quality": 0,
	}, nil
}
