// RTMP handlers for quiz helper items (useFDJ, useXLY, useXYX) and gold-unlocked package opening (onUsePackageByMoney).
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	quizItemFDJ        = 212
	quizItemXLY        = 213
	quizItemXYX        = 214
	packageGoldUnlock  = 50
)

func (h *Handler) UseFDJ(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.consumeQuizHelper(ctx, quizItemFDJ, "a")
}

func (h *Handler) UseXLY(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	targetID := ""
	if len(args) > 0 {
		if id, ok := parseFlexibleInt64(args[0]); ok && id > 0 {
			targetID = strconv.FormatInt(id, 10)
		}
	}
	return h.consumeQuizHelper(ctx, quizItemXLY, targetID)
}

func (h *Handler) UseXYX(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.consumeQuizHelper(ctx, quizItemXYX, "true")
}

func (h *Handler) consumeQuizHelper(ctx *rtmp.RPCContext, tplID int, defaultData string) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || h.itemService == nil {
		return map[string]interface{}{"f": false}, nil
	}
	it, err := h.itemService.ConsumeItemByTemplateID(ctx.Context, charID, tplID)
	if err != nil || it == nil {
		return map[string]interface{}{"f": false}, nil
	}
	if ctx != nil && ctx.Connection != nil {
		if it.StackCount <= 0 {
			_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(it.ID), it.CalculateSID())
		} else {
			_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(it))
		}
	}
	return map[string]interface{}{
		"f": true,
		"d": defaultData,
	}, nil
}

func (h *Handler) OnUsePackageByMoney(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 || h.charService == nil || h.itemService == nil {
		return false, nil
	}
	sidVal, ok := parseFlexibleInt64(args[0])
	if !ok || sidVal < 0 {
		return false, nil
	}

	slotType, slotIdx := domainitem.ParseSID(int(sidVal))
	items, err := h.itemService.GetAllItems(ctx.Context, charID)
	if err != nil {
		return false, nil
	}
	var pkgItem *domainitem.Item
	for _, it := range items {
		if it != nil && it.SlotType == slotType && it.SlotIndex == slotIdx {
			pkgItem = it
			break
		}
	}
	if pkgItem == nil {
		return false, nil
	}

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return false, nil
	}
	cost := int64(packageGoldUnlock)
	if h.gameData != nil {
		if tpl := h.gameData.GetItem(pkgItem.TemplateID); tpl != nil && tpl.I2 > 0 {
			cost = int64(tpl.I2)
		}
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return false, nil
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		return false, nil
	}

	updatedItem, _, useErr := h.itemService.UseItem(ctx.Context, char, pkgItem.ID, &appitem.UseContext{})
	if useErr != nil {
		h.logger.Warn("onUsePackageByMoney failed", zap.Int64("char_id", charID), zap.Error(useErr))
		return false, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onUPP", map[string]interface{}{"gold": char.Gold})
		if updatedItem == nil || updatedItem.StackCount <= 0 {
			_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(pkgItem.ID), pkgItem.CalculateSID())
		}
	}
	return true, nil
}

func (h *Handler) TreasureTake(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return false, nil
	}
	if len(args) > 0 {
		if runFlag, ok := args[0].(bool); ok && !runFlag {
			return false, nil
		}
	}
	h.logger.Info("treasureTake claimed", zap.Int64("char_id", charID))
	return true, nil
}
