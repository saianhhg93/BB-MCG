// RTMP handlers for WaWa Game (6), Anniversary Turntable (3), CardAward, LoginAward, and CheckLuckyTime (12 RPCs).
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) BuyWaWaGameCoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	isPack := false
	num := 1
	if len(args) > 0 {
		isPack = parseBoolArg(args[0])
	}
	if len(args) > 1 {
		num = parseIntArg(args[1])
	}
	char, coins := h.service.BuyWaWaGameCoin(ctx.Context, charID, isPack, num)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onBuyWaWaGameCoin", coins)
	return nil, nil
}

func (h *Handler) PlayWaWaGame(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	targetIdx := parseIntArg(args[0])
	playTimes := 1
	if len(args) > 1 {
		playTimes = parseIntArg(args[1])
	}
	return h.service.PlayWaWaGame(ctx.Context, charID, targetIdx, playTimes), nil
}

func (h *Handler) ExchangeWaWaItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	itemID := parseIntArg(args[0])
	cost := parseIntArg(args[1])
	used, exp, rec, recIdx := h.service.ExchangeWaWaItem(ctx.Context, charID, itemID, cost)
	if rec != nil {
		_ = ctx.Connection.SendCallback("onUpdateWaWaData", 3, itemID, used, exp, recIdx, rec, 1)
	}
	return nil, nil
}

func (h *Handler) GetWaWaAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	return h.service.GetWaWaAward(ctx.Context, charID, parseIntArg(args[0]), parseBoolArg(args[1])), nil
}

func (h *Handler) ResetWaWaGameItem(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, ww := h.service.ResetWaWaGameItem(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onResetWaWaGameItem", ww)
	return nil, nil
}

func (h *Handler) GetLimitData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	res := h.service.GetLimitData(ctx.Context)
	_ = ctx.Connection.SendCallback("onGetLimitData", res)
	return res, nil
}

func (h *Handler) InitAnniTablePanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	res := h.service.InitAnniTablePanelData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetAnniTurntablePanelData", res)
	return res, nil
}

func (h *Handler) PlayAnniTurnTable(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	awardID := h.service.PlayAnniTurnTable(ctx.Context, charID)
	if awardID > 0 {
		_ = ctx.Connection.SendCallback("onAnniTurnTable", awardID)
	}
	return nil, nil
}

func (h *Handler) GetAnniTurnTableAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	itemID := 0
	if len(args) > 0 {
		itemID = parseIntArg(args[0])
	}
	res := h.service.GetAnniTurnTableAward(ctx.Context, charID, itemID)
	_ = ctx.Connection.SendCallback("onGetAnniTurntablePanelData", res)
	return nil, nil
}

func (h *Handler) GetCardAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, granted := h.service.GetCardAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return granted, nil
}

func (h *Handler) GetLoginAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, granted := h.service.GetLoginAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return granted, nil
}

func (h *Handler) CheckLuckyTime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.service == nil {
		return map[string]interface{}{"lastTime": 0}, nil
	}
	qid := 0
	if len(args) > 0 {
		qid = parseIntArg(args[0])
	}
	return h.service.CheckLuckyTime(ctx.Context, qid), nil
}
