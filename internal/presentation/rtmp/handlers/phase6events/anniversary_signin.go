// RTMP handlers for Anniversary Sign-In (ASI): getASIInfo, ASISignIn, ASIReSignIn, and getASIBigAward.
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) GetASIInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return nil, nil
	}
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	return h.service.GetASIInfo(ctx.Context, charID), nil
}

func (h *Handler) ASISignIn(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.service == nil {
		return nil, nil
	}
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	dayIdx := parseASIDayIdx(args)
	return h.service.ASISignIn(ctx.Context, charID, dayIdx), nil
}

func (h *Handler) ASIReSignIn(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.service == nil {
		return nil, nil
	}
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	dayIdx := parseASIDayIdx(args)
	char, res := h.service.ASIReSignIn(ctx.Context, charID, dayIdx)
	sendCharUPP(ctx, char)
	return res, nil
}

func (h *Handler) GetASIBigAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return nil, nil
	}
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	return h.service.GetASIBigAward(ctx.Context, charID), nil
}

func parseASIDayIdx(args []interface{}) int {
	if len(args) >= 2 {
		return parseIntArg(args[1])
	}
	if len(args) == 1 {
		return parseIntArg(args[0])
	}
	return -1
}
