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
	outcome, opErr := h.wingService.NewWingAdvanced(ctx.Context, charID, useCrit, mode)
	panel, ok := h.finish(ctx, charID, outcome, opErr, nil).(map[string]interface{})
	if !ok {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onShowNewWingPro", panel)
	_ = ctx.Connection.SendCallback("updateCritItemNum", map[string]interface{}{"num1": panel["num1"], "num2": panel["num2"]})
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
	outcome, opErr := h.wingService.ChangeWingRes(ctx.Context, charID, formIndex)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"flag": false}), nil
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
	picks, outcome, opErr := h.wingService.ChangeWingColor(ctx.Context, charID, dyeType)
	if errors.Is(opErr, appwing.ErrWingNoDye) && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", opErr.Error())
	}
	h.push(ctx, charID, outcome)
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
	picks, outcome, opErr := h.wingService.ChangeRMBWingColor(ctx.Context, charID)
	h.push(ctx, charID, outcome)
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
	outcome, opErr := h.wingService.OnSureChangeWingColor(ctx.Context, charID, colorStr)
	h.finish(ctx, charID, outcome, opErr, nil)
	return opErr == nil && outcome != nil && outcome.LookCode > 0, nil
}
