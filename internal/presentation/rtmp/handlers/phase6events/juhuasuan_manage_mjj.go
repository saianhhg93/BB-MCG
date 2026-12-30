// RTMP handlers for JuHuaSuan (3), ManagePlan (2), and ManJiuJian (4) RPCs.
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) BuyJuHuaSuanAll(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, jhs := h.service.BuyJuHuaSuanAll(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onbuyJuHuaSuanAllClient", jhs)
	return nil, nil
}

func (h *Handler) BuyJuHuaSuanOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	iid := parseIntArg(args[0])
	char, bt, ht, paid := h.service.BuyJuHuaSuanOne(ctx.Context, charID, iid)
	sendCharUPP(ctx, char)
	if paid {
		_ = ctx.Connection.SendCallback("onbuyJuHuaSuanOneClient", iid, bt, ht)
	}
	return nil, nil
}

func (h *Handler) GetJuHuaSuanOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	iid := parseIntArg(args[0])
	bt, ht, okClaim := h.service.GetJuHuaSuanOne(ctx.Context, charID, iid)
	if okClaim {
		_ = ctx.Connection.SendCallback("onbuyJuHuaSuanOneClient", iid, bt, ht)
	}
	return nil, nil
}

func (h *Handler) GetManagePlanInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	planType := "silver"
	if len(args) > 0 {
		planType = parseStringArg(args[0])
	}
	info := h.service.GetManagePlanInfo(ctx.Context, charID, planType)
	_ = ctx.Connection.SendCallback("onGetManagePlanInfo", info)
	return info, nil
}

func (h *Handler) GetFirstAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 || parseStringArg(args[0]) != "all" {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onGetManagePlanInfo", h.service.GetManagePlanTotal(ctx.Context, charID))
	return nil, nil
}

func (h *Handler) BuyManagePlan(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	char, info := h.service.BuyManagePlan(ctx.Context, charID, parseStringArg(args[0]), parseIntArg(args[1]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetManagePlanInfo", info)
	return nil, nil
}

func (h *Handler) TakeManagePlanAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	char, info := h.service.TakeManagePlanAward(ctx.Context, charID, parseStringArg(args[0]), parseIntArg(args[1]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetManagePlanInfo", info)
	return nil, nil
}

func (h *Handler) BuyManJiuJianItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	itemStr := ""
	cpStr := ""
	if len(args) > 0 {
		itemStr = parseStringArg(args[0])
	}
	if len(args) > 1 {
		cpStr = parseStringArg(args[1])
	}
	char, ltMap, cpMap := h.service.BuyManJiuJianItem(ctx.Context, charID, itemStr, cpStr)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateManJiuJianLimitItemAll", ltMap, cpMap)
	return nil, nil
}

func (h *Handler) BuyManJiuJianSpecialItem(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, iid, count := h.service.BuyManJiuJianSpecialItem(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateManJiuJianLimitItem", iid, count)
	return nil, nil
}

func (h *Handler) PlayManJiuJianTurnTableAll(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, cp, cpMap, ft, msgs := h.service.PlayManJiuJianTurnTable(ctx.Context, charID, 0)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTurnTable", cp, cpMap, ft)
	_ = ctx.Connection.SendCallback("onbroadCastManJiuJianMsg", msgs)
	return nil, nil
}

func (h *Handler) PlayManJiuJianTurnTableOne(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, cp, cpMap, ft, msgs := h.service.PlayManJiuJianTurnTable(ctx.Context, charID, 1)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTurnTable", cp, cpMap, ft)
	_ = ctx.Connection.SendCallback("onbroadCastManJiuJianMsg", msgs)
	return nil, nil
}
