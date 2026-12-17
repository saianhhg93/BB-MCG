// RTMP handlers for equipment Sublimation, Restrain, QiLing, and ChongZhu operations.
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) SublimeEquip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 3 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	dustID, _ := parseFlexibleInt64(args[1])
	autoBuy, _ := parseFlexibleBool(args[2])
	if !okEqu || equID <= 0 {
		return nil, nil
	}
	return h.execSublime(ctx, charID, equID, dustID, autoBuy)
}

func (h *Handler) OnValidateSublime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	dustID, _ := parseFlexibleInt64(args[1])
	if !okEqu || equID <= 0 {
		return nil, nil
	}
	return h.execSublime(ctx, charID, equID, dustID, true)
}

func (h *Handler) execSublime(ctx *rtmp.RPCContext, charID, equID, dustID int64, autoBuy bool) (interface{}, error) {
	res, err := h.itemService.SublimeEquip(ctx.Context, charID, equID, dustID, autoBuy)
	if err != nil {
		h.logger.Warn("sublimeEquip failed", zap.Int64("char_id", charID), zap.Int64("equ_id", equID), zap.Error(err))
		return nil, nil
	}
	if res.NeedConfirm > 0 {
		if ctx != nil && ctx.Connection != nil {
			_ = h.sendCallback(ctx.Connection, "validateSublime", float64(equID), float64(dustID), res.NeedConfirm)
		}
		return nil, nil
	}
	h.syncAdvancedEquipResult(ctx, res.Char, res.Equip, res.Consumed, res.GoldSpent)
	out := map[string]interface{}{
		"itemId":  float64(res.Equip.ID),
		"flagStr": res.FlagStr,
	}
	if res.DustRemaining != nil {
		out["num"] = *res.DustRemaining
	}
	return out, nil
}

func (h *Handler) RestrainEquip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 4 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	dustID, _ := parseFlexibleInt64(args[1])
	elem, okElem := parseFlexibleInt64(args[2])
	autoBuy, _ := parseFlexibleBool(args[3])
	if !okEqu || !okElem || equID <= 0 {
		return nil, nil
	}
	return h.execRestrain(ctx, charID, equID, dustID, int(elem), autoBuy)
}

func (h *Handler) OnValidateRestrain(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	elem, okElem := parseFlexibleInt64(args[1])
	if !okEqu || !okElem || equID <= 0 {
		return nil, nil
	}
	return h.execRestrain(ctx, charID, equID, 0, int(elem), true)
}

func (h *Handler) execRestrain(ctx *rtmp.RPCContext, charID, equID, dustID int64, elem int, autoBuy bool) (interface{}, error) {
	res, err := h.itemService.RestrainEquip(ctx.Context, charID, equID, dustID, elem, autoBuy)
	if err != nil {
		h.logger.Warn("restrainEquip failed", zap.Int64("char_id", charID), zap.Int64("equ_id", equID), zap.Error(err))
		return nil, nil
	}
	if res.NeedConfirm > 0 {
		if ctx != nil && ctx.Connection != nil {
			_ = h.sendCallback(ctx.Connection, "validateRestrain", float64(equID), elem)
		}
		return nil, nil
	}
	h.syncAdvancedEquipResult(ctx, res.Char, res.Equip, res.Consumed, res.GoldSpent)
	out := map[string]interface{}{
		"itemId":  float64(res.Equip.ID),
		"flagStr": res.FlagStr,
	}
	if res.DustRemaining != nil {
		out["num"] = *res.DustRemaining
	}
	return out, nil
}

func (h *Handler) GetQiLingProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	equID, ok := parseFlexibleInt64(args[0])
	if !ok || equID <= 0 {
		return nil, nil
	}
	props, err := h.itemService.GetQiLingProp(ctx.Context, charID, equID)
	if err != nil || len(props) == 0 {
		return nil, nil
	}
	return props, nil
}

func (h *Handler) UpdateQiLingProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return true, nil
	}
	equID, ok := parseFlexibleInt64(args[0])
	if !ok || equID <= 0 {
		return true, nil
	}
	autoBuy := false
	if len(args) >= 2 {
		if s, okStr := args[1].(string); okStr && s == "auto" {
			autoBuy = true
		}
	}
	res, err := h.itemService.UpdateQiLingProp(ctx.Context, charID, equID, autoBuy)
	if err != nil {
		h.logger.Warn("updateQiLingProp failed", zap.Int64("char_id", charID), zap.Int64("equ_id", equID), zap.Error(err))
		return true, nil
	}
	h.syncAdvancedEquipResult(ctx, res.Char, res.Equip, res.Consumed, res.GoldSpent)
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onQiLingRes", res.Props)
	}
	return true, nil
}

func (h *Handler) GetChongZhuProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.GetQiLingProp(ctx, args)
}

func (h *Handler) UpdateChongZhu(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return true, nil
	}
	equID, ok := parseFlexibleInt64(args[0])
	if !ok || equID <= 0 {
		return true, nil
	}
	var locks [3]bool
	for i := 0; i < 3; i++ {
		if len(args) > 1+i {
			if s, okStr := args[1+i].(string); okStr && s == "lock" {
				locks[i] = true
			}
		}
	}
	autoBuy := false
	if len(args) >= 5 {
		if s, okStr := args[4].(string); okStr && s == "auto" {
			autoBuy = true
		}
	}
	res, err := h.itemService.UpdateChongZhu(ctx.Context, charID, equID, locks, autoBuy)
	if err != nil {
		h.logger.Warn("updateChongZhu failed", zap.Int64("char_id", charID), zap.Int64("equ_id", equID), zap.Error(err))
		return true, nil
	}
	h.syncAdvancedEquipResult(ctx, res.Char, res.Equip, res.Consumed, res.GoldSpent)
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onChongZhuRes", map[string]interface{}{
			"cz":  res.Props,
			"use": res.Props,
		})
	}
	return true, nil
}

func (h *Handler) syncAdvancedEquipResult(
	ctx *rtmp.RPCContext,
	char interface{},
	equip *domainitem.Item,
	deltas []appitem.MaterialDelta,
	goldSpent int64,
) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	for _, d := range deltas {
		if d.Item == nil {
			continue
		}
		if d.Deleted {
			_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(d.Item.ID), float64(d.Item.CalculateSID()))
		} else {
			d.Item.StackCount = d.Remaining
			_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(d.Item))
		}
	}
	if equip != nil {
		_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(equip))
		if equip.IsEquipped() && h.charService != nil {
			if c, err := h.charService.GetByID(ctx.Context, equip.CharacterID); err == nil && c != nil {
				_ = h.sendCallback(ctx.Connection, "onInitViewProp", h.getCharacterViewProps(ctx.Context, c))
			}
		}
	}
	if goldSpent > 0 && equip != nil && h.charService != nil {
		if c, err := h.charService.GetByID(ctx.Context, equip.CharacterID); err == nil && c != nil {
			_ = h.sendCallback(ctx.Connection, "onUPP", map[string]interface{}{"gold": c.Gold})
		}
	}
}
