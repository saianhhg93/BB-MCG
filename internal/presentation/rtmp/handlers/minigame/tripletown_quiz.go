// TripleTown, Hula, Quiz, GM Tickets, MQDT, and CardGamePoker RTMP handlers (14 RPCs).
package minigame

import (
	appminigame "mcgame-server/internal/application/minigame"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) TripleTownEnter(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appminigame.TripleTownMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appminigame.TripleTownMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appminigame.TripleTownMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appminigame.TripleTownMapID, "posX": 600, "posY": 600})
	payload := h.service.TripleTownEnter(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("tripleTwonSync", payload)
	return true, nil
}

func (h *Handler) TripleTownChangeTurn(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	code := 1
	if len(args) > 0 {
		code = parseIntArg(args[0])
	}
	payload := h.service.TripleTownChangeTurn(ctx.Context, charID, code)
	_ = ctx.Connection.SendCallback("tripleTwonTurnInfo", payload)
	return true, nil
}

func (h *Handler) TripleTownSyncTrunInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	payload := h.service.TripleTownSyncTurnInfo(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("tripleTwonTurnInfo", payload)
	return true, nil
}

func (h *Handler) TripleTownTakeAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	char, claimed := h.service.TripleTownTakeAward(ctx.Context, charID)
	sendCharUPP(ctx, char)
	return claimed, nil
}

func (h *Handler) HulaEntraHole(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appminigame.HulaMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appminigame.HulaMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appminigame.HulaMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appminigame.HulaMapID, "posX": 600, "posY": 600})
	payload := h.service.HulaEntraHole(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetHulaData", payload)
	return true, nil
}

func (h *Handler) SelAnswer(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return 3, nil
	}
	char, code := h.service.SelAnswer(ctx.Context, charID, parseStringArg(args[0]))
	sendCharUPP(ctx, char)
	return code, nil
}

func (h *Handler) SubQuestionApply(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{"f": false}, nil
	}
	res, showPush, rankPush := h.service.SubQuestionApply(ctx.Context, charID)
	if showPush != nil {
		_ = ctx.Connection.SendCallback("onShowQuestion", showPush)
	}
	if rankPush != nil {
		_ = ctx.Connection.SendCallback("onQuestionRank", rankPush)
	}
	return res, nil
}

func (h *Handler) SubAnswer(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return -1, nil
	}
	char, code, nextShow, rankPush, finished := h.service.SubAnswer(ctx.Context, charID, parseStringArg(args[0]))
	sendCharUPP(ctx, char)
	if rankPush != nil {
		_ = ctx.Connection.SendCallback("onQuestionRank", rankPush)
	}
	if nextShow != nil {
		_ = ctx.Connection.SendCallback("onShowQuestion", nextShow)
	}
	if finished {
		_ = ctx.Connection.SendCallback("onQuestionFinish")
	}
	return code, nil
}

func (h *Handler) DropQuestion(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	return h.service.DropQuestion(ctx.Context, charID), nil
}

func (h *Handler) GetQuestionList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return []interface{}{}, nil
	}
	state := 0
	if len(args) > 0 {
		state = parseIntArg(args[0])
	}
	list := h.service.GetQuestionList(ctx.Context, charID, state)
	_ = ctx.Connection.SendCallback("onGetQuestionList", state, list)
	return list, nil
}

func (h *Handler) SubmitQuestion(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) == 0 {
		return false, nil
	}
	m, ok := args[0].(map[string]interface{})
	if !ok {
		return false, nil
	}
	id := parseInt64Arg(m["id"])
	title := parseStringArg(m["title"])
	contact := parseStringArg(m["contact"])
	content := parseStringArg(m["content"])
	list := h.service.SubmitQuestion(ctx.Context, charID, id, title, contact, content)
	_ = ctx.Connection.SendCallback("onGetQuestionList", 0, list)
	return true, nil
}

func (h *Handler) AnswerMQDT(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 3 {
		return map[string]interface{}{"isCorrect": false}, nil
	}
	leaderID := parseInt64Arg(args[0])
	choice := parseStringArg(args[2])
	return h.service.AnswerMQDT(ctx.Context, leaderID, charID, choice), nil
}

func (h *Handler) CompleteMQDT(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	leaderID := charID
	if len(args) > 0 {
		leaderID = parseInt64Arg(args[0])
	}
	char, ok := h.service.CompleteMQDT(ctx.Context, leaderID, charID)
	sendCharUPP(ctx, char)
	return ok, nil
}

func (h *Handler) StartGame(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return nil, nil
	}
	return h.service.StartGame(ctx.Context, charID), nil
}
