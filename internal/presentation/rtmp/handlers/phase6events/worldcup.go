// RTMP handlers for WorldCup seasonal panel RPCs (6 notify-only RPCs matching WorldCupPanel.as).
package phase6events

import (
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) registerWorldCupHandlers(d *rtmp.RPCDispatcher) {
	d.Register("initWorldCupPanelData", h.InitWorldCupPanelData)
	d.Register("getWorldCupRank", h.GetWorldCupRank)
	d.Register("getWorldCupFreePoint", h.GetWorldCupFreePoint)
	d.Register("updateCharWorldCupData", h.UpdateCharWorldCupData)
	d.Register("updateCharWorldCupDataByGold", h.UpdateCharWorldCupDataByGold)
	d.Register("addWorldCupPointByGold", h.AddWorldCupPointByGold)
}

func sendWorldCupBalance(ctx *rtmp.RPCContext, c *domainchar.Character) {
	if c == nil {
		return
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"worldCupPoint":     c.WorldCupPoint,
		"worldCupGoldPoint": c.GoldWorldCup,
	})
}

func (h *Handler) InitWorldCupPanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	a1, a2, a3, a4, a5, a6, a7, a8 := h.service.InitWorldCupPanelData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onInitWorldCupPanelData", a1, a2, a3, a4, a5, a6, a7, a8)
	return nil, nil
}

func (h *Handler) GetWorldCupRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	ranks, ver := h.service.GetWorldCupRank(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetWorldCupRank", ranks, ver)
	return nil, nil
}

func (h *Handler) GetWorldCupFreePoint(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	char, data := h.service.GetWorldCupFreePoint(ctx.Context, charID)
	sendWorldCupBalance(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateCharWorldCupData", data)
	return nil, nil
}

func (h *Handler) UpdateCharWorldCupData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	matchID := 1
	amount := 10
	if len(args) > 0 {
		if m, okMap := args[0].(map[string]interface{}); okMap {
			matchID = parseIntArg(m["id"])
			amount = parseIntArg(m["amount"])
		} else {
			matchID = parseIntArg(args[0])
		}
	}
	if len(args) > 1 {
		amount = parseIntArg(args[1])
	}
	char, data := h.service.UpdateCharWorldCupData(ctx.Context, charID, matchID, amount)
	sendWorldCupBalance(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateCharWorldCupData", data)
	return nil, nil
}

func (h *Handler) UpdateCharWorldCupDataByGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	matchID := 1
	gold := int64(10)
	if len(args) > 0 {
		if m, okMap := args[0].(map[string]interface{}); okMap {
			matchID = parseIntArg(m["id"])
			gold = parseInt64Arg(m["gold"])
		} else {
			matchID = parseIntArg(args[0])
		}
	}
	if len(args) > 1 {
		gold = parseInt64Arg(args[1])
	}
	char, data := h.service.UpdateCharWorldCupDataByGold(ctx.Context, charID, matchID, gold)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateCharWorldCupData", data)
	return nil, nil
}

func (h *Handler) AddWorldCupPointByGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return nil, nil
	}
	gold := parseInt64Arg(args[0])
	char, data := h.service.AddWorldCupPointByGold(ctx.Context, charID, gold)
	sendCharUPP(ctx, char)
	sendWorldCupBalance(ctx, char)
	_ = ctx.Connection.SendCallback("onUpdateCharWorldCupData", data)
	return nil, nil
}
