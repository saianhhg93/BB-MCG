// RTMP handlers for MYTC (3), TXKC (7), and MCZD (5) RPCs.
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) ActiveMYTCItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	data := h.service.ActiveMYTCItem(ctx.Context, charID, parseIntArg(args[0]))
	_ = ctx.Connection.SendCallback("onMYTCData", data)
	return nil, nil
}

func (h *Handler) BuyMYYanLiao(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	tab := 1
	if len(args) > 1 {
		tab = parseIntArg(args[1])
	}
	char, data := h.service.BuyMYYanLiao(ctx.Context, charID, tab)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onMYTCData", data)
	return nil, nil
}

func (h *Handler) UpdateMYTCItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	data := h.service.UpdateMYTCItem(ctx.Context, charID, parseIntArg(args[0]))
	_ = ctx.Connection.SendCallback("onMYTCData", data)
	return nil, nil
}

func (h *Handler) BuyTXKCEXP(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	expAmt := 500
	if len(args) > 0 {
		expAmt = parseIntArg(args[0])
	}
	char, data := h.service.BuyTXKCEXP(ctx.Context, charID, expAmt)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTXKCGetData", data)
	return nil, nil
}

func (h *Handler) OpenTXKCAdvanceCourse(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, data := h.service.OpenTXKCAdvanceCourse(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTXKCGetData", data)
	return nil, nil
}

func (h *Handler) OpenTXKCShop(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	h.service.OpenTXKCShop(ctx.Context, charID)
	return nil, nil
}

func (h *Handler) TakeTXKCAdvanAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, data := h.service.TakeTXKCAdvanAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTXKCGetData", data)
	return nil, nil
}

func (h *Handler) TakeTXKCDailyQuest(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	data := h.service.TakeTXKCDailyQuest(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onTXKCGetData", data)
	return nil, nil
}

func (h *Handler) TakeTXKCFreeAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, data := h.service.TakeTXKCFreeAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTXKCGetData", data)
	return nil, nil
}

func (h *Handler) TXKCGetProgressEXP(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	data := h.service.TXKCGetProgressEXP(ctx.Context, charID, parseIntArg(args[0]), parseIntArg(args[1]))
	_ = ctx.Connection.SendCallback("onTXKCGetData", data)
	return nil, nil
}

func (h *Handler) GetMCZDConf(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	data := h.service.GetMCZDConf(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetMCZDConf", data)
	return nil, nil
}

func (h *Handler) UpdateMCZDConf(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	var conf map[string]interface{}
	if len(args) > 0 {
		conf, _ = args[0].(map[string]interface{})
	}
	res := h.service.UpdateMCZDConf(ctx.Context, charID, conf)
	_ = ctx.Connection.SendCallback("onUpdataMCZDConf", charID, res)
	return nil, nil
}

func (h *Handler) StartFightMCZD(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, ack, fightRes := h.service.StartFightMCZD(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onStartFightMCZD", charID, ack)
	_ = ctx.Connection.SendCallback("onMCZDFightResult", fightRes)
	return nil, nil
}

func (h *Handler) ReplayMCZDFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.service == nil || len(args) == 0 {
		return nil, nil
	}
	h.service.ReplayMCZDFight(ctx.Context, parseStringArg(args[0]))
	return nil, nil
}

func (h *Handler) MCZDAddMoreTime(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, data := h.service.MCZDAddMoreTime(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onAddMoreTime", charID, data)
	return nil, nil
}
