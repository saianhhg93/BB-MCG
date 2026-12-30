// Bloody Battle RTMP handlers: getBloodyBattleInfo, getBBPersonalScore, bbLeaveScene, bbTransToSafe.
package bloodybattle

import (
	"strconv"

	appbb "mcgame-server/internal/application/bloodybattle"
	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type Handler struct {
	service      *appbb.Service
	sceneManager *rtmp.SceneManager
	transporter  rtmputils.SceneTransporter
}

func NewHandler(service *appbb.Service, sceneManager *rtmp.SceneManager) *Handler {
	return &Handler{service: service, sceneManager: sceneManager}
}

func (h *Handler) SetSceneTransporter(t rtmputils.SceneTransporter) {
	h.transporter = t
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getBloodyBattleInfo", h.GetBloodyBattleInfo)
	dispatcher.Register("getBBPersonalScore", h.GetBBPersonalScore)
	dispatcher.Register("bbLeaveScene", h.BBLeaveScene)
	dispatcher.Register("bbTransToSafe", h.BBTransToSafe)
	dispatcher.Register("enterBloodyBattle", h.EnterBloodyBattle)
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
	rtmputils.TransportToScene(ctx, h.transporter, h.sceneManager, charID, appbb.BloodyBattleReturnMap, appbb.BloodyBattleReturnX, appbb.BloodyBattleReturnY)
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
	rtmputils.TransportToScene(ctx, h.transporter, h.sceneManager, charID, appbb.BloodyBattleMapID, appbb.BloodyBattleSafeX, appbb.BloodyBattleSafeY)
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
	if h.service != nil && !h.service.EnterArena(ctx.Context, charID) {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", activitytime.Text(activitytime.BloodyBattle, "Huyết Chiến hiện chưa mở cửa (19:30 - 20:00 ICT)."))
		return false, nil
	}
	rtmputils.TransportToScene(ctx, h.transporter, h.sceneManager, charID, appbb.BloodyBattleMapID, appbb.BloodyBattleSafeX, appbb.BloodyBattleSafeY)
	return true, nil
}
