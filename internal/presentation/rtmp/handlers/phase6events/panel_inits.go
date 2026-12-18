// RTMP panel initialization handlers for Phase 6C events, reading real persisted event state.
// trialsPanelInit moved to the instance handler (FIX_26) so it reads the real FeatureTrials store.
package phase6events

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) registerPanelInitHandlers(d *rtmp.RPCDispatcher) {
	d.Register("initTreasureBowl", h.InitTreasureBowl)
	d.Register("initStoneToGoldActData", h.InitStoneToGoldActData)
	d.Register("initRebateEverydayPanelData", h.InitRebateEverydayPanelData)
	d.Register("initPlayerWaWaData", h.InitPlayerWaWaData)
	d.Register("initMonthWelfarePanelData", h.InitMonthWelfarePanelData)
	d.Register("getMonthlyWelfare", h.GetMonthlyWelfare)
	d.Register("initMoJinActData", h.InitMoJinActData)
	d.Register("initManJiuJianPanelData", h.InitManJiuJianPanelData)
	d.Register("initJuHuaSuanData", h.InitJuHuaSuanData)
	d.Register("initHappyFrontLineData", h.InitHappyFrontLineData)
	d.Register("updateAnniversaryCrossRank", h.UpdateAnniversaryCrossRank)
	d.Register("extractCardActivityGetData", h.ExtractCardActivityGetData)
	d.Register("getGrouponInfo", h.GetGrouponInfo)
	d.Register("getReturnRewardInfo", h.GetReturnRewardInfo)
	d.Register("getWelfareData", h.GetWelfareData)
	d.Register("getWorldCupShopLimitDataTcn", h.GetWorldCupShopLimitDataTcn)
	d.Register("getWeightMasterData", h.GetWeightMasterData)
}

func (h *Handler) InitTreasureBowl(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.InitTreasureBowlWithList(ctx.Context)
	_ = ctx.Connection.SendCallback("onFreshCharTreasureBowl", payload)
	return payload, nil
}

func (h *Handler) InitStoneToGoldActData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.InitStoneToGoldActData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("refreshStoneToGoldActData", payload)
	return payload, nil
}

func (h *Handler) InitRebateEverydayPanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.InitRebateEverydayPanelData(ctx.Context, charID), nil
}

func (h *Handler) InitPlayerWaWaData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.InitPlayerWaWaData(ctx.Context, charID), nil
}

func (h *Handler) InitMonthWelfarePanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.InitMonthWelfarePanelData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetMonthlyWelfare", payload)
	return payload, nil
}

func (h *Handler) GetMonthlyWelfare(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.InitMonthWelfarePanelData(ctx, args)
}

func (h *Handler) InitMoJinActData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.InitMoJinActData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("refreshMoJinActData", payload)
	return payload, nil
}

func (h *Handler) InitManJiuJianPanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.InitManJiuJianPanelData(ctx.Context, charID), nil
}

func (h *Handler) InitJuHuaSuanData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.InitJuHuaSuanData(ctx.Context, charID), nil
}

func (h *Handler) InitHappyFrontLineData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.InitHappyFrontLineData(ctx.Context, charID), nil
}

func (h *Handler) UpdateAnniversaryCrossRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.UpdateAnniversaryCrossRank(ctx.Context)
	_ = ctx.Connection.SendCallback("onUpdateAnniRank", payload)
	return payload, nil
}

func (h *Handler) ExtractCardActivityGetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.ExtractCardActivityGetData(ctx.Context, charID), nil
}

func (h *Handler) GetGrouponInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	conf, stat := h.service.GetGrouponInfo(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("updateGrouponConf", conf)
	_ = ctx.Connection.SendCallback("updateGrouponStat", stat)
	return map[string]interface{}{"conf": conf, "stat": stat}, nil
}

func (h *Handler) GetReturnRewardInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	conf, returner, inviter := h.service.GetReturnRewardPayloads(ctx.Context, charID)
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("initReturnRewardConf", conf)
		_ = ctx.Connection.SendCallback("onGetReturnRewardInfo", returner)
		_ = ctx.Connection.SendCallback("onGetReturnRewardInfo", inviter)
	}
	return returner, nil
}

func (h *Handler) GetWelfareData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetWelfareData(ctx.Context, charID), nil
}

func (h *Handler) GetWorldCupShopLimitDataTcn(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return 0, nil
	}
	val := h.service.GetWorldCupShopLimitDataTcn(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("startWorldCupFreeShopByPveToClient", val)
	return val, nil
}

func (h *Handler) GetWeightMasterData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetWeightMasterData(ctx.Context, charID), nil
}
