// Dota panel data and rank/win/loss reward handlers moved cleanly to instance package (FIX_28).
package instance

import (
	appinstance "mcgame-server/internal/application/instance"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) DotaGetPanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	data := h.service.DotaBuildPanelData(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onDataGetPanelData", data)
	return data, nil
}

func (h *Handler) DotaGetRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleDotaAward(ctx, "rank")
}

func (h *Handler) DotaGetWinAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleDotaAward(ctx, "win")
}

func (h *Handler) DotaGetLossAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleDotaAward(ctx, "loss")
}

func (h *Handler) handleDotaAward(ctx *rtmp.RPCContext, kind string) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	if !appinstance.DotaOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return false, nil
	}
	char, ok := h.service.ClaimDotaAward(ctx.Context, ctx.Connection.GetCharacterID(), kind)
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Chưa đủ điều kiện hoặc đã nhận thưởng Dota hôm nay.")
		return false, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"moneyBind": char.MoneyBind,
			"exp":       char.CumulativeExpCapped(),
			"level":     char.Level,
		})
	}
	return true, nil
}
