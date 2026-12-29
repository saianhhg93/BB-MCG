// Team Cross PK panel data and betting RPCs.
package crosspk

import "mcgame-server/internal/infrastructure/rtmp"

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
