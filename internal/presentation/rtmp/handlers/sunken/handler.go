// Sunken City RTMP handlers: sunkenGetData, sunkenEnter, sunkenLeave, sunkenTopAwardTake (4 RPCs).
package sunken

import (
	"context"

	appgroup "mcgame-server/internal/application/group"
	appsunken "mcgame-server/internal/application/sunken"
	"mcgame-server/internal/infrastructure/rtmp"
)

type Handler struct {
	service      *appsunken.Service
	groupService *appgroup.Service
	sceneManager *rtmp.SceneManager
}

func NewHandler(service *appsunken.Service, groupService *appgroup.Service, sceneManager *rtmp.SceneManager) *Handler {
	return &Handler{
		service:      service,
		groupService: groupService,
		sceneManager: sceneManager,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("sunkenGetData", h.SunkenGetData)
	dispatcher.Register("sunkenEnter", h.SunkenEnter)
	dispatcher.Register("sunkenLeave", h.SunkenLeave)
	dispatcher.Register("sunkenTopAwardTake", h.SunkenTopAwardTake)
	dispatcher.Register("dxdGetIn", h.DXDGetIn)
}

func (h *Handler) partyMemberIDs(ctx context.Context, charID int64) []int64 {
	if h.groupService == nil || charID <= 0 {
		return nil
	}
	grp, err := h.groupService.GetGroupByMember(ctx, charID)
	if err != nil || grp == nil {
		return nil
	}
	ids := make([]int64, 0, len(grp.Members))
	for _, m := range grp.Members {
		ids = append(ids, m.CharID)
	}
	return ids
}

func (h *Handler) SunkenGetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	return h.service.GetData(ctx.Context, charID, h.partyMemberIDs(ctx.Context, charID)), nil
}

func (h *Handler) DXDGetIn(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	_, resp := h.service.Enter(ctx.Context, charID, h.partyMemberIDs(ctx.Context, charID))
	ok, _ := resp["f"].(bool)
	return ok, nil
}

func (h *Handler) SunkenEnter(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"f": false, "e": "SUNKEN_ERR_CLOSED"}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	res, stateDTO := h.service.Enter(ctx.Context, charID, h.partyMemberIDs(ctx.Context, charID))
	if flag, _ := res["f"].(bool); flag && stateDTO != nil {
		oldMap, _ := ctx.Connection.GetSceneInfo()
		if h.sceneManager != nil && oldMap != appsunken.SunkenStartMapID {
			h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appsunken.SunkenStartMapID, ctx.Connection)
		}
		ctx.Connection.SetSceneInfo(appsunken.SunkenStartMapID, charID)
		_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
			"mapId": appsunken.SunkenStartMapID,
			"posX":  600,
			"posY":  600,
		})
		_ = ctx.Connection.SendCallback("onSunkenState", stateDTO)
	}
	return res, nil
}

func (h *Handler) SunkenLeave(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return true, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.service.Leave(ctx.Context, charID)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appsunken.SunkenPortMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appsunken.SunkenPortMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appsunken.SunkenPortMapID, charID)
	_ = ctx.Connection.SendCallback("onSunkenState", nil)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
		"mapId": appsunken.SunkenPortMapID,
		"posX":  800,
		"posY":  600,
	})
	return true, nil
}

func (h *Handler) SunkenTopAwardTake(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	char, ok := h.service.TakeTopAward(ctx.Context, ctx.Connection.GetCharacterID())
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"mcbeans": char.MCBeans})
	}
	return ok, nil
}
