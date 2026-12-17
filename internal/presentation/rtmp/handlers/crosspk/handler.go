// Cross PK and Team Cross PK RTMP handlers (9 RPCs) plus Cross Contention wiring.
package crosspk

import (
	"context"
	"strconv"

	appcross "mcgame-server/internal/application/crosspk"
	appgroup "mcgame-server/internal/application/group"
	"mcgame-server/internal/infrastructure/rtmp"
)

type ReplayProvider func(ctx context.Context, battleID int64) (map[string]interface{}, error)

type Handler struct {
	service      *appcross.Service
	groupService *appgroup.Service
	rtmpServer   *rtmp.Server
	sceneManager *rtmp.SceneManager
	replayFn     ReplayProvider
}

func NewHandler(service *appcross.Service, groupService *appgroup.Service, rtmpServer *rtmp.Server, sceneManager *rtmp.SceneManager, replayFn ReplayProvider) *Handler {
	return &Handler{
		service:      service,
		groupService: groupService,
		rtmpServer:   rtmpServer,
		sceneManager: sceneManager,
		replayFn:     replayFn,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("crossPKLookReplay", h.CrossPKLookReplay)
	dispatcher.Register("crossPKMobai", h.CrossPKMobai)
	dispatcher.Register("crossPKMobaiGetScore", h.CrossPKMobaiGetScore)
	dispatcher.Register("crossPKTransport", h.CrossPKTransport)
	dispatcher.Register("teamCrossPKEnroll", h.TeamCrossPKEnroll)
	dispatcher.Register("teamCrossPKGetAward", h.TeamCrossPKGetAward)
	dispatcher.Register("teamCrossPKGetBetData", h.TeamCrossPKGetBetData)
	dispatcher.Register("teamCrossPKGetData", h.TeamCrossPKGetData)
	dispatcher.Register("teamCrossPKMemberAgree", h.TeamCrossPKMemberAgree)
	dispatcher.Register("teamCrossPKMobai", h.TeamCrossPKMobai)
	h.registerContentionHandlers(dispatcher)
}

func (h *Handler) CrossPKLookReplay(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 1 || h.replayFn == nil {
		return false, nil
	}
	rid, ok := parseCrossInt64(args[0])
	if !ok || rid <= 0 {
		return false, nil
	}
	replay, err := h.replayFn(ctx.Context, rid)
	if err != nil || replay == nil {
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onBattleReplay", replay)
	if rounds, ok := replay["rounds"].([]interface{}); ok {
		_ = ctx.Connection.SendCallback("onBattlePlayList", rounds)
	}
	_ = ctx.Connection.SendCallback("onWatchEnd")
	return true, nil
}

func (h *Handler) CrossPKMobai(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 2 {
		return 1, nil
	}
	idx, ok1 := parseCrossInt(args[0])
	tid, ok2 := parseCrossInt64(args[1])
	if !ok1 || !ok2 {
		return 1, nil
	}
	code, delta, char := h.service.CrossPKMobai(ctx.Context, ctx.Connection.GetCharacterID(), idx, tid)
	if code == 0 {
		_ = ctx.Connection.SendCallback("addTeamPoll", tid, delta)
		if char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
		}
	}
	return code, nil
}

func (h *Handler) CrossPKMobaiGetScore(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onGetLastScore", h.service.ListVotes(ctx.Context))
	return nil, nil
}

func (h *Handler) CrossPKTransport(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.service.TransportToArena(ctx.Context, charID)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appcross.CrossPKArenaMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appcross.CrossPKArenaMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appcross.CrossPKArenaMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{"mapId": appcross.CrossPKArenaMapID, "posX": 900, "posY": 700})
	return true, nil
}

func (h *Handler) TeamCrossPKEnroll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return map[string]interface{}{"flag": false, "data": 1}, nil
	}
	name, _ := args[0].(string)
	res := h.service.EnrollTeam(ctx.Context, ctx.Connection.GetCharacterID(), name)
	_ = ctx.Connection.SendCallback("onTeamCrossPKEnroll", res)
	if flag, _ := res["flag"].(bool); flag {
		_ = ctx.Connection.SendCallback("onGetEnroll", map[string]interface{}{"type": 1, "tName": res["tname"]})
	}
	return res, nil
}

func (h *Handler) TeamCrossPKGetAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return map[string]interface{}{"flag": false}, nil
	}
	awardIdx, ok := parseCrossInt(args[0])
	if !ok {
		return map[string]interface{}{"flag": false}, nil
	}
	char, res := h.service.ClaimTeamAward(ctx.Context, ctx.Connection.GetCharacterID(), awardIdx)
	if char != nil {
		_ = ctx.Connection.SendCallback("onAddMoney", map[string]interface{}{"cbM": 10, "act": 10})
	}
	_ = ctx.Connection.SendCallback("onGetFinalAward", res, awardIdx)
	return res, nil
}

func (h *Handler) TeamCrossPKGetBetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.service == nil {
		return map[string]interface{}{"basicOpen": false, "basicGet": false, "data": map[string]interface{}{}, "team": map[string]interface{}{}}, nil
	}
	return h.service.GetBetData(ctx.Context), nil
}

func (h *Handler) TeamCrossPKMemberAgree(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	agree, _ := args[0].(bool)
	res := h.service.RecordMemberAgree(ctx.Connection.GetCharacterID(), agree)
	_ = ctx.Connection.SendCallback("onTeamCrossPKEnroll", res)
	return nil, nil
}

func (h *Handler) TeamCrossPKMobai(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return 39, nil
	}
	idx, ok := parseCrossInt(args[0])
	if !ok {
		return 39, nil
	}
	code, char := h.service.TeamCrossPKMobai(ctx.Context, ctx.Connection.GetCharacterID(), idx)
	if char != nil && code == 38 {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold":      char.Gold,
			"money":     char.Money,
			"moneyBind": char.MoneyBind,
		})
	}
	return code, nil
}

func parseCrossInt(raw interface{}) (int, bool) {
	n, ok := parseCrossInt64(raw)
	return int(n), ok
}

func parseCrossInt64(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}
