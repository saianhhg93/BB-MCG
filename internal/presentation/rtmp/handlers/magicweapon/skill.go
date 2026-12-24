// Open-sourced by BaoLT
package magicweapon

import (
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) GetMWSkills(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	skills, err := h.mwService.Skills(ctx.Context, charID, ids[0])
	if err != nil {
		return map[string]interface{}{}, nil
	}
	out := make(map[string]interface{}, len(skills))
	for position, id := range skills {
		out[position] = id
	}
	return out, nil
}

func (h *Handler) MagicWeaponResetSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 3)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	skill, out, err := h.mwService.ResetSkill(ctx.Context, charID, ids[0], ids[1], int(ids[2]))
	if err != nil {
		h.refuse(ctx, "magicWeaponResetSkill", out, err)
		return nil, nil
	}
	h.push(ctx, out)
	return map[string]interface{}{"succ": true, "num": out.StoneLeft, "sid": skill}, nil
}
