// RTMP handlers for multi-dungeon auto completion (FIX_90), backed by internal/application/autodungeon.
package quest

import (
	"fmt"

	"mcgame-server/internal/application/autodungeon"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) SetAutoDungeonService(svc *autodungeon.Service) {
	h.autoDungeon = svc
}

func (h *Handler) GetAutoTaskData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoDungeon == nil {
		return map[string]interface{}{}, nil
	}
	wire := h.autoDungeon.BuildWire(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onAutoTaskLogin", wire)
	return wire, nil
}

func (h *Handler) AutoTaskStart(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoDungeon == nil || len(args) < 1 {
		return nil, nil
	}
	tid, ok := parseAutoInt(args[0])
	if !ok {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	res := h.autoDungeon.Start(ctx.Context, charID, tid)
	if !res.OK {
		if res.Message != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Message)
		}
		if res.Wire != nil {
			_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
		}
		return nil, nil
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, res.BagChanges)
	if res.Char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": res.Char.MoneyBind, "money": res.Char.Money})
	}
	_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
	return nil, nil
}

func (h *Handler) AutoTaskCancel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoDungeon == nil || len(args) < 1 {
		return nil, nil
	}
	tid, ok := parseAutoInt(args[0])
	if !ok {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	res := h.autoDungeon.Cancel(ctx.Context, charID, tid)
	if !res.OK {
		if res.Message != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Message)
		}
		if res.Wire != nil {
			_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
		}
		return nil, nil
	}
	if res.Refunded {
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, res.BagChanges)
		if res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": res.Char.MoneyBind, "money": res.Char.Money})
		}
	} else if res.Char != nil && (res.ExpGained > 0 || res.LeveledUp) {
		rtmputils.SendExpAndLevelUpWithRefresh(ctx.Context, ctx.Connection, h.itemService, res.Char, res.ExpGained, res.LeveledUp)
	}
	_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
	return nil, nil
}

func (h *Handler) AutoTaskComplete(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoDungeon == nil || len(args) < 1 {
		return nil, nil
	}
	tid, ok := parseAutoInt(args[0])
	if !ok {
		return nil, nil
	}
	wire := h.autoDungeon.Complete(ctx.Context, ctx.Connection.GetCharacterID(), tid)
	_ = ctx.Connection.SendCallback("onAutoTaskStart", wire)
	return nil, nil
}

func (h *Handler) AutoTaskCompleteByGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoDungeon == nil || len(args) < 2 {
		return nil, nil
	}
	tid, ok := parseAutoInt(args[0])
	if !ok {
		return nil, nil
	}
	preview, _ := args[1].(bool)
	res := h.autoDungeon.CompleteByGold(ctx.Context, ctx.Connection.GetCharacterID(), tid, preview)
	if preview {
		if !res.OK && res.Message != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Message)
		}
		return res.GoldCost, nil
	}
	if !res.OK {
		if res.Message != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Message)
		}
		if res.Wire != nil {
			_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
		}
		return nil, nil
	}
	if res.Char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Char.Gold})
	}
	_ = ctx.Connection.SendCallback("onAutoTaskCompleteByGold", res.Wire)
	return nil, nil
}

func (h *Handler) AutoTaskGetAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoDungeon == nil || len(args) < 1 {
		return nil, nil
	}
	tid, ok := parseAutoInt(args[0])
	if !ok {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	res := h.autoDungeon.GetAward(ctx.Context, charID, tid)
	if !res.OK {
		if res.Message != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Message)
		}
		if res.Wire != nil {
			_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
		}
		return nil, nil
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, res.BagChanges)
	if res.MoneyBind > 0 {
		totalMB := int64(0)
		if res.Char != nil {
			totalMB = res.Char.MoneyBind
		}
		_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(res.MoneyBind), totalMB)
	}
	if res.Char != nil && (res.ExpGained > 0 || res.LeveledUp) {
		rtmputils.SendExpAndLevelUpWithRefresh(ctx.Context, ctx.Connection, h.itemService, res.Char, res.ExpGained, res.LeveledUp)
	}
	_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Nhận thưởng %s: %d EXP, %d bạc khoá.", res.DungeonName, res.ExpGained, res.MoneyBind))
	_ = ctx.Connection.SendCallback("onAutoTaskStart", res.Wire)
	return nil, nil
}
