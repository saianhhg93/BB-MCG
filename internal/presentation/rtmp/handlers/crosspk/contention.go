// Cross Contention RTMP handlers (14 RPCs).
package crosspk

import (
	"context"
	"strconv"

	appcross "mcgame-server/internal/application/crosspk"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) registerContentionHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("crossContentionFight", h.CrossContentionFight)
	dispatcher.Register("crossContentionGetFirstOccupyAward", h.CrossContentionGetFirstOccupyAward)
	dispatcher.Register("crossContentionGetScoreAward", h.CrossContentionGetScoreAward)
	dispatcher.Register("crossContentionGetTimeAward", h.CrossContentionGetTimeAward)
	dispatcher.Register("crossContentionGiveUp", h.CrossContentionGiveUp)
	dispatcher.Register("crossContentionLookBattleInfo", h.CrossContentionLookBattleInfo)
	dispatcher.Register("crossContentionOpenPointPanel", h.CrossContentionOpenPointPanel)
	dispatcher.Register("crossContentionOpenSinglePanel", h.CrossContentionOpenSinglePanel)
	dispatcher.Register("crossContentionShowFirstOccupyAward", h.CrossContentionShowFirstOccupyAward)
	dispatcher.Register("crossContentionShowScoreAward", h.CrossContentionShowScoreAward)
	dispatcher.Register("crossContentionShowTimeAward", h.CrossContentionShowTimeAward)
	dispatcher.Register("minusMoneyForCrossContention", h.MinusMoneyForCrossContention)
	dispatcher.Register("getCrossContentionFlag", h.GetCrossContentionFlag)
	dispatcher.Register("getCrossContentionSingleState", h.GetCrossContentionSingleState)
	dispatcher.Register("getCrossContentionTotalState", h.GetCrossContentionTotalState)
	dispatcher.Register("getCrossContentionServerState", h.GetCrossContentionServerState)
	dispatcher.Register("getCrossContentionMyState", h.GetCrossContentionMyState)
}

func (h *Handler) broadcastParty(ctx context.Context, charID int64, method string, args ...interface{}) {
	if h.rtmpServer == nil {
		return
	}
	if h.groupService != nil {
		if grp, err := h.groupService.GetGroupByMember(ctx, charID); err == nil && grp != nil {
			for _, m := range grp.Members {
				if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(m.CharID, 10)); conn != nil {
					_ = conn.SendCallback(method, args...)
				}
			}
			return
		}
	}
	if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10)); conn != nil {
		_ = conn.SendCallback(method, args...)
	}
}

func (h *Handler) CrossContentionFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	mapID, ok1 := parseCrossInt(args[0])
	areaID, ok2 := parseCrossInt(args[1])
	if !ok1 || !ok2 {
		return nil, nil
	}
	isPVE, isBoss := false, false
	if len(args) >= 3 {
		isPVE, _ = args[2].(bool)
	}
	if len(args) >= 4 {
		isBoss, _ = args[3].(bool)
	}
	charID := ctx.Connection.GetCharacterID()
	char, battleInfo, singleState, won := h.service.FightContentionPoint(ctx.Context, charID, mapID, areaID, isPVE, isBoss)
	if battleInfo == nil && !won {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hết lượt hoặc đang trong thời gian chờ Cross Contention.")
		return nil, nil
	}
	if char != nil && won {
		_ = ctx.Connection.SendCallback("onAddMoney", map[string]interface{}{"act": appcross.ContentionWinActGrant})
	}
	if battleInfo != nil {
		_ = ctx.Connection.SendCallback("onCrossContentionBattleInfo", battleInfo)
	}
	if singleState != nil {
		_ = ctx.Connection.SendCallback("onGetCrossContentionSingleState", singleState)
	}
	_ = ctx.Connection.SendCallback("onAddCrossContentionFlag", h.service.ContentionFlagDTO(ctx.Context, charID))
	return nil, nil
}

func (h *Handler) CrossContentionGetFirstOccupyAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": 88}, nil
	}
	char, res := h.service.ClaimContentionAward(ctx.Context, ctx.Connection.GetCharacterID(), "first", 88)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind})
	}
	return res, nil
}

func (h *Handler) CrossContentionGetScoreAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": 102}, nil
	}
	char, res := h.service.ClaimContentionAward(ctx.Context, ctx.Connection.GetCharacterID(), "score", 102)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind})
	}
	return res, nil
}

func (h *Handler) CrossContentionGetTimeAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": 128}, nil
	}
	char, res := h.service.ClaimContentionAward(ctx.Context, ctx.Connection.GetCharacterID(), "time", 128)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind})
	}
	return res, nil
}

func (h *Handler) CrossContentionGiveUp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	mapID, ok1 := parseCrossInt(args[0])
	areaID, ok2 := parseCrossInt(args[1])
	if !ok1 || !ok2 {
		return nil, nil
	}
	res, ok := h.service.GiveUpContentionPoint(ctx.Context, ctx.Connection.GetCharacterID(), mapID, areaID)
	_ = ctx.Connection.SendCallback("onCrossContentionGiveUp", res)
	if ok {
		_ = ctx.Connection.SendCallback("onGetCrossContentionSingleState", h.service.ContentionSingleStateDTO(ctx.Context, mapID))
	}
	return nil, nil
}

func (h *Handler) CrossContentionLookBattleInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil {
		logs := []interface{}{}
		if h.service != nil {
			logs = h.service.ContentionBattleLogs()
		}
		_ = ctx.Connection.SendCallback("onCrossContentionLookBattleInfo", logs)
	}
	return nil, nil
}

func (h *Handler) CrossContentionOpenPointPanel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 1 {
		return nil, nil
	}
	areaID, ok := parseCrossInt(args[0])
	if !ok {
		return nil, nil
	}
	h.broadcastParty(ctx.Context, ctx.Connection.GetCharacterID(), "onCrossContentionOpenPointPanel", areaID)
	return nil, nil
}

func (h *Handler) CrossContentionOpenSinglePanel(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	h.broadcastParty(ctx.Context, ctx.Connection.GetCharacterID(), "onCrossContentionOpenSinglePanel")
	return nil, nil
}

func (h *Handler) CrossContentionShowFirstOccupyAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onShowFirstOccupyAward", map[string]interface{}{
			"data": map[string]interface{}{"moneyBind": 25000, "act": 5},
		})
	}
	return nil, nil
}

func (h *Handler) CrossContentionShowScoreAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onShowScoreAward", map[string]interface{}{
			"data": map[string]interface{}{"moneyBind": 25000, "act": 5},
		})
	}
	return nil, nil
}

func (h *Handler) CrossContentionShowTimeAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onShowTimeAward", map[string]interface{}{
			"data": map[string]interface{}{"time": map[string]interface{}{"moneyBind": 25000, "act": 5}},
		})
	}
	return nil, nil
}

func (h *Handler) MinusMoneyForCrossContention(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	opType, ok := parseCrossInt(args[0])
	if !ok {
		return nil, nil
	}
	isPVE := false
	if len(args) >= 2 {
		isPVE, _ = args[1].(bool)
	}
	char, flagDTO, paid := h.service.MinusMoneyForContention(ctx.Context, ctx.Connection.GetCharacterID(), opType, isPVE)
	if !paid {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Vàng không đủ cho thao tác Cross Contention.")
		return nil, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	if flagDTO != nil {
		_ = ctx.Connection.SendCallback("onAddCrossContentionFlag", flagDTO)
	}
	return nil, nil
}

func (h *Handler) GetCrossContentionFlag(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil && h.service != nil {
		_ = ctx.Connection.SendCallback("onCrossContentionOpenFightPanel", h.service.ContentionFlagDTO(ctx.Context, ctx.Connection.GetCharacterID()))
	}
	return nil, nil
}

func (h *Handler) GetCrossContentionSingleState(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	mapID := 1
	if len(args) >= 1 {
		if m, ok := parseCrossInt(args[0]); ok && m > 0 {
			mapID = m
		}
	}
	_ = ctx.Connection.SendCallback("onGetCrossContentionSingleState", h.service.ContentionSingleStateDTO(ctx.Context, mapID))
	return nil, nil
}

func (h *Handler) TeamCrossPKGetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil || ctx == nil || ctx.Connection == nil {
		return map[string]interface{}{}, nil
	}
	data := h.service.GetTeamPanelData(ctx.Context, ctx.Connection.GetCharacterID())
	if enroll, ok := data["enroll"].(map[string]interface{}); ok {
		_ = ctx.Connection.SendCallback("onGetEnroll", enroll)
	}
	return data, nil
}

func (h *Handler) TeamCrossPKBetOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 3 {
		return map[string]interface{}{"flag": false, "data": 1}, nil
	}
	bid, ok1 := parseCrossInt(args[0])
	num, ok2 := parseCrossInt(args[1])
	tid, ok3 := parseCrossInt64(args[2])
	if !ok1 || !ok2 || !ok3 {
		return map[string]interface{}{"flag": false, "data": 1}, nil
	}
	char, res := h.service.TeamCrossPKBetOne(ctx.Context, ctx.Connection.GetCharacterID(), bid, num, tid)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"money": char.Money, "moneyBind": char.MoneyBind})
	}
	return res, nil
}

func (h *Handler) TeamCrossPKGetTeamBetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil || ctx == nil || ctx.Connection == nil {
		return map[string]interface{}{"basicOpen": false, "basicGet": false, "data": map[string]interface{}{}, "team": map[string]interface{}{}}, nil
	}
	return h.service.TeamCrossPKGetTeamBetData(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) TeamCrossPKBetGetBasicAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	char, res := h.service.TeamCrossPKBetClaimBasic(ctx.Context, ctx.Connection.GetCharacterID())
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind})
	}
	return res, nil
}

func (h *Handler) TeamCrossPKBetGetFinalAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	char, res := h.service.TeamCrossPKBetClaimFinal(ctx.Context, ctx.Connection.GetCharacterID())
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind})
	}
	return res, nil
}

func (h *Handler) GetCrossContentionTotalState(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.ContentionTotalStateDTO(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onGetCrossContentionTotalState", payload)
	return payload, nil
}

func (h *Handler) GetCrossContentionServerState(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	payload := h.service.ContentionTotalStateDTO(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onGetCrossContentionTotalState", payload)
	return nil, nil
}

func (h *Handler) GetCrossContentionMyState(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	payload := h.service.ContentionFlagDTO(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onCrossContentionOpenFightPanel", payload)
	return nil, nil
}
