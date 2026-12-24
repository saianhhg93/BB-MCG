// Open-sourced by BaoLT
package magicweapon

import (
	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) GetSpiritRequire(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	value, err := h.mwService.GetSpiritRequire(ctx.Context, charID, ids[0])
	if err != nil {
		return nil, nil
	}
	return map[string]interface{}{"value": value}, nil
}

func (h *Handler) MWeaponUpgrade(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	out, err := h.mwService.Upgrade(ctx.Context, charID, ids[0])
	if err != nil {
		return map[string]interface{}{
			"succ":     false,
			"failType": appmw.UpgradeFailType(err),
			"msg":      appitem.RefusalText(err, "Thăng cấp thất bại"),
		}, nil
	}
	h.push(ctx, out)
	resp := map[string]interface{}{
		"succ":  true,
		"level": out.Gear.StarLevel,
		"color": domainitem.EquipmentDisplayColorFromColorCode(out.Gear.ColorCode),
	}
	if next := domainmw.SpiritToNext(out.Gear.StarLevel); next > 0 {
		resp["require"] = next
	}
	return resp, nil
}
