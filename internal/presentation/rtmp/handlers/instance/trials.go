// Open-sourced by BaoLT

// Trials (Vùng Đất Rèn Luyện) RTMP/WebSocket handlers covering panel init,
// floor entry/exit, weekly/first-kill awards, and active run timer HUD.
// trialsPanelInit is strictly a Responder RPC and must not push
// onUpdateTrialsCharData, which triggers #1069 trialsBtn00 on Flash when nf is 0
// and a refresh loop on H5. Map transitions use transportTo (onSceneEnter).
package instance

import (
	appinstance "mcgame-server/internal/application/instance"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) TrialsPanelInit(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{
			"m":  appinstance.TrialsMaxAttempts,
			"n":  0,
			"t":  float64(0),
			"ut": "0|0|0",
			"kt": map[string]interface{}{},
			"a":  map[string]interface{}{},
			"at": "0|0|0",
			"sc": map[string]interface{}{},
			"nf": 1,
		}, nil
	}
	return h.service.TrialsPanelInit(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) TrialsStart(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return false, nil
	}
	if !appinstance.TrialsOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return false, nil
	}
	floor, ok := parseInstInt(args[0])
	if !ok {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	targetMap, patch, hud, started := h.service.TrialsStart(ctx.Context, charID, floor)
	if !started {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ điều kiện mở tầng Thí Luyện này.")
		return false, nil
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	h.transportTo(ctx, charID, oldMap, targetMap, 500, 500)
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, charID, "38", 1)
	}
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", patch)
	_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", hud)
	return true, nil
}

func (h *Handler) TrialsOut(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.service.TrialsOut(ctx.Context, charID)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	h.transportTo(ctx, charID, oldMap, appinstance.SafeReturnMapID, appinstance.SafeReturnX, appinstance.SafeReturnY)
	return true, nil
}

func (h *Handler) TrialsAwardTake(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	if !appinstance.TrialsOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return false, nil
	}
	weekKey, ok := h.service.TrialsAwardTake(ctx.Context, ctx.Connection.GetCharacterID())
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn đã nhận thưởng tuần Thí Luyện này rồi.")
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", map[string]interface{}{"at": weekKey})
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã nhận phần thưởng tuần Thí Luyện.")
	return true, nil
}

func (h *Handler) TrialsFirstKillAwardTake(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return false, nil
	}
	if !appinstance.TrialsOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return false, nil
	}
	floor, ok := parseInstInt(args[0])
	if !ok {
		return false, nil
	}
	patch, granted := h.service.TrialsFirstKillAwardTake(ctx.Context, ctx.Connection.GetCharacterID(), floor)
	if !granted {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Chưa đủ điều kiện nhận thưởng vượt tầng lần đầu.")
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", patch)
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã nhận thưởng qua ải lần đầu.")
	return true, nil
}

func (h *Handler) TrialsTimerAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	return h.service.TrialsTimerAward(ctx.Context, ctx.Connection.GetCharacterID()), nil
}
