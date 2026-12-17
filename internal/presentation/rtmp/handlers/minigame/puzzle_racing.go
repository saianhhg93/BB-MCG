// Duiduipeng, Sudoku, SmallGame, HorseRace, and Monopoly RTMP handlers (20 RPCs).
package minigame

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) GetDuiduipengGameInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	res := h.service.GetDuiduipengGameInfo(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onDuiduipengGetData", res)
	return res, nil
}

func (h *Handler) BuyTimesDuiduipengGame(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.BuyTimesDuiduipengGame(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onbuyTimesDuiduipengGame", res)
	return res["flag"], nil
}

func (h *Handler) MinusDuiduipengGame(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	id1 := -1
	if len(args) > 0 {
		if m, ok := args[0].(map[string]interface{}); ok {
			id1 = parseIntArg(m["id1"])
		}
	}
	res := h.service.MinusDuiduipengGame(ctx.Context, charID, id1)
	_ = ctx.Connection.SendCallback("onMinusTimeDuiduipengGame", res)
	return true, nil
}

func (h *Handler) CheckMatchDuiduipengGame(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	id1, id2 := -1, -1
	if len(args) > 0 {
		if m, ok := args[0].(map[string]interface{}); ok {
			id1 = parseIntArg(m["id1"])
			id2 = parseIntArg(m["id2"])
		}
	}
	res := h.service.CheckMatchDuiduipengGame(ctx.Context, charID, id1, id2)
	_ = ctx.Connection.SendCallback("onCheckMatchDuiduipengGame", res)
	return res["flag"], nil
}

func (h *Handler) GetDuiduipengGameAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.GetDuiduipengGameAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetDuiduipengGameAward", res)
	return true, nil
}

func (h *Handler) GetSudokuGameInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	res := h.service.GetSudokuGameInfo(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onSudokuGetData", res)
	return res, nil
}

func (h *Handler) BuyTimesSudokuGame(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.BuyTimesSudokuGame(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onbuyTimesSudokuGame", res)
	return res["flag"], nil
}

func (h *Handler) MoveTileSudokuGame(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	slot := -1
	if len(args) > 0 {
		slot = parseIntArg(args[0])
	}
	res := h.service.MoveTileSudokuGame(ctx.Context, charID, slot)
	_ = ctx.Connection.SendCallback("onMoveCardSudokuGame", res)
	return res["flag"], nil
}

func (h *Handler) GetSudokuGameAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.GetSudokuGameAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onGetSudokuGameAward", res)
	return true, nil
}

func (h *Handler) AddSmallGameTime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return false, nil
	}
	char, added := h.service.AddSmallGameTime(ctx.Context, charID, parseStringArg(args[0]))
	sendCharUPP(ctx, char)
	return added, nil
}

func (h *Handler) SaveSmallGame(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return map[string]interface{}{"state": false, "flag": false}, nil
	}
	return h.service.SaveSmallGame(ctx.Context, charID, parseStringArg(args[0]), parseBoolArg(args[1])), nil
}

func (h *Handler) GetSmallGameAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return false, nil
	}
	char, claimed := h.service.GetSmallGameAward(ctx.Context, charID, parseStringArg(args[0]))
	sendCharUPP(ctx, char)
	return claimed, nil
}

func (h *Handler) GetSmallGameStepAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 4 {
		return map[string]interface{}{"flag": false}, nil
	}
	char, res := h.service.GetSmallGameStepAward(ctx.Context, charID, parseStringArg(args[1]), parseIntArg(args[2]), parseIntArg(args[3]))
	sendCharUPP(ctx, char)
	return res, nil
}

func (h *Handler) HorseCrash(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	return h.service.HorseCrash(ctx.Context, charID), nil
}

func (h *Handler) HorseRaceGo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	var actions []int
	if len(args) > 0 {
		if arr, ok := args[0].([]interface{}); ok {
			for _, v := range arr {
				actions = append(actions, parseIntArg(v))
			}
		}
	}
	res := h.service.HorseRaceGo(ctx.Context, charID, actions)
	_ = ctx.Connection.SendCallback("onHorseRaceGo", res)
	return res, nil
}

func (h *Handler) HorseRaceGetAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false}, nil
	}
	char, res := h.service.HorseRaceGetAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onHorseRaceGetAward", res)
	return res, nil
}

func (h *Handler) HorseRaceGetRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, claimed := h.service.HorseRaceGetRankAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return claimed, nil
}

func (h *Handler) MonopolyGo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"flag": false, "num": 0, "itemNum": 0}, nil
	}
	res := h.service.MonopolyGo(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onItemNum", map[string]interface{}{"itemNum": res["itemNum"]})
	return res, nil
}

func (h *Handler) MonopolyBoxAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"score": 0}, nil
	}
	char, res := h.service.MonopolyBoxAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onMonopolyBoxAward", res)
	return res, nil
}

func (h *Handler) MonopolyStartAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, res := h.service.MonopolyStartAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onMonopolyRecord", res["record"])
	_ = ctx.Connection.SendCallback("onItemNum", map[string]interface{}{"itemNum": res["itemNum"]})
	return true, nil
}
