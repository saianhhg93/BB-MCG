// RTMP handlers for bank transfer/sorting and temporary bag claiming/direction preferences.
package item

import (
	"strconv"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) BagToBank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return false, nil
	}
	fromSID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return false, nil
	}
	targetType := int(domainitem.SlotTypeBank)
	if len(args) >= 2 {
		if t, okT := parseFlexibleInt64(args[1]); okT {
			targetType = int(t)
		}
	}

	res, err := h.itemService.MoveBetweenBagAndBank(ctx.Context, charID, int(fromSID), targetType)
	if err != nil {
		h.logger.Warn("bagToBank failed", zap.Int64("char_id", charID), zap.Int64("from_sid", fromSID), zap.Error(err))
		return false, nil
	}

	if ctx != nil && ctx.Connection != nil {
		dto := h.itemDTO(res.Item)
		_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(res.Item.ID), res.OldSID)
		_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", dto)
	}
	return true, nil
}

func (h *Handler) BankSort(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return false, nil
	}

	itemsBefore, err := h.itemService.GetAllItems(ctx.Context, charID)
	if err != nil {
		return false, nil
	}
	oldSIDs := make(map[int64]int)
	for _, it := range itemsBefore {
		if it != nil && it.SlotType == domainitem.SlotTypeBank {
			oldSIDs[it.ID] = it.CalculateSID()
		}
	}

	itemsAfter, err := h.itemService.SortBank(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("bankSort failed", zap.Int64("char_id", charID), zap.Error(err))
		return false, nil
	}

	newIDs := make(map[int64]struct{}, len(itemsAfter))
	changes := make([]map[string]interface{}, 0, len(itemsAfter))
	for _, it := range itemsAfter {
		newIDs[it.ID] = struct{}{}
		if oldSID, ok := oldSIDs[it.ID]; ok {
			changes = append(changes, map[string]interface{}{
				"oldId":    oldSID,
				"newId":    it.CalculateSID(),
				"stackNum": it.StackCount,
			})
		}
	}

	if ctx != nil && ctx.Connection != nil {
		for itemID, oldSID := range oldSIDs {
			if _, ok := newIDs[itemID]; !ok {
				_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(itemID), oldSID)
			}
		}
		_ = h.sendCallback(ctx.Connection, "onItemSort", changes)
	}
	return true, nil
}

func (h *Handler) AddSingleItemToBag(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return false, nil
	}
	slotOffset, ok := parseFlexibleInt64(args[0])
	if !ok || slotOffset < 0 {
		return false, nil
	}

	res, err := h.itemService.MoveTempItemToBag(ctx.Context, charID, int(slotOffset))
	if err != nil {
		h.logger.Warn("addSingleItemToBag failed", zap.Int64("char_id", charID), zap.Int64("slot", slotOffset), zap.Error(err))
		return false, nil
	}

	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(res.Item))
		h.pushUpdatedTempBag(ctx, charID)
	}
	return true, nil
}

func (h *Handler) AddAllToBag(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return false, nil
	}

	moved, err := h.itemService.MoveAllTempItemsToBag(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("addAllToBag failed", zap.Int64("char_id", charID), zap.Error(err))
		return false, nil
	}

	if ctx != nil && ctx.Connection != nil {
		for _, res := range moved {
			_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(res.Item))
		}
		h.pushUpdatedTempBag(ctx, charID)
	}
	return true, nil
}

func (h *Handler) SetTbagDire(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return false, nil
	}
	selected := false
	if len(args) > 0 {
		if b, ok := args[0].(bool); ok {
			selected = b
		}
	}
	if h.settingsRepo != nil {
		settings, err := h.settingsRepo.GetByCharacterID(ctx.Context, charID)
		if err != nil || settings == nil {
			settings = map[string]interface{}{}
		}
		settings["tbagDire"] = selected
		if err := h.settingsRepo.Upsert(ctx.Context, charID, settings); err != nil {
			h.logger.Warn("setTbagDire failed", zap.Int64("char_id", charID), zap.Error(err))
			return false, nil
		}
	}
	return true, nil
}

func (h *Handler) pushUpdatedTempBag(ctx *rtmp.RPCContext, charID int64) {
	if ctx == nil || ctx.Connection == nil || h.charService == nil {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	items, err := h.itemService.GetAllItems(ctx.Context, charID)
	if err != nil {
		return
	}
	_ = h.sendCallback(ctx.Connection, "updateTempBags", h.buildTBagData(char, items))
}
