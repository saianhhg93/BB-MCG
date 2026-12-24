// Wing prefix/bind washing, hole drilling, and star upgrading RTMP handlers.
package wing

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) ChangeWingPrefix(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"f": false}, nil
	}
	obj, ok := args[0].(map[string]interface{})
	if !ok || obj == nil {
		return map[string]interface{}{"f": false}, nil
	}
	wingID, ok1 := toInt64Arg(obj["e"])
	matID, ok2 := toInt64Arg(obj["i"])
	if !ok1 || !ok2 {
		return map[string]interface{}{"f": false}, nil
	}
	outcome, opErr := h.wingService.ChangeWingPrefix(ctx.Context, charID, wingID, matID)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"f": false}), nil
}

func (h *Handler) SureChangeWingPrefix(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"f": "cancel"}, nil
	}
	decision, _ := toIntArg(args[0])
	outcome, opErr := h.wingService.SureChangeWingPrefix(ctx.Context, charID, decision)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"f": "cancel"}), nil
}

func (h *Handler) ChangeWingBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"f": false}, nil
	}
	wingID, ok1 := toInt64Arg(args[0])
	matID, ok2 := toInt64Arg(args[1])
	if !ok1 || !ok2 {
		return map[string]interface{}{"f": false}, nil
	}
	outcome, opErr := h.wingService.ChangeWingBind(ctx.Context, charID, wingID, matID)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"f": false}), nil
}

func (h *Handler) SureChangeWingBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"f": "cancel"}, nil
	}
	decision, _ := toIntArg(args[0])
	outcome, opErr := h.wingService.SureChangeWingBind(ctx.Context, charID, decision)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"f": "cancel"}), nil
}

func (h *Handler) AddWingHole(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"f": false}, nil
	}
	wingID, ok1 := toInt64Arg(args[0])
	matID, ok2 := toInt64Arg(args[1])
	if !ok1 || !ok2 {
		return map[string]interface{}{"f": false}, nil
	}
	outcome, opErr := h.wingService.AddWingHole(ctx.Context, charID, wingID, matID)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"f": false}), nil
}

func (h *Handler) AddWingStar(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 3 {
		return map[string]interface{}{"flag": false}, nil
	}
	stonePerTry, ok1 := toIntArg(args[0])
	wingID, ok2 := toInt64Arg(args[1])
	matID, ok3 := toInt64Arg(args[2])
	if !ok1 || !ok2 || !ok3 {
		return map[string]interface{}{"flag": false}, nil
	}
	upToNum := 0
	if len(args) >= 4 {
		upToNum, _ = toIntArg(args[3])
	}
	outcome, opErr := h.wingService.AddWingStar(ctx.Context, charID, stonePerTry, wingID, matID, upToNum)
	return h.finish(ctx, charID, outcome, opErr, map[string]interface{}{"flag": false}), nil
}
