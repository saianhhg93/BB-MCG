// RTMP handlers for Flop Pass (6 RPCs: getFlopPassConf, flopCard, flopDelBoss, flopReborn, freshCharFlopPassItemByClient, takeFlopRankAward).
package floppass

import (
	appflop "mcgame-server/internal/application/floppass"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

type Handler struct {
	service *appflop.Service
}

func NewHandler(service *appflop.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getFlopPassConf", h.GetFlopPassConf)
	dispatcher.Register("initFlopPassData", h.InitFlopPassData)
	dispatcher.Register("loadFlopRank", h.LoadFlopRank)
	dispatcher.Register("flopRestart", h.FlopRestart)
	dispatcher.Register("flopCard", h.FlopCard)
	dispatcher.Register("flopDelBoss", h.FlopDelBoss)
	dispatcher.Register("flopReborn", h.FlopReborn)
	dispatcher.Register("freshCharFlopPassItemByClient", h.FreshCharFlopPassItemByClient)
	dispatcher.Register("takeFlopRankAward", h.TakeRankAward)
}

func sendGoldUPP(ctx *rtmp.RPCContext, c *domainchar.Character) {
	if ctx == nil || ctx.Connection == nil || c == nil {
		return
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": c.Gold})
}

func (h *Handler) GetFlopPassConf(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetConf(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) InitFlopPassData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"rank": []map[string]interface{}{}, "myRank": -1, "award": 0}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	conf := h.service.GetConf(ctx.Context, charID)
	ranks, myRank := h.service.GetRankings(ctx.Context, charID)
	return map[string]interface{}{"conf": conf, "rank": ranks, "myRank": myRank, "award": 0}, nil
}

func (h *Handler) LoadFlopRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"rank": []map[string]interface{}{}, "myRank": -1}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	conf := h.service.GetConf(ctx.Context, charID)
	ranks, myRank := h.service.GetRankings(ctx.Context, charID)
	return map[string]interface{}{"conf": conf, "rank": ranks, "myRank": myRank}, nil
}

func (h *Handler) FlopRestart(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": 0}, nil
	}
	char, st := h.service.Reborn(ctx.Context, ctx.Connection.GetCharacterID())
	sendGoldUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onFlopRestart", st)
	return st, nil
}

func (h *Handler) FlopCard(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) == 0 {
		return false, nil
	}
	cardPos := parseIntArg(args[0])
	char, st, pos, bossCount, ok := h.service.FlopCard(ctx.Context, ctx.Connection.GetCharacterID(), cardPos)
	sendGoldUPP(ctx, char)
	if !ok {
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onPassCard", st, pos, bossCount)
	return true, nil
}

func (h *Handler) FlopDelBoss(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	char, dbCount, dbd, ok := h.service.DelBoss(ctx.Context, ctx.Connection.GetCharacterID())
	sendGoldUPP(ctx, char)
	if !ok {
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onFlopDelBossClient", dbCount, dbd)
	return true, nil
}

func (h *Handler) FlopReborn(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	char, st := h.service.Reborn(ctx.Context, ctx.Connection.GetCharacterID())
	sendGoldUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onFlopRestart", st)
	return nil, nil
}

func (h *Handler) FreshCharFlopPassItemByClient(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	char, st := h.service.FreshMilestoneItems(ctx.Context, ctx.Connection.GetCharacterID())
	sendGoldUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onFreshCharFlopPassItemByClient", st)
	return nil, nil
}

func (h *Handler) TakeRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	char, _ := h.service.TakeRankAward(ctx.Context, ctx.Connection.GetCharacterID())
	sendGoldUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onTakeFlopRankAward")
	return nil, nil
}

func parseIntArg(v interface{}) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case float32:
		return int(t)
	default:
		return 0
	}
}
