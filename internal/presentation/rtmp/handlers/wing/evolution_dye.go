// Wing evolution, visual form switching, and dye recoloring RTMP handlers.
package wing

import (
	"errors"

	appwing "mcgame-server/internal/application/wing"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) ShowNewWingPro(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil {
		return nil, nil
	}
	payload, opErr := h.wingService.ShowNewWingPro(ctx.Context, charID)
	if opErr != nil {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onShowNewWingPro", payload)
	}
	h.pushWingStatRefresh(ctx, charID)
	return nil, nil
}

func (h *Handler) NewWingAdvanced(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil {
		return nil, nil
	}
	useCrit := false
	mode := 1
	if len(args) >= 1 {
		useCrit = toBoolArg(args[0])
	}
	if len(args) >= 2 {
		if m, ok := toIntArg(args[1]); ok && m > 0 {
			mode = m
		}
	}
	payload, opErr := h.wingService.NewWingAdvanced(ctx.Context, charID, useCrit, mode)
	if opErr != nil {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onShowNewWingPro", payload)
	}
	h.pushWingStatRefresh(ctx, charID)
	return nil, nil
}

func (h *Handler) ChangeWingRes(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"flag": false}, nil
	}
	formIndex, ok := toIntArg(args[0])
	if !ok {
		return map[string]interface{}{"flag": false}, nil
	}
	res, newRes, opErr := h.wingService.ChangeWingRes(ctx.Context, charID, formIndex)
	if opErr != nil {
		return map[string]interface{}{"flag": false}, nil
	}
	if newRes > 0 {
		h.broadcastWingOn(ctx, charID, newRes)
	}
	return res, nil
}

func (h *Handler) ChangeWingColor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil {
		return nil, nil
	}
	dyeType := 0
	if len(args) >= 1 {
		dyeType, _ = toIntArg(args[0])
	}
	picks, opErr := h.wingService.ChangeWingColor(ctx.Context, charID, dyeType)
	if errors.Is(opErr, appwing.ErrWingNoDye) && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", opErr.Error())
	}
	if opErr != nil || ctx.Connection == nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("showWingColorPanel", picks)
	return nil, nil
}

func (h *Handler) ChangeRMBWingColor(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil {
		return nil, nil
	}
	picks, opErr := h.wingService.ChangeRMBWingColor(ctx.Context, charID)
	if opErr != nil || ctx.Connection == nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("showWingColorPanel", picks)
	return nil, nil
}

func (h *Handler) OnSureChangeWingColor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return false, nil
	}
	colorStr := toStringArg(args[0])
	applied, newRes, opErr := h.wingService.OnSureChangeWingColor(ctx.Context, charID, colorStr)
	if opErr != nil {
		return false, nil
	}
	if applied && newRes > 0 {
		h.broadcastWingOn(ctx, charID, newRes)
	}
	return applied, nil
}
