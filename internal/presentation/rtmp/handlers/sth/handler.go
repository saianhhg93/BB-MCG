// Secret Treasure Hunt RTMP handlers covering all 18 STH RPCs (core roll, board stop, ranks, shop).
// sthPlayIsInGroup is a Responder RPC: Flash SecretTreasureHuntPanel.ifShowPanel and the
// canEnterTreasureHunt belongs to the Ảo Cảnh Tầm Bảo icon of the activity bar and opens its envoy (FIX_98).
// H5 port read obj.openflag (event open) and obj.group (true = allowed, i.e. the player is
// not inside a multi-member team) before initView, so it must return an object (FIX_26).
package sth

import (
	"strconv"

	appgroup "mcgame-server/internal/application/group"
	appsth "mcgame-server/internal/application/sth"
	"mcgame-server/internal/infrastructure/rtmp"
)

type MazeReception interface {
	Reception(ctx *rtmp.RPCContext)
}

type Handler struct {
	maze         MazeReception
	service      *appsth.Service
	groupService *appgroup.Service
	rtmpServer   *rtmp.Server
}

func NewHandler(service *appsth.Service, rtmpServer *rtmp.Server) *Handler {
	return &Handler{service: service, rtmpServer: rtmpServer}
}

func (h *Handler) SetMaze(maze MazeReception) { h.maze = maze }

func (h *Handler) SetGroupService(svc *appgroup.Service) {
	h.groupService = svc
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getSecretTreasureHuntData", h.GetSecretTreasureHuntData)
	dispatcher.Register("getSTHScoreRank", h.GetSTHScoreRank)
	dispatcher.Register("getSTHSpeedRank", h.GetSTHSpeedRank)
	dispatcher.Register("SecretTreasureHuntGo", h.SecretTreasureHuntGo)
	dispatcher.Register("SecretTreasureHuntGoXY", h.SecretTreasureHuntGoXY)
	dispatcher.Register("getSecretTreasureHuntLiJiGold", h.GetSecretTreasureHuntLiJiGold)
	dispatcher.Register("autoPlaySecretTreasureHunt", h.AutoPlaySecretTreasureHunt)
	dispatcher.Register("AutoPlaySecretTreasureHuntLiJi", h.AutoPlaySecretTreasureHuntLiJi)
	dispatcher.Register("autoSecretTeasureHuntComplete", h.AutoSecretTeasureHuntComplete)
	dispatcher.Register("stopAutoPlaySecretTreasureHunt", h.StopAutoPlaySecretTreasureHunt)
	dispatcher.Register("afterSTHPlayerStop", h.AfterSTHPlayerStop)
	dispatcher.Register("buySecTreaHuntSZ", h.BuySecTreaHuntSZ)
	dispatcher.Register("friendSecTreaHuntJiechu", h.FriendSecTreaHuntJiechu)
	dispatcher.Register("getTreaHuntJiechuGold", h.GetTreaHuntJiechuGold)
	dispatcher.Register("SecTreaHuntGoldJiechu", h.SecTreaHuntGoldJiechu)
	dispatcher.Register("setSTHIfCheck", h.SetSTHIfCheck)
	dispatcher.Register("STHCancelTrip", h.STHCancelTrip)
	dispatcher.Register("STHForHelp", h.STHForHelp)
	dispatcher.Register("canEnterTreasureHunt", h.CanEnterTreasureHunt)
	dispatcher.Register("sthPlayIsInGroup", h.STHPlayIsInGroup)
}

func (h *Handler) CanEnterTreasureHunt(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "type": 0}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return map[string]interface{}{"flag": false, "type": 0}, nil
	}
	if h.maze != nil {
		h.maze.Reception(ctx)
		return map[string]interface{}{"flag": true, "type": 1}, nil
	}
	_, _, _ = h.service.GetData(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onSTHShowPanel")
	return map[string]interface{}{"flag": true, "type": 1}, nil
}

func (h *Handler) STHPlayIsInGroup(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 {
		return map[string]interface{}{"openflag": false, "group": false}, nil
	}
	inTeam := false
	if h.groupService != nil {
		grp, err := h.groupService.GetGroupByMember(ctx.Context, ctx.Connection.GetCharacterID())
		inTeam = err == nil && grp != nil && len(grp.Members) > 1
	}
	return map[string]interface{}{"openflag": true, "group": !inTeam}, nil
}

func (h *Handler) GetSecretTreasureHuntData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	d, cp, au := h.service.GetData(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onSecretTreasureHuntGetData", d, cp, au)
	return nil, nil
}

func (h *Handler) GetSTHScoreRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onGetSTHScoreRank", h.service.ListScoreRank(ctx.Context))
	return nil, nil
}

func (h *Handler) GetSTHSpeedRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onGetSTHSpeedRank", h.service.ListSpeedRank(ctx.Context))
	return nil, nil
}

func (h *Handler) SecretTreasureHuntGo(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"num": 0}, nil
	}
	step, errCode := h.service.RollNormal(ctx.Context, ctx.Connection.GetCharacterID())
	if errCode > 0 {
		_ = ctx.Connection.SendCallback("onSTHSysMidNote", errCode)
		return map[string]interface{}{"num": 0}, nil
	}
	return map[string]interface{}{"num": step}, nil
}

func (h *Handler) SecretTreasureHuntGoXY(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return map[string]interface{}{"num": 0}, nil
	}
	step, ok := parseSTHInt(args[0])
	if !ok {
		return map[string]interface{}{"num": 0}, nil
	}
	resStep, errCode := h.service.RollLucky(ctx.Context, ctx.Connection.GetCharacterID(), step)
	if errCode > 0 {
		_ = ctx.Connection.SendCallback("onSTHSysMidNote", errCode)
		return map[string]interface{}{"num": 0}, nil
	}
	return map[string]interface{}{"num": resStep}, nil
}

func (h *Handler) AfterSTHPlayerStop(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	res := h.service.ResolveStop(ctx.Context, ctx.Connection.GetCharacterID())
	if res.Char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"moneyBind": res.Char.MoneyBind,
			"exp":       res.Char.CumulativeExpCapped(),
		})
	}
	if res.TrapType > 0 {
		_ = ctx.Connection.SendCallback("onSetSecTreaHuntCanPlay", false, res.TrapType)
	} else {
		_ = ctx.Connection.SendCallback("onSetSecTreaHuntPlayStop", res.EventType, res.Param)
	}
	return nil, nil
}

func parseSTHInt(raw interface{}) (int, bool) {
	n, ok := parseSTHInt64(raw)
	return int(n), ok
}

func parseSTHInt64(raw interface{}) (int64, bool) {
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
