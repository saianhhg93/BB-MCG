// Task Sweep RTMP handlers (7 RPCs). Auto Dungeon handlers live in auto_dungeon.go.
package quest

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) InitTaskSweepPanelByClient(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoTaskSweep == nil {
		return nil, nil
	}
	taskIndex, subID, taskType := 0, 1, 1
	if len(args) >= 2 {
		if v, ok := parseAutoInt(args[1]); ok {
			taskIndex = v
		}
	}
	if len(args) >= 3 {
		if v, ok := parseAutoInt(args[2]); ok {
			subID = v
		}
	}
	if len(args) >= 4 {
		if v, ok := parseAutoInt(args[3]); ok {
			taskType = v
		}
	}
	payload := h.autoTaskSweep.InitSweepPanelForChar(ctx.Context, ctx.Connection.GetCharacterID(), taskIndex, subID, taskType)
	_ = ctx.Connection.SendCallback("initTaskSweepPanel", payload)
	return nil, nil
}

func (h *Handler) GetTaskBattleTime(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return true, nil
}

func (h *Handler) TaskSweepSure(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoTaskSweep == nil || len(args) < 3 {
		return map[string]interface{}{"taskId": 0}, nil
	}
	taskID, _ := parseAutoInt(args[0])
	useBook := false
	if len(args) >= 2 {
		useBook, _ = args[1].(bool)
	}
	count, _ := parseAutoInt(args[2])
	idx := 0
	if len(args) >= 4 {
		idx, _ = parseAutoInt(args[3])
	}
	res, char := h.autoTaskSweep.StartSweep(ctx.Context, ctx.Connection.GetCharacterID(), taskID, useBook, count, idx)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "money": char.Money})
	}
	return res, nil
}

func (h *Handler) TaskSweepCancel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoTaskSweep == nil || len(args) < 1 {
		return true, nil
	}
	taskID, _ := parseAutoInt(args[0])
	res := h.autoTaskSweep.CancelSweep(ctx.Context, ctx.Connection.GetCharacterID(), taskID)
	_ = ctx.Connection.SendCallback("onTaskSweepCancel", res)
	return true, nil
}

func (h *Handler) TaskSweepEnd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoTaskSweep == nil || len(args) < 1 {
		return nil, nil
	}
	taskID, _ := parseAutoInt(args[0])
	res, char, ok := h.autoTaskSweep.FinishSweep(ctx.Context, ctx.Connection.GetCharacterID(), taskID, false)
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "exp": char.CumulativeExpCapped()})
	}
	_ = ctx.Connection.SendCallback("onEndBattle", res)
	return nil, nil
}

func (h *Handler) TaskSweepLeftTimeCheck(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoTaskSweep == nil {
		return map[string]interface{}{"gold": 0}, nil
	}
	return h.autoTaskSweep.TaskSweepLeftTimeCheck(ctx.Context, ctx.Connection.GetCharacterID()), nil
}

func (h *Handler) TaskFinishByGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.autoTaskSweep == nil || len(args) < 1 {
		return nil, nil
	}
	taskID, _ := parseAutoInt(args[0])
	mode := 1
	if len(args) >= 2 {
		if v, ok := parseAutoInt(args[1]); ok {
			mode = v
		}
	}
	battleCount := 0
	if len(args) >= 3 {
		if v, ok := parseAutoInt(args[2]); ok {
			battleCount = v
		}
	}
	taskIndex := 0
	if len(args) >= 4 {
		if v, ok := parseAutoInt(args[3]); ok {
			taskIndex = v
		}
	}
	useBook := false
	if len(args) >= 5 {
		useBook, _ = args[4].(bool)
	}
	res, char, ok := h.autoTaskSweep.TaskFinishByGold(ctx.Context, ctx.Connection.GetCharacterID(), taskID, mode, battleCount, taskIndex, useBook)
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ điều kiện hoặc vàng không đủ để hoàn thành quét phụ bản.")
		return nil, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold":      char.Gold,
			"moneyBind": char.MoneyBind,
			"exp":       char.CumulativeExpCapped(),
		})
	}
	_ = ctx.Connection.SendCallback("onEndBattle", res)
	return nil, nil
}

func parseAutoInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}
