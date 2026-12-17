// RTMP handlers for Monster Heart hole opening, resolving, box upgrading, and heart item fusion.
package monsterheart

import (
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) OpenHoleMonsterHeart(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.charIDFromCtx(ctx)
	if !ok || len(args) < 2 || h.service == nil {
		return nil, nil
	}
	box := toInt(args[0])
	holePos := toInt(args[1])

	res, err := h.service.OpenHoleByGold(ctx.Context, charID, box, holePos)
	if err != nil {
		h.logger.Warn("openHoleMonsterHeart failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		wire := stateToWire(res.State)
		_ = ctx.Connection.SendCallback("updateMonsterHeartBox", wire["data"])
		if res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Char.Gold})
		}
	}
	return nil, nil
}

func (h *Handler) OpenHoleMonsterHeartJingang(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.charIDFromCtx(ctx)
	if !ok || len(args) < 2 || h.service == nil {
		return nil, nil
	}
	box := toInt(args[0])
	holePos := toInt(args[1])
	var hintItemID int64
	if len(args) >= 3 {
		if itemKK, okMap := args[2].(map[string]interface{}); okMap {
			if slotObj, okSlot := itemKK["slot"].(map[string]interface{}); okSlot {
				hintItemID = int64(toInt(slotObj["id"]))
			}
		}
	}

	res, err := h.service.OpenHoleByDiamond(ctx.Context, charID, box, holePos, hintItemID)
	if err != nil {
		h.logger.Warn("openHoleMonsterHeartJingang failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		h.pushMaterialDeltas(ctx, res.Consumed)
		wire := stateToWire(res.State)
		_ = ctx.Connection.SendCallback("updateMonsterHeartBox", wire["data"])
	}
	return nil, nil
}

func (h *Handler) ResolveMonsterHeart(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.charIDFromCtx(ctx)
	if !ok || len(args) < 2 || h.service == nil {
		return nil, nil
	}
	heartTplID := toInt(args[0])
	count := toInt(args[1])

	res, err := h.service.ResolveHeart(ctx.Context, charID, heartTplID, count)
	if err != nil {
		h.logger.Warn("resolveMonsterHeart failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		wire := stateToWire(res.State)
		_ = ctx.Connection.SendCallback("updateMonsterHeartBagByType", wire["bag"], float64(res.HeartType))
		if res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"monsterHeart": res.Char.MonsterHeart})
		}
	}
	return nil, nil
}

func (h *Handler) UpgradeMonsterHeartBox(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.charIDFromCtx(ctx)
	if !ok || len(args) < 1 || h.service == nil {
		return nil, nil
	}
	box := toInt(args[0])

	res, err := h.service.UpgradeBox(ctx.Context, charID, box)
	if err != nil {
		h.logger.Warn("upgradeMonsterHeartBox failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpgradeMonsterHeartBox", res.HeartBoxLevWire)
		if res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"monsterHeart": res.Char.MonsterHeart,
				"gold":         res.Char.Gold,
			})
		}
	}
	h.pushViewProps(ctx, charID)
	return nil, nil
}

func (h *Handler) UpgradeMonsterHeartItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.charIDFromCtx(ctx)
	if !ok || len(args) < 5 || h.service == nil {
		return nil, nil
	}
	isAll := toBool(args[0])
	heartTplID := toInt(args[1])
	batchSize := toInt(args[2])
	useJingshi := toBool(args[3])
	useByGold := toBool(args[4])

	res, err := h.service.UpgradeHeartItem(ctx.Context, charID, isAll, heartTplID, batchSize, useJingshi, useByGold)
	if err != nil {
		h.logger.Warn("upgradeMonsterHeartItem failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		wire := stateToWire(res.State)
		_ = ctx.Connection.SendCallback("updateMonsterHeartBagByType", wire["bag"], float64(res.HeartType))
		_ = ctx.Connection.SendCallback("updateMonsterHeartAfterUp", isAll, float64(res.SuccessNum))
		if res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"mhjingshi": res.Char.MhJingshi,
				"gold":      res.Char.Gold,
			})
		}
	}
	return nil, nil
}

func (h *Handler) pushMaterialDeltas(ctx *rtmp.RPCContext, deltas []appitem.MaterialDelta) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	for _, d := range deltas {
		if d.Item == nil {
			continue
		}
		if d.Deleted {
			_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(d.Item.ID), float64(d.Item.CalculateSID()))
		} else {
			d.Item.StackCount = d.Remaining
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", d.Item.ToDTO())
		}
	}
}

func toBool(v interface{}) bool {
	b, _ := v.(bool)
	return b
}
