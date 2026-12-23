// Choose-one gift boxes: opens the client's MultiItemPanel (itemMultitoSel) and settles the pick (selMultiItemByIdx).
// The price of a paid box is charged when a line is picked, never when the panel opens, so closing it is free.
package item

import (
	"strconv"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) openGiftBoxPanel(ctx *rtmp.RPCContext, characterID int64, usedItem *domainitem.Item, giftBox *appitem.GiftBoxData) {
	packItemList := make([]interface{}, 0, len(giftBox.Choices))
	choicesByIdx := make(map[int]*appitem.GiftBoxChoice, len(giftBox.Choices))
	for _, choice := range giftBox.Choices {
		if choice == nil {
			continue
		}
		idx := len(packItemList)
		packItemList = append(packItemList, map[string]interface{}{
			"ti": choice.TableType,
			"ii": choice.ID,
			"n":  choice.StackNum,
			"q":  choice.Quality,
		})
		choicesByIdx[idx] = choice
	}
	data := map[string]interface{}{
		"packItemList": packItemList,
		"packGetNum":   giftBox.GetNum,
	}
	missingCreatures := make(map[int]string)
	for _, choice := range giftBox.Choices {
		if choice != nil && choice.TableType == 12 && choice.ID > 2330 {
			cName := ""
			if h.gameData != nil {
				if tpl := h.gameData.GetCreature(choice.ID); tpl != nil {
					cName = tpl.Name
				}
			}
			missingCreatures[choice.ID] = cName
		}
	}
	if len(missingCreatures) > 0 && !ctx.Connection.IsWebSocket() {
		rtmp.PreloadCreatureTemplates(ctx.Connection, missingCreatures, 250*time.Millisecond)
	}
	slotSID := int(usedItem.CalculateSID())
	_ = h.sendCallback(ctx.Connection, "itemMultitoSel", data, float64(usedItem.ID))

	h.pendingGiftBoxesMu.Lock()
	h.pendingGiftBoxes[characterID] = &pendingGiftBox{
		ItemID:       usedItem.ID,
		SlotSID:      slotSID,
		Choices:      giftBox.Choices,
		ChoicesByIdx: choicesByIdx,
		GetNum:       giftBox.GetNum,
	}
	h.pendingGiftBoxesMu.Unlock()
}

func (h *Handler) takePendingChoice(characterID, packItemID int64, idx int) (*pendingGiftBox, *appitem.GiftBoxChoice) {
	h.pendingGiftBoxesMu.Lock()
	defer h.pendingGiftBoxesMu.Unlock()
	pending := h.pendingGiftBoxes[characterID]
	if pending == nil || (packItemID > 0 && pending.ItemID > 0 && packItemID != pending.ItemID) {
		return nil, nil
	}
	if pending.ChoicesByIdx != nil {
		return pending, pending.ChoicesByIdx[idx]
	}
	if idx >= 0 && idx < len(pending.Choices) {
		return pending, pending.Choices[idx]
	}
	return pending, nil
}

func (h *Handler) dropPendingGiftBox(characterID int64) {
	h.pendingGiftBoxesMu.Lock()
	delete(h.pendingGiftBoxes, characterID)
	h.pendingGiftBoxesMu.Unlock()
}

func (h *Handler) finishPendingChoice(characterID int64, pending *pendingGiftBox, idx int) int {
	h.pendingGiftBoxesMu.Lock()
	defer h.pendingGiftBoxesMu.Unlock()
	pending.Opened = true
	pending.GetNum--
	left := 0
	if pending.ChoicesByIdx != nil {
		delete(pending.ChoicesByIdx, idx)
		left = len(pending.ChoicesByIdx)
	} else {
		pending.Choices = append(pending.Choices[:idx], pending.Choices[idx+1:]...)
		left = len(pending.Choices)
	}
	if pending.GetNum <= 0 || left == 0 {
		delete(h.pendingGiftBoxes, characterID)
		return 0
	}
	return pending.GetNum
}

func (h *Handler) SelMultiItemByIdx(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return -1, pkgerrors.ErrInvalidArgs
	}
	packItemID, okPack := parseFlexibleInt64(args[0])
	selectedIdx, okIdx := parseFlexibleInt64(args[1])
	if !okPack || !okIdx {
		return -1, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return -1, pkgerrors.ErrUnauthorized
	}
	defer h.lockCharacterItems(characterID)()

	idx := int(selectedIdx)
	pending, choice := h.takePendingChoice(characterID, packItemID, idx)
	if pending == nil || choice == nil {
		return -1, nil
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		return -1, nil
	}
	if err := h.itemService.CheckChoiceCapacity(ctx.Context, characterID, choice); err != nil {
		h.notifyPackageError(ctx, err)
		return -1, nil
	}

	var box *domainitem.Item
	cost := int64(0)
	if !pending.Opened {
		box, err = h.itemService.GetItemByID(ctx.Context, characterID, pending.ItemID)
		if err != nil || box == nil || box.StackCount <= 0 {
			h.dropPendingGiftBox(characterID)
			return -1, nil
		}
		cost = h.packageCost(box.TemplateID)
		if !h.chargePackage(ctx, char, cost) {
			return -1, nil
		}
		if err := h.itemService.ConsumeItemByID(ctx.Context, characterID, pending.ItemID); err != nil {
			h.refundPackage(ctx, char, cost)
			h.dropPendingGiftBox(characterID)
			return -1, nil
		}
	}

	result, err := h.itemService.GrantChoice(ctx.Context, char, choice)
	if err != nil {
		h.logger.Warn("gift box choice failed", zap.Int64("character_id", characterID), zap.Int("reward_id", choice.ID), zap.Error(err))
		h.undoPackageOpening(ctx, char, box, pending.SlotSID, cost)
		h.notifyPackageError(ctx, err)
		return -1, nil
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to update character after gift box choice", zap.Error(err))
	}
	if box != nil {
		h.pushMinusGold(ctx, char, cost)
		h.pushPackageSlot(ctx, characterID, pending.ItemID, pending.SlotSID)
	}
	h.sendEffectCallbacks(ctx, result, char)
	remaining := h.finishPendingChoice(characterID, pending, idx)
	if h.eventBus != nil && box != nil {
		h.eventBus.EmitItemUsed(ctx.Context, characterID, int64(box.TemplateID), 1)
	}
	return remaining, nil
}

func (h *Handler) undoPackageOpening(ctx *rtmp.RPCContext, char *domainchar.Character, box *domainitem.Item, slotSID int, cost int64) {
	h.refundPackage(ctx, char, cost)
	if box == nil {
		return
	}
	h.dropPendingGiftBox(char.ID)
	h.pushPackageSlot(ctx, char.ID, box.ID, slotSID)
	restored, err := h.itemService.AddItemWithBindAndColor(ctx.Context, char.ID, box.TemplateID, domainitem.ItemTypeConsumable, 1, box.IsBound, box.ColorCode)
	if err != nil {
		h.logger.Error("Failed to restore gift box", zap.Int64("character_id", char.ID), zap.Int("template_id", box.TemplateID), zap.Error(err))
		return
	}
	_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(restored))
}
