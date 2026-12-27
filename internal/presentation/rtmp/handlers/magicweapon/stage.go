// Open-sourced by BaoLT
package magicweapon

import (
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) MagicWeaponStage(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 2)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	res, err := h.mwService.Stage(ctx.Context, charID, ids[0], ids[1])
	if err != nil {
		h.refuse(ctx, "magicWeaponStage", res.Outcome, err)
		return nil, nil
	}
	h.push(ctx, res.Outcome)
	text := "Bổ sung năng lượng thất bại, tỉ lệ thành công lần sau tăng lên!"
	if res.Calibrated {
		text = "Đã đưa Thần khí về đúng mốc, lần sau sẽ tính phí như hiển thị."
	} else if res.Success {
		text = "Bổ sung năng lượng thành công!"
	}
	return map[string]interface{}{
		"msg":      text,
		"update":   true,
		"itemId":   res.Gear.ID,
		"flagStr":  res.FlagStr,
		"propNum1": domainmw.PropInt(res.Gear, domainmw.PropKeyMainPropNum1),
		"propNum2": domainmw.PropInt(res.Gear, domainmw.PropKeyMainPropNum2),
		"num":      res.StoneLeft,
	}, nil
}
