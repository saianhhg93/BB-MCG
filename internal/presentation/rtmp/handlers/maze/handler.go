// Maze RTMP handlers covering all 14 Maze RPCs (AS3 + H5 wire compatible).
package maze

import (
	appmaze "mcgame-server/internal/application/maze"
	"mcgame-server/internal/infrastructure/rtmp"
)

type Handler struct {
	service      *appmaze.Service
	sceneManager *rtmp.SceneManager
}

func NewHandler(service *appmaze.Service, sceneManager *rtmp.SceneManager) *Handler {
	return &Handler{service: service, sceneManager: sceneManager}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getMazePreDate", h.GetMazePreDate)
	dispatcher.Register("refreshMaze", h.RefreshMaze)
	dispatcher.Register("enterMaze", h.EnterMaze)
	dispatcher.Register("getMazeData", h.GetMazeData)
	dispatcher.Register("mazeLeave", h.MazeLeave)
	dispatcher.Register("mazeBuyRecoverNum", h.MazeBuyRecoverNum)
	dispatcher.Register("mazeBuySkipNum", h.MazeBuySkipNum)
	dispatcher.Register("mazeConfirm", h.MazeConfirm)
	dispatcher.Register("mazeSkip", h.MazeSkip)
	dispatcher.Register("answerMazeQuestion", h.AnswerMazeQuestion)
	dispatcher.Register("getMazeShopItem", h.GetMazeShopItem)
	dispatcher.Register("buyMazeShopItem", h.BuyMazeShopItem)
	dispatcher.Register("getMazeLottery", h.GetMazeLottery)
	dispatcher.Register("getFLottData", h.GetFLottData)
	dispatcher.Register("mazeDrop", h.MazeDrop)
}

func (h *Handler) GetMazePreDate(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"preData": map[string]interface{}{"level": 1, "cost": 5, "refreshNumFree": 0, "enterNumRemain": 0}}, nil
	}
	return h.service.GetPreData(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) RefreshMaze(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"preData": map[string]interface{}{"level": 1, "cost": 5, "refreshNumFree": 0, "enterNumRemain": 0}}, nil
	}
	char, res := h.service.Refresh(ctx.Context, ctx.Connection.GetCharacterID())
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return res, nil
}

func (h *Handler) EnterMaze(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if !h.service.Enter(ctx.Context, charID) {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần cấp độ 120 trở lên và còn lượt Mê Cung hôm nay.")
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appmaze.MazeMapTemplateID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appmaze.MazeMapTemplateID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appmaze.MazeMapTemplateID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appmaze.MazeMapTemplateID, "posX": 600, "posY": 600})
	return true, nil
}

func (h *Handler) GetMazeData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	mazeData, buffMap := h.service.GetMazeData(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("upMazeBuff", buffMap)
	return mazeData, nil
}

func (h *Handler) MazeLeave(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return true, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.service.Leave(ctx.Context, charID)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appmaze.MazeReturnMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appmaze.MazeReturnMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appmaze.MazeReturnMapID, charID)
	_ = ctx.Connection.SendCallback("leaveMaze")
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appmaze.MazeReturnMapID, "posX": appmaze.MazeReturnX, "posY": appmaze.MazeReturnY})
	return true, nil
}

func (h *Handler) MazeBuyRecoverNum(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	char, data, ok := h.service.BuyRecover(ctx.Context, ctx.Connection.GetCharacterID())
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return data, nil
}

func (h *Handler) MazeBuySkipNum(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	char, data, ok := h.service.BuySkip(ctx.Context, ctx.Connection.GetCharacterID())
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return data, nil
}

func (h *Handler) MazeConfirm(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	data, _, char := h.service.ConfirmStep(ctx.Context, ctx.Connection.GetCharacterID())
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "exp": char.CumulativeExpCapped()})
	}
	_ = ctx.Connection.SendCallback("updateMazeInfoData", data)
	return data, nil
}

func (h *Handler) MazeSkip(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	data, _ := h.service.SkipStep(ctx.Context, ctx.Connection.GetCharacterID())
	return data, nil
}

func (h *Handler) AnswerMazeQuestion(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return nil, nil
	}
	ansNum, _ := parseMazeInt(req["answerNum"])
	rightNum, _ := parseMazeInt(req["rightNum"])
	if char := h.service.AnswerQuestion(ctx.Context, ctx.Connection.GetCharacterID(), ansNum, rightNum); char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "exp": char.CumulativeExpCapped()})
	}
	return nil, nil
}

func (h *Handler) GetMazeShopItem(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetShopItems(ctx.Context), nil
}

func (h *Handler) BuyMazeShopItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return 0, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return 0, nil
	}
	sid, _ := parseMazeInt(req["sid"])
	idx, _ := parseMazeInt(req["index"])
	char, resIdx := h.service.BuyShopItem(ctx.Context, ctx.Connection.GetCharacterID(), sid, idx)
	if resIdx > 0 && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return resIdx, nil
}

func (h *Handler) GetMazeLottery(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"index": 1}, nil
	}
	idx := h.service.LotteryDraw(ctx.Context, ctx.Connection.GetCharacterID())
	return map[string]interface{}{"index": idx}, nil
}

func (h *Handler) MazeDrop(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return map[string]interface{}{"index": 0, "dropNum": 0}, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return map[string]interface{}{"index": 0, "dropNum": 0}, nil
	}
	idx, _ := parseMazeInt(req["index"])
	char, dropNum, okDrop := h.service.DropLotterySeat(ctx.Context, ctx.Connection.GetCharacterID(), idx)
	if !okDrop {
		return map[string]interface{}{"index": 0, "dropNum": dropNum}, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return map[string]interface{}{"index": idx, "dropNum": dropNum}, nil
}

func (h *Handler) GetFLottData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	payload := h.service.GetShopItems(ctx.Context)
	_ = ctx.Connection.SendCallback("showMazeLotteryPanel", payload)
	return payload, nil
}

func parseMazeInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}
