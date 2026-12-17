// Magic King RTMP handlers: 9 RPCs for H5 tournament snapshot, formation, enroll, award, mobai, practice, replay, transport.
package magicking

import (
	"strconv"

	appmk "mcgame-server/internal/application/magicking"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/internal/infrastructure/rtmp"
)

type Handler struct {
	service      *appmk.Service
	sceneManager *rtmp.SceneManager
}

func NewHandler(service *appmk.Service, sceneManager *rtmp.SceneManager) *Handler {
	return &Handler{service: service, sceneManager: sceneManager}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("magicKingGetData", h.MagicKingGetData)
	dispatcher.Register("magicKingEnroll", h.MagicKingEnroll)
	dispatcher.Register("magicKingGetAward", h.MagicKingGetAward)
	dispatcher.Register("magicKingMobai", h.MagicKingMobai)
	dispatcher.Register("magicKingPractice", h.MagicKingPractice)
	dispatcher.Register("magicKingPracticeQuit", h.MagicKingPracticeQuit)
	dispatcher.Register("magicKingReplay", h.MagicKingReplay)
	dispatcher.Register("magicKingSaveFormation", h.MagicKingSaveFormation)
	dispatcher.Register("magicKingTransport", h.MagicKingTransport)
}

func (h *Handler) MagicKingGetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"state": 0}, nil
	}
	return h.service.GetData(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) MagicKingSaveFormation(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return map[string]interface{}{"flag": false, "data": 3}, nil
	}
	seats := parseMKSeats(args[0])
	swapped := false
	if len(args) >= 2 {
		swapped, _ = args[1].(bool)
	}
	return h.service.SaveFormation(ctx.Context, ctx.Connection.GetCharacterID(), seats, swapped), nil
}

func (h *Handler) MagicKingEnroll(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": -1}, nil
	}
	return h.service.Enroll(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) MagicKingGetAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return map[string]interface{}{"flag": false}, nil
	}
	awardType, ok := parseMKInt(args[0])
	if !ok {
		return map[string]interface{}{"flag": false}, nil
	}
	claimed := h.service.ClaimAward(ctx.Context, ctx.Connection.GetCharacterID(), awardType)
	_ = ctx.Connection.SendCallback("onMagicKingAward", map[string]interface{}{"flag": claimed})
	return map[string]interface{}{"flag": claimed}, nil
}

func (h *Handler) MagicKingMobai(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return 39, nil
	}
	idx, ok := parseMKInt(args[0])
	if !ok {
		return 39, nil
	}
	code, char := h.service.Mobai(ctx.Context, ctx.Connection.GetCharacterID(), idx)
	if char != nil && code == appmk.MKPracticeFreeMsg {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold":      char.Gold,
			"money":     char.Money,
			"moneyBind": char.MoneyBind,
		})
	}
	return code, nil
}

func (h *Handler) MagicKingPractice(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": -1}, nil
	}
	res, roundEvt, endEvt := h.service.Practice(ctx.Context, ctx.Connection.GetCharacterID())
	if flag, _ := res["flag"].(bool); flag {
		if roundEvt != nil {
			_ = ctx.Connection.SendCallback("onMagicKingPracticeRound", roundEvt)
		}
		if endEvt != nil {
			_ = ctx.Connection.SendCallback("onMagicKingPracticeEnd", endEvt)
		}
	}
	return res, nil
}

func (h *Handler) MagicKingPracticeQuit(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": -1}, nil
	}
	res, endEvt := h.service.PracticeQuit(ctx.Context, ctx.Connection.GetCharacterID())
	if flag, _ := res["flag"].(bool); flag && endEvt != nil {
		_ = ctx.Connection.SendCallback("onMagicKingPracticeEnd", endEvt)
	}
	return res, nil
}

func (h *Handler) MagicKingReplay(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"flag": false, "data": 2}, nil
	}
	stage, idx := 1, 0
	if len(args) >= 1 {
		if v, ok := parseMKInt(args[0]); ok {
			stage = v
		}
	}
	if len(args) >= 2 {
		if v, ok := parseMKInt(args[1]); ok {
			idx = v
		}
	}
	return h.service.Replay(ctx.Context, stage, idx), nil
}

func (h *Handler) MagicKingTransport(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if !h.service.Transport(ctx.Context, charID) {
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	if h.sceneManager != nil && oldMap != appmk.MKArenaMapID {
		h.sceneManager.MoveToScene(ctx.Connection.GetChannelID(), oldMap, appmk.MKArenaMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appmk.MKArenaMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
		"mapId": appmk.MKArenaMapID,
		"posX":  900,
		"posY":  700,
	})
	return true, nil
}

func parseMKSeats(raw interface{}) []domainpk.MagicKingSeat {
	var out []domainpk.MagicKingSeat
	arr, ok := raw.([]interface{})
	if !ok {
		return out
	}
	for _, entry := range arr {
		m, ok := entry.(map[string]interface{})
		if !ok || m == nil {
			continue
		}
		pos, okPos := parseMKInt(m["pos"])
		pid, okPID := parseMKInt64(m["pid"])
		if okPos && okPID && pid > 0 {
			out = append(out, domainpk.MagicKingSeat{Pos: pos, PID: pid})
		}
	}
	return out
}

func parseMKInt(raw interface{}) (int, bool) {
	n, ok := parseMKInt64(raw)
	return int(n), ok
}

func parseMKInt64(raw interface{}) (int64, bool) {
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
