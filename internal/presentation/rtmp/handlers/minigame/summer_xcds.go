// Diabetes, Wasteland, and XCDS SummerGame RTMP handlers (18 RPCs).
package minigame

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) SummerGameDiabetes(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false, "data": nil}, nil
	}
	res := h.service.SummerGameDiabetes(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onDiabetesGetData", res)
	return res, nil
}

func (h *Handler) DiabetesMoveBox(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return false, nil
	}
	res := h.service.DiabetesMoveBox(ctx.Context, charID, parseIntArg(args[0]), parseIntArg(args[1]))
	_ = ctx.Connection.SendCallback("onDiabetesMoveBox", res)
	return res["flag"], nil
}

func (h *Handler) DiabetesRefresh(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	return h.service.DiabetesRefresh(ctx.Context, charID), nil
}

func (h *Handler) DiabetesBuy(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil
	}
	char, res := h.service.DiabetesBuy(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return res, nil
}

func (h *Handler) DiaBetesGetAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.DiaBetesGetAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onDiabetesGetAward", res)
	return res["flag"], nil
}

func (h *Handler) DiabetesGetRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, claimed := h.service.DiabetesGetRankAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return claimed, nil
}

func (h *Handler) SummerGameWasteland(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false, "data": nil}, nil
	}
	res := h.service.SummerGameWasteland(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onWastelandGetData", res)
	return res, nil
}

func (h *Handler) WastelandSetBox(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return false, nil
	}
	_, res := h.service.WastelandPlaceOrReplace(ctx.Context, charID, parseIntArg(args[0]), false)
	_ = ctx.Connection.SendCallback("onWastelandSetBox", res)
	return res["flag"], nil
}

func (h *Handler) WastelandChangeBox(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return false, nil
	}
	char, res := h.service.WastelandPlaceOrReplace(ctx.Context, charID, parseIntArg(args[0]), true)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onWastelandSetBox", res)
	return res["flag"], nil
}

func (h *Handler) WastelandGetAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.WastelandGetAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onWastelandGetAward", res)
	return res["flag"], nil
}

func (h *Handler) WastelandGetRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, claimed := h.service.WastelandGetRankAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return claimed, nil
}

func (h *Handler) GetXCDSData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.XCDSGetData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onXCDSGetData", payload)
	return payload, nil
}

func (h *Handler) XCDSGetRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return []interface{}{}, nil
	}
	rows := h.service.XCDSGetRank(ctx.Context)
	_ = ctx.Connection.SendCallback("onXCDSRank", rows)
	return rows, nil
}

func (h *Handler) XCDSMoveBox(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return false, nil
	}
	res, ended := h.service.XCDSMoveBox(ctx.Context, charID, parseIntArg(args[0]), parseIntArg(args[1]))
	_ = ctx.Connection.SendCallback("onXCDSMoveBox", res)
	if ended {
		_ = ctx.Connection.SendCallback("onXCDSRoundEnd", true)
	}
	return res["flag"], nil
}

func (h *Handler) XCDSRefresh(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"data": nil}, nil
	}
	return h.service.XCDSRefresh(ctx.Context, charID), nil
}

func (h *Handler) XCDSDiabetesBuy(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"num": 0}, nil
	}
	char, res := h.service.XCDSDiabetesBuy(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return res, nil
}

func (h *Handler) XCDSEndThisRound(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"point": 0, "flag": map[string]interface{}{"hs": 0}}, nil
	}
	char, res := h.service.XCDSEndThisRound(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return res, nil
}

func (h *Handler) XCDSStartNewRound(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	res := h.service.XCDSStartNewRound(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onXCDSGetData", res)
	return true, nil
}

func (h *Handler) XCDSGetAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	char, claimed := h.service.XCDSGetAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onXCDSGetAward", claimed)
	return map[string]interface{}{"flag": claimed}, nil
}

func (h *Handler) XCDSOpenShop(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	opened := h.service.XCDSOpenShop(ctx.Context, charID)
	if opened {
		_ = ctx.Connection.SendCallback("onOpenShop", 127)
	}
	return opened, nil
}
