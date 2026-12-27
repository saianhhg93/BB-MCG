// Trials (Vùng Đất Rèn Luyện) RTMP/WebSocket handlers with group entry, atomic rewards, and trialsAwardTakeByGold stub.
package instance

import (
	appinstance "mcgame-server/internal/application/instance"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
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
	oldMap, _ := ctx.Connection.GetSceneInfo()

	var res *appinstance.TrialsEnterResult
	var err error
	if h.stageCombat != nil {
		inGroup, isLeader, isAFK, chars, rErr := h.stageCombat.ResolveStageRoster(ctx.Context, charID, oldMap)
		if rErr != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể kiểm tra thành viên nhóm.")
			return false, nil
		}
		if okLeader, msg := stagerun.ValidatePartyLeader(inGroup, isLeader, isAFK); !okLeader {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
			return false, nil
		}
		res, err = h.service.EnterTrialsFloor(ctx.Context, chars, floor, h.stageCombat.IsCharacterInBattle)
	} else {
		c, cErr := h.charRepo.FindByID(ctx.Context, charID)
		if cErr != nil || c == nil {
			return false, nil
		}
		res, err = h.service.EnterTrialsFloor(ctx.Context, []*domainchar.Character{c}, floor, nil)
	}
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể vào ải Thí Luyện.")
		return false, nil
	}
	if res == nil || !res.OK {
		msg := "Không đủ điều kiện mở tầng Thí Luyện này."
		if res != nil && res.Notice != "" {
			msg = res.Notice
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return false, nil
	}

	for memberID, patch := range res.Patches {
		memberConn := ctx.Connection
		if memberID != charID && h.stageCombat != nil {
			memberConn = h.stageCombat.StageCharacterConn(memberID)
		}
		if memberConn == nil {
			continue
		}
		mOldMap, _ := memberConn.GetSceneInfo()
		mCtx := &rtmp.RPCContext{Context: ctx.Context, ConnID: memberConn.ID, Connection: memberConn}
		h.transportTo(mCtx, memberID, mOldMap, res.TargetMap, res.SafeX, res.SafeY)
		_ = memberConn.SendCallback("onUpdateTrialsCharData", patch)
		_ = memberConn.SendCallback("onUpdateTrialsLifeAndTime", res.HUD)
	}
	return true, nil
}

func (h *Handler) TrialsOut(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.service.TrialsOut(ctx.Context, charID)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	_ = ctx.Connection.SendCallback("onUpdateTrialsLifeAndTime", map[string]interface{}{"num": float64(0), "life": -1})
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
	charID := ctx.Connection.GetCharacterID()
	res := h.service.TrialsAwardTakeDetailed(ctx.Context, charID)
	if !res.OK {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
		return false, nil
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemSvc, charID, res.Changes)
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", map[string]interface{}{"at": res.WeekKey})
	_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
	return true, nil
}

func (h *Handler) TrialsAwardTakeByGold(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
	}
	return false, nil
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
	charID := ctx.Connection.GetCharacterID()
	res := h.service.TrialsFirstKillAwardTakeDetailed(ctx.Context, charID, floor)
	if !res.OK {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
		return false, nil
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemSvc, charID, res.Changes)
	_ = ctx.Connection.SendCallback("onUpdateTrialsCharData", res.Patch)
	_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
	return true, nil
}

func (h *Handler) TrialsTimerAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	return h.service.TrialsTimerAward(ctx.Context, ctx.Connection.GetCharacterID()), nil
}
