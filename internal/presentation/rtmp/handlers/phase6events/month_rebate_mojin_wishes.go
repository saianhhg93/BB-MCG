// RTMP handlers for MonthWelfare (9), RebateEveryday (2), MoJin (3), Groupon (2), and Wishes (4) RPCs.
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) BuyMonthWelfareItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, itemObj, incType := h.service.BuyMonthWelfareItem(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onbuyMonthWelfareClient", itemObj, incType)
	return nil, nil
}

func (h *Handler) GainMonthlyWelfare(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return 2, nil
	}
	char, code := h.service.GainMonthlyWelfare(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return code, nil
}

func (h *Handler) GetAllMonthWelfareItem(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	bag := h.service.GetAllMonthWelfareItem(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("updateMonthWelfareBag", bag)
	return nil, nil
}

func (h *Handler) GetMonthWelfareBag(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	bag := h.service.GetMonthWelfareBag(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("updateMonthWelfareBag", bag)
	return nil, nil
}

func (h *Handler) GetMonthWelfareZK(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetMonthWelfareZK(ctx.Context, charID), nil
}

func (h *Handler) GetSingleMonthWelfareItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	bag := h.service.GetSingleMonthWelfareItem(ctx.Context, charID, parseIntArg(args[0]))
	_ = ctx.Connection.SendCallback("updateMonthWelfareBag", bag)
	return nil, nil
}

func (h *Handler) MonthWelfareBagSort(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	bag := h.service.MonthWelfareBagSort(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("updateMonthWelfareBag", bag)
	return nil, nil
}

func (h *Handler) PlayMonthWelfareTurnTableAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	count := 5
	if len(args) > 0 {
		count = parseIntArg(args[0])
	}
	hit, zk, bcast, bag := h.service.PlayMonthWelfareTurnTable(ctx.Context, charID, count)
	if hit != nil {
		_ = ctx.Connection.SendCallback("onMWTurnTable", hit, zk)
		_ = ctx.Connection.SendCallback("onbroadCastMonthWelfareMsg", bcast)
		_ = ctx.Connection.SendCallback("updateMonthWelfareBag", bag)
	}
	return nil, nil
}

func (h *Handler) PlayMonthWelfareTurnTableOne(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	hit, zk, bcast, bag := h.service.PlayMonthWelfareTurnTable(ctx.Context, charID, 1)
	if hit != nil {
		_ = ctx.Connection.SendCallback("onMWTurnTable", hit, zk)
		_ = ctx.Connection.SendCallback("onbroadCastMonthWelfareMsg", bcast)
		_ = ctx.Connection.SendCallback("updateMonthWelfareBag", bag)
	}
	return nil, nil
}

func (h *Handler) BuyRebateEverydayItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, exp, _ := h.service.BuyRebateEverydayItem(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("changeExpnumber", exp)
	return nil, nil
}

func (h *Handler) GetRebateEveryday(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetRebateEveryday(ctx.Context, charID), nil
}

func (h *Handler) ExchangeMoJinChip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, state := h.service.ExchangeMoJinChip(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("refreshMoJinActData", state)
	return nil, nil
}

func (h *Handler) ExchangeMoJinChipGroup(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, state := h.service.ExchangeMoJinChipGroup(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("refreshMoJinActData", state)
	return nil, nil
}

func (h *Handler) GetMoJinLuckyBox(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, state := h.service.GetMoJinLuckyBox(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("refreshMoJinActData", state)
	return nil, nil
}

func (h *Handler) BuyGroupon(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return map[string]interface{}{"ok": false}, nil
	}
	char, counts, bought := h.service.BuyGroupon(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	return map[string]interface{}{"ok": bought, "counts": counts}, nil
}

func (h *Handler) GetAllGrouponGift(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return "", nil
	}
	char, msg := h.service.GetAllGrouponGift(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return msg, nil
}

func (h *Handler) GetGrouponMoney(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return "", nil
	}
	char, msg := h.service.GetGrouponMoney(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return msg, nil
}

func (h *Handler) AddQxWish(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	m, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, nil
	}
	return h.service.AddQxWish(
		ctx.Context,
		charID,
		parseIntArg(m["type"]),
		parseStringArg(m["sname"]),
		parseStringArg(m["rname"]),
		parseStringArg(m["words"]),
		parseInt64Arg(m["color"]),
	), nil
}

func (h *Handler) CheckEmptyBagNumWhenQxWish(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.service == nil {
		return map[string]interface{}{"f": true, "type": 1}, nil
	}
	t := 1
	if len(args) > 0 {
		t = parseIntArg(args[0])
	}
	return h.service.CheckEmptyBagNumWhenQxWish(ctx.Context, t), nil
}

func (h *Handler) GetQxWishes(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return []interface{}{}, nil
	}
	return h.service.GetQxWishes(ctx.Context), nil
}

func (h *Handler) GetVDAYWishes(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return []interface{}{}, nil
	}
	return h.service.GetVDAYWishes(ctx.Context), nil
}
