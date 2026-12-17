// Mini-game panel initialization and leaderboard RPC handlers.
package minigame

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) registerPanelHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("summerGameMonopoly", h.SummerGameMonopoly)
	dispatcher.Register("summerGameHorseRace", h.SummerGameHorseRace)
	dispatcher.Register("hulaGetRankData", h.HulaGetRankData)
	dispatcher.Register("tripleSyncRankList", h.TripleSyncRankList)
	dispatcher.Register("getSmallGameStatus", h.GetSmallGameStatus)
}

func (h *Handler) SummerGameMonopoly(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.GetMonopolyPanelData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onMonopolyGetData", payload)
	return payload, nil
}

func (h *Handler) SummerGameHorseRace(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.GetHorseRacePanelData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onHorseRaceGo", payload)
	return payload, nil
}

func (h *Handler) HulaGetRankData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"rank": []interface{}{}}, nil
	}
	payload := map[string]interface{}{"rank": h.service.ListGameRanks(ctx.Context, "hula")}
	_ = ctx.Connection.SendCallback("onGetHulaData", payload)
	return payload, nil
}

func (h *Handler) TripleSyncRankList(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return []interface{}{}, nil
	}
	payload := h.service.ListGameRanks(ctx.Context, "tripletown")
	_ = ctx.Connection.SendCallback("onSyncRankList", payload)
	return payload, nil
}

func (h *Handler) GetSmallGameStatus(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": 0}, nil
	}
	return h.service.GetSmallGameStatus(ctx.Context, charID), nil
}
