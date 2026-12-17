// World Boss RTMP handlers: wbAutoBattle, wbBattleCheck, wbLeaveMap, wbReliveNow, wbStrongBattle, takeWbAward.
package worldboss

import (
	"fmt"

	appwb "mcgame-server/internal/application/worldboss"
	"mcgame-server/internal/infrastructure/rtmp"
)

type Handler struct {
	service      *appwb.Service
	sceneManager *rtmp.SceneManager
	buffSender   appwb.BuffApplier
}

func NewHandler(service *appwb.Service, sceneManager *rtmp.SceneManager, buffSender appwb.BuffApplier) *Handler {
	return &Handler{
		service:      service,
		sceneManager: sceneManager,
		buffSender:   buffSender,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("wbAutoBattle", h.WbAutoBattle)
	dispatcher.Register("wbBattleCheck", h.WbBattleCheck)
	dispatcher.Register("wbLeaveMap", h.WbLeaveMap)
	dispatcher.Register("wbReliveNow", h.WbReliveNow)
	dispatcher.Register("wbStrongBattle", h.WbStrongBattle)
	dispatcher.Register("takeWbAward", h.TakeWbAward)
}

func (h *Handler) WbAutoBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	enabled := false
	if len(args) >= 2 {
		if b, ok := args[1].(bool); ok {
			enabled = b
		}
	}
	_, _ = h.service.SetAutoBattle(ctx.Context, charID, enabled)
	return nil, nil
}

func (h *Handler) WbBattleCheck(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	hpNow, updated, ranks, err := h.service.BattleCheck(ctx.Context, charID)
	if err != nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onClearTimer")
	_ = ctx.Connection.SendCallback("onBossHpChanged", hpNow)
	classID := 1
	if updated != nil {
		classID = updated.ClassID
	}
	globalObj, classObj, myScore := h.service.BuildRankPayloads(ranks, updated, classID)
	_ = ctx.Connection.SendCallback("onUpdateWbRank", globalObj, classObj, myScore)
	return nil, nil
}

func (h *Handler) WbLeaveMap(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onClearWbView", false)
	oldMap, _ := ctx.Connection.GetSceneInfo()
	chID := ctx.Connection.GetChannelID()
	if h.sceneManager != nil && oldMap != appwb.WorldBossSafeMapID {
		h.sceneManager.MoveToScene(chID, oldMap, appwb.WorldBossSafeMapID, ctx.Connection)
	}
	ctx.Connection.SetSceneInfo(appwb.WorldBossSafeMapID, charID)
	_ = ctx.Connection.SendCallback("onChangeScene", map[string]interface{}{
		"mapId": appwb.WorldBossSafeMapID,
		"posX":  appwb.WorldBossSafeX,
		"posY":  appwb.WorldBossSafeY,
	})
	return nil, nil
}

func (h *Handler) WbReliveNow(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	char, hpNow, updated, ranks, err := h.service.ReliveNow(ctx.Context, charID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Cần %d Vàng để hồi sinh ngay.", appwb.WorldBossReliveGold))
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	_ = ctx.Connection.SendCallback("onClearTimer")
	_ = ctx.Connection.SendCallback("onBossHpChanged", hpNow)
	globalObj, classObj, myScore := h.service.BuildRankPayloads(ranks, updated, char.ClassID)
	_ = ctx.Connection.SendCallback("onUpdateWbRank", globalObj, classObj, myScore)
	return nil, nil
}

func (h *Handler) WbStrongBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	inspireType := 0
	switch v := args[0].(type) {
	case int:
		inspireType = v
	case float64:
		inspireType = int(v)
	}
	char, newLv, success, removedIDs, appliedBuff, err := h.service.StrongBattle(ctx.Context, charID, inspireType)
	if err != nil {
		if err == appwb.ErrInsufficientGold {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Vàng không đủ để cổ vũ Boss Thế Giới.")
		} else {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạc không đủ để cổ vũ Boss Thế Giới.")
		}
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"gold":      char.Gold,
		"money":     char.Money,
		"moneyBind": char.MoneyBind,
	})
	if success {
		_ = ctx.Connection.SendCallback("updateWbStrongLabel", newLv)
		for _, rid := range removedIDs {
			_ = ctx.Connection.SendCallback("delBuff", rid)
		}
		if appliedBuff != nil && h.buffSender != nil {
			_ = ctx.Connection.SendCallback("onAddLongBuff", h.buffSender.BuildLongBuffPayload(appliedBuff))
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Cổ vũ thành công! Cấp cổ vũ hiện tại: %d.", newLv))
	} else {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cổ vũ thất bại.")
	}
	return nil, nil
}

func (h *Handler) TakeWbAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	char, result, err := h.service.TakeAward(ctx.Context, charID)
	if err != nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"moneyBind": char.MoneyBind,
		"exp":       char.Experience,
	})
	_ = ctx.Connection.SendCallback("onUpdateWbResult", result)
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã nhận phần thưởng Boss Thế Giới.")
	return nil, nil
}
