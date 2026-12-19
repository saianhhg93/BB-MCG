// RTMP handlers for seasonal event awards, TreasureBowl, ExtractCard, HappyFrontLine, PPCHES, DragonBall, PlayTime, and 3 infra stubs (25 RPCs).
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) TakeConsumeAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, code := h.service.TakeConsumeAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTakeConsumeGift", 0, code)
	return nil, nil
}

func (h *Handler) TakeStageConsumeAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, code := h.service.TakeStageConsumeAward(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTakeConsumeGift", 0, code)
	return nil, nil
}

func (h *Handler) TakeFeastGift(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, okGift := h.service.TakeFeastGift(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return okGift, nil
}

func (h *Handler) TakeActRankAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, data := h.service.TakeActRankAward(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateActAwardInfo", data)
	return nil, nil
}

func (h *Handler) TakeSectionAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	char, data := h.service.TakeSectionAward(ctx.Context, charID, parseIntArg(args[0]), parseIntArg(args[1]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateActAwardInfo", data)
	return nil, nil
}

func (h *Handler) GetActAwardInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	data := h.service.GetActAwardInfo(ctx.Context, charID, parseIntArg(args[0]))
	_ = ctx.Connection.SendCallback("onUpdateActAwardInfo", data)
	return nil, nil
}

func (h *Handler) GetGameGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	giftMap, _ := args[0].(map[string]interface{})
	char, claimed := h.service.GetGameGift(ctx.Context, charID, giftMap)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onMakeGiftCount", claimed)
	return nil, nil
}

func (h *Handler) GetRedEnvelope(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	char, payload := h.service.GetRedEnvelope(ctx.Context, charID, args[0], parseIntArg(args[1]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetRedEnvelope", payload)
	return nil, nil
}

func (h *Handler) GetReturnGift(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	role := parseStringArg(args[0])
	char, count := h.service.GetReturnGift(ctx.Context, charID, role)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetReturnGift", count, role)
	return nil, nil
}

func (h *Handler) GetReturnReward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	role := parseStringArg(args[0])
	char, amount := h.service.GetReturnReward(ctx.Context, charID, role)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetReturnReward", amount, role)
	return nil, nil
}

func (h *Handler) GetStoneToGoldAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, payload := h.service.GetStoneToGoldAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("refreshStoneToGoldActData", payload)
	return nil, nil
}

func (h *Handler) BuyTreasureBowl(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return map[string]interface{}{"type": 0}, nil
	}
	char, data := h.service.BuyTreasureBowl(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	return data, nil
}

func (h *Handler) FreshCharTreasureBowl(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	upTime := int64(0)
	if len(args) > 0 {
		upTime = parseInt64Arg(args[0])
	}
	char, data := h.service.FreshCharTreasureBowl(ctx.Context, charID, upTime)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onFreshCharTreasureBowl", data)
	return data, nil
}

func (h *Handler) InitTreasureBowlMsgArr(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return []interface{}{}, nil
	}
	return h.service.InitTreasureBowlMsgArr(ctx.Context), nil
}

func (h *Handler) InitTreasureBowlWithList(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.InitTreasureBowlWithList(ctx.Context), nil
}

func (h *Handler) ExtractCardActivityExtract(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, data := h.service.ExtractCardActivityExtract(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onEextractCardActivityExtract", data)
	return nil, nil
}

func (h *Handler) ExtractCardActivityGetAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	char, data := h.service.ExtractCardActivityGetAward(ctx.Context, charID, parseIntArg(args[0]), parseIntArg(args[1]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onExtractCardActivityGetAward", data)
	return nil, nil
}

func (h *Handler) PlayHappyFrontLine(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, pushName, pushArgs := h.service.PlayHappyFrontLine(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback(pushName, pushArgs...)
	return nil, nil
}

func (h *Handler) InitPPCHESData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	data := h.service.InitPPCHESData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onPPCHESData", data)
	return nil, nil
}

func (h *Handler) GetPPCHESItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	char, data := h.service.GetPPCHESItem(ctx.Context, charID, parseIntArg(args[0]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onPPCHESData", data)
	return nil, nil
}

func (h *Handler) AddDragonBallNum(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 3 {
		return nil, nil
	}
	char, bought := h.service.AddDragonBallNum(ctx.Context, charID, parseIntArg(args[1]), parseInt64Arg(args[2]))
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("addOperationNum", bought)
	return nil, nil
}

func (h *Handler) OnAddNeedDragonBall(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	char, _ := h.service.OnAddNeedDragonBall(ctx.Context, charID, parseInt64Arg(args[1]))
	sendCharUPP(ctx, char)
	return nil, nil
}

func (h *Handler) GetDailyOnlineAct(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return 0, nil
	}
	return h.service.GetDailyOnlineAct(ctx.Context, charID), nil
}

func (h *Handler) GetActivityInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return []interface{}{}, nil
	}
	return h.service.GetActivityInfo(ctx.Context), nil
}

func (h *Handler) Product(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return false, nil
	}
	return h.service.Product(ctx.Context), nil
}
