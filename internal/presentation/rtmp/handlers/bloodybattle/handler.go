// Bloody Battle RTMP handlers: getBloodyBattleInfo, getBBPersonalScore, bbLeaveScene, bbTransToSafe.
package bloodybattle

import (
	"strconv"

	appbb "mcgame-server/internal/application/bloodybattle"
	"mcgame-server/internal/infrastructure/rtmp"
)

type Handler struct {
	service      *appbb.Service
	sceneManager *rtmp.SceneManager
}

func NewHandler(service *appbb.Service, sceneManager *rtmp.SceneManager) *Handler {
	return &Handler{service: service, sceneManager: sceneManager}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getBloodyBattleInfo", h.GetBloodyBattleInfo)
	dispatcher.Register("getBBPersonalScore", h.GetBBPersonalScore)
	dispatcher.Register("bbLeaveScene", h.BBLeaveScene)
	dispatcher.Register("bbTransToSafe", h.BBTransToSafe)
	dispatcher.Register("enterBloodyBattle", h.EnterBloodyBattle)
	dispatcher.Register("dotaGetPanelData", h.DotaGetPanelData)
	dispatcher.Register("dotaGetRankAward", h.DotaGetRankAward)
}

func (h *Handler) GetBloodyBattleInfo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return map[string]interface{}{"state": 1, "rank": []interface{}{}, "lastTime": 0, "curHp": 0, "lastCreNum": 0}, nil
	}
	return h.service.GetInfo(ctx.Context), nil
}

func (h *Handler) GetBBPersonalScore(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.service == nil || ctx == nil {
		return float64(0), nil
	}
	charID := int64(0)
	if len(args) > 0 && args[0] != nil {
		switch v := args[0].(type) {
		case int64:
			charID = v
		case int:
			charID = int64(v)
		case float64:
			charID = int64(v)
		case string:
			charID, _ = strconv.ParseInt(v, 10, 64)
		}
	}
	if charID <= 0 && ctx.Connection != nil {
		charID = ctx.Connection.GetCharacterID()
	}
	return float64(h.service.GetPersonalScore(ctx.Context, charID)), nil
}

func (h *Handler) BBLeaveScene(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	if h.service != nil {
		h.service.LeaveToCity(ctx.Context, charID)
	}
	_ = ctx.Connection.SendCallback("showPanelOutBloodyBattle")
	oldMap, _ := ctx.Connection.GetSceneInfo()
	chID := ctx.Connection.GetChannelID()
	if h.sceneManager != nil && oldMap != appbb.BloodyBattleReturnMap {
		h.sceneManager.MoveToScene(chID, oldMap, appbb.BloodyBattleReturnMap, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appbb.BloodyBattleReturnMap, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
		"mapId": appbb.BloodyBattleReturnMap,
		"posX":  appbb.BloodyBattleReturnX,
		"posY":  appbb.BloodyBattleReturnY,
	})
	return nil, nil
}

func (h *Handler) BBTransToSafe(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	if h.service != nil {
		h.service.MoveToSafeSpot(ctx.Context, charID)
	}
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
		"mapId": appbb.BloodyBattleMapID,
		"posX":  appbb.BloodyBattleSafeX,
		"posY":  appbb.BloodyBattleSafeY,
	})
	return nil, nil
}

func (h *Handler) EnterBloodyBattle(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	chID := ctx.Connection.GetChannelID()
	if h.sceneManager != nil && oldMap != appbb.BloodyBattleMapID {
		h.sceneManager.MoveToScene(chID, oldMap, appbb.BloodyBattleMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appbb.BloodyBattleMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
		"mapId": appbb.BloodyBattleMapID,
		"posX":  appbb.BloodyBattleSafeX,
		"posY":  appbb.BloodyBattleSafeY,
	})
	return true, nil
}

func (h *Handler) DotaGetPanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	var data map[string]interface{}
	if h.service == nil {
		data = map[string]interface{}{"state": 0, "rank": []interface{}{}}
	} else {
		data = h.service.GetInfo(ctx.Context)
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onDataGetPanelData", data)
	}
	return data, nil
}

func (h *Handler) DotaGetRankAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	score := h.service.GetPersonalScore(ctx.Context, ctx.Connection.GetCharacterID())
	return score > 0, nil
}
