// CardGamePoker RTMP handlers (5 Responder RPCs: initCardPlayPanel, startGame, changeCard, getCardAward, addPlayTime).
package minigame

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) InitCardPlayPanel(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": true, "now": 0, "max": 5}, nil
	}
	return h.service.InitCardPlayPanel(ctx.Context, charID), nil
}

func (h *Handler) StartGame(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	return h.service.StartGame(ctx.Context, charID), nil
}

func (h *Handler) ChangeCard(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	var flags [5]bool
	rawArgs := args
	if len(args) == 1 {
		if slice, isSlice := args[0].([]interface{}); isSlice {
			rawArgs = slice
		}
	}
	for i := 0; i < 5 && i < len(rawArgs); i++ {
		flags[i] = parseBoolArg(rawArgs[i])
	}
	char, res, err := h.service.ChangeCard(ctx.Context, charID, flags)
	if err != nil || res == nil {
		return nil, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return res, nil
}

func (h *Handler) GetCardAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, award, granted := h.service.GetCardAward(ctx.Context, charID)
	if !granted || char == nil {
		return false, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), "soulPnt", float64(award), float64(char.SoulPoints))
	}
	return true, nil
}

func (h *Handler) AddPlayTime(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return 0, nil
	}
	char, newMax := h.service.AddCardPlayTime(ctx.Context, charID)
	if newMax <= 0 {
		return 0, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return newMax, nil
}
