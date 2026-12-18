// TripleTown, Hula, Quiz, GM Tickets, MQDT, and CardGamePoker RTMP handlers (14 RPCs).
package minigame

import (
	appminigame "mcgame-server/internal/application/minigame"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) TripleTownEnter(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return false, nil
	}
	rtmputils.TransportToScene(ctx, h.transporter, h.sceneManager, charID, appminigame.TripleTownMapID, 600, 600)
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, charID, "26", 1)
	}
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
	rtmputils.TransportToScene(ctx, h.transporter, h.sceneManager, charID, appminigame.HulaMapID, 600, 600)
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, charID, "26", 1)
	}
	payload := h.service.HulaEntraHole(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetHulaData", payload)
	return true, nil
}

func (h *Handler) TripleTownNpcBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	instID := parseIntArg(args[0])
	param := 0
	if len(args) > 1 {
		param = parseIntArg(args[1])
	}
	killPayload, turnPayload, endPayload := h.service.TripleTownNpcBattle(ctx.Context, charID, instID, param)
	_ = ctx.Connection.SendCallback("onTripleKill", killPayload)
	_ = ctx.Connection.SendCallback("tripleTwonTurnInfo", turnPayload)
	_ = ctx.Connection.SendCallback("tripleTownBattleEnd", endPayload)
	return nil, nil
}

func (h *Handler) TripleTownNpcSwap(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	instID := parseIntArg(args[0])
	targetInstID := parseIntArg(args[1])
	payload := h.service.TripleTownNpcSwap(ctx.Context, charID, instID, targetInstID)
	_ = ctx.Connection.SendCallback("onSwapTripleNpc", payload)
	return nil, nil
}

func (h *Handler) HulaAskBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	index := parseIntArg(args[0])
	popPayload, endPayload, hulaData := h.service.HulaAskBattle(ctx.Context, charID, index)
	_ = ctx.Connection.SendCallback("onHulaPop", popPayload)
	_ = ctx.Connection.SendCallback("onHulaBattleEnd", endPayload)
	_ = ctx.Connection.SendCallback("onGetHulaData", hulaData)
	return nil, nil
}

func (h *Handler) HulaChangeColor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	index := parseIntArg(args[0])
	colorCode := parseIntArg(args[1])
	payload := h.service.HulaChangeColor(ctx.Context, charID, index, colorCode)
	_ = ctx.Connection.SendCallback("onHulaChange", payload)
	return nil, nil
}

func (h *Handler) HulaNpcAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	index := parseIntArg(args[0])
	char, payload := h.service.HulaNpcAward(ctx.Context, charID, index)
	sendCharUPP(ctx, char)
	_ = ctx.Connection.SendCallback("onHulaNPCAward", payload)
	return nil, nil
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
		if h.dailyActRecorder != nil {
			_ = h.dailyActRecorder.RecordTask(ctx.Context, charID, "26", 1)
		}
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
