// Open-sourced by BaoLT

package item

import (
	"strconv"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) UseItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("UseItem handler called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int("args_count", len(args)),
		zap.Any("args", args))

	if len(args) < 3 {
		return nil, nil
	}

	targetTypeRaw, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, nil
	}
	targetType := int(targetTypeRaw)

	targetID, ok := parseFlexibleInt64(args[1])
	if !ok {
		return nil, nil
	}

	slotID, ok := parseFlexibleInt64(args[2])
	if !ok {
		h.logger.Warn("UseItem: invalid slot ID",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Any("args", args),
			zap.Any("slot_id", args[2]))
		return nil, nil
	}

	h.logger.Info("UseItem: parsed args",
		zap.Int("target_type", targetType),
		zap.Int64("target_id", targetID),
		zap.Int64("slot_id", slotID))

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		h.logger.Error("UseItem: failed to parse characterID", zap.Error(err))
		return nil, pkgerrors.ErrUnauthorized
	}

	h.logger.Info("UseItem: fetching character", zap.Int64("character_id", characterID))

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		h.logger.Error("UseItem: failed to get character", zap.Error(err))
		return rtmp.ErrorToResponse(err), nil
	}

	it, err := h.itemService.GetItemByID(ctx.Context, characterID, slotID)
	if err != nil {
		slotType, slotIndex := domainitem.ParseSID(int(slotID))
		it, err = h.itemService.GetItemInSlot(ctx.Context, characterID, slotType, slotIndex)
		if err != nil {
			h.logger.Warn("UseItem: item not found",
				zap.Int64("slot_id", slotID),
				zap.Error(err))
			return rtmp.ErrorToResponse(pkgerrors.ErrItemNotFound), nil
		}
	}

	h.logger.Info("UseItem: calling service.UseItem",
		zap.Int64("character_id", characterID),
		zap.Int64("item_id", it.ID),
		zap.Int("template_id", it.TemplateID),
		zap.String("char_name", char.Name))

	if h.questService != nil {
		if _, ok := h.questService.LoopBossItemQuest(it.TemplateID); ok {
			return h.useLoopBossOrderItem(ctx, characterID, char, it)
		}
	}

	petEquipTarget := int64(0)
	if targetType == int(recoverTargetPet) {
		petEquipTarget = targetID
	}
	if response, handled := h.equipPetItemFromBag(ctx, characterID, it, petEquipTarget); handled {
		return response, nil
	}

	oldSID := it.CalculateSID()

	pendingBookUse, earlyResponse, handled := h.prepareBookUse(ctx, characterID, it)
	if handled {
		return earlyResponse, nil
	}

	uctx := &appitem.UseContext{
		TargetType: targetType,
		TargetID:   targetID,
	}
	if targetType == int(recoverTargetPet) && targetID > 0 {
		uctx.PetID = targetID
	} else if targetID > 0 && h.gameData != nil {
		if tpl := h.gameData.GetItem(it.TemplateID); tpl != nil && int(tpl.Type) == 507 {
			uctx.PetID = targetID
		}
	}
	usedItem, result, err := h.itemService.UseItem(ctx.Context, char, it.ID, uctx)
	if err != nil {
		h.rollbackBookUse(ctx.Context, characterID, pendingBookUse)
		if pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel) {
			ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Cấp độ không đủ!")
			return nil, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}

	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to update character after item use", zap.Error(err))
	}

	h.finalizeBookUse(ctx, char, result, pendingBookUse)

	if equipped, _ := result["equipped"].(bool); equipped {
		targetSID := usedItem.CalculateSID()
		ctx.Connection.SendCallback("onMoveItem", float64(oldSID), float64(targetSID), float64(it.ID))

		if displaced, ok := result["displaced"].(*domainitem.Item); ok && displaced != nil {
			sourceSID := 1 + usedItem.SlotIndex
			ctx.Connection.SendCallback("onMoveItem", float64(sourceSID), float64(displaced.CalculateSID()), float64(displaced.ID))
		}

		h.sendCharacterElementUpdate(ctx, char)
		h.sendStatUpdate(ctx, char)
		ctx.Connection.SendCallback("onEquipActiveList", h.itemService.BuildEquipActiveList(ctx.Context, characterID))
		h.sendEquipAppearanceCallbacks(ctx, char, usedItem)

		h.logger.Info("Item auto-equipped via use",
			zap.Int64("character_id", characterID),
			zap.Int64("item_id", usedItem.ID))
	} else {
		if giftBox, ok := result["gift_box"].(*appitem.GiftBoxData); ok && giftBox != nil {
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
			ctx.Connection.SendCallback("itemMultitoSel", data, float64(usedItem.ID))

			h.pendingGiftBoxesMu.Lock()
			h.pendingGiftBoxes[characterID] = &pendingGiftBox{
				ItemID:       usedItem.ID,
				SlotSID:      slotSID,
				Choices:      giftBox.Choices,
				ChoicesByIdx: choicesByIdx,
				GetNum:       giftBox.GetNum,
			}
			h.pendingGiftBoxesMu.Unlock()
			return map[string]interface{}{"success": true}, nil
		}

		updatedPets, updatedPetHeal := result["updated_pets"].([]*domainpet.Pet)
		_, hasHPHeal := result["hp_healed"]
		hasMPHeal := result["mp_restored"] != nil
		if updatedPetHeal && (hasHPHeal || hasMPHeal) {
			for _, pet := range updatedPets {
				sendRecoverPetCallbacks(ctx, pet)
			}
			delete(result, "updated_pets")
		} else if !updatedPetHeal && (hasHPHeal || hasMPHeal) {
			ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"money":     char.Money,
				"currentHp": char.CurrentHP,
				"currentMp": char.CurrentMP,
			})
		}

		if usedItem.StackCount <= 0 {
			if oldSID > 0 {
				ctx.Connection.SendCallback("onDelCharactorSlot", float64(usedItem.ID), float64(oldSID))
			}
		} else {
			ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(usedItem))
		}

		h.sendEffectCallbacks(ctx, result, char)
		if teleportMapID, ok := result["teleport_map_id"].(int); ok && teleportMapID > 0 {
			if terr := h.performTransport(ctx, characterID, teleportMapID, false, it.TemplateID); terr != nil {
				h.logger.Warn("Failed to teleport via item", zap.Int("map_id", teleportMapID), zap.Error(terr))
			}
		}
		if h.eventBus != nil {
			h.eventBus.EmitItemUsed(ctx.Context, characterID, int64(usedItem.TemplateID), 1)
		}
	}

	h.logger.Info("Item used successfully",
		zap.Int64("character_id", characterID),
		zap.Int64("item_id", usedItem.ID),
		zap.Int("template_id", usedItem.TemplateID))

	return map[string]interface{}{
		"success": true,
		"itemId":  usedItem.ID,
		"effects": []interface{}{},
	}, nil
}

func (h *Handler) UseMultiItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("UseMultiItem called", zap.Uint32("conn_id", ctx.ConnID), zap.Any("args", args))
	if len(args) < 4 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	targetType := int(args[0].(float64))
	petID := int64(args[1].(float64))
	slotID := int64(args[2].(float64))
	num := int(args[3].(float64))

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	result, err := h.itemService.UseMultiItem(ctx.Context, char, slotID, num, targetType, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to update character after multi-item use", zap.Error(err))
	}

	if _, hasHP := result["hp_healed"]; hasHP {
		ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
		})
	} else if _, hasMP := result["mp_restored"]; hasMP {
		ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
		})
	}

	if remaining, ok := result["remaining"].(int); ok && remaining <= 0 {
		if itemID, ok := result["item_id"].(int64); ok && slotID > 0 {
			ctx.Connection.SendCallback("onDelCharactorSlot", float64(itemID), float64(slotID))
		}
	}
	h.sendEffectCallbacks(ctx, result, char)

	if h.eventBus != nil {
		usedTemplateID := slotID
		if tplID, ok := result["template_id"].(int); ok && tplID > 0 {
			usedTemplateID = int64(tplID)
		}
		h.eventBus.EmitItemUsed(ctx.Context, charID, usedTemplateID, num)
	}

	h.logger.Info("Multi item used",
		zap.Int64("character_id", charID),
		zap.Int64("slot_id", slotID),
		zap.Int("count", num),
		zap.Int("target_type", targetType))

	return map[string]interface{}{
		"success": true,
		"count":   num,
		"result":  result,
	}, nil
}

func (h *Handler) ItemToTarget(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("ItemToTarget called", zap.Uint32("conn_id", ctx.ConnID), zap.Any("args", args))
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	slotID := int64(args[0].(float64))

	result, err := h.itemService.UseItemOnTarget(ctx.Context, charID, slotID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Item used on target",
		zap.Int64("character_id", charID),
		zap.Int64("slot_id", slotID))

	return map[string]interface{}{
		"success": true,
		"result":  result,
	}, nil
}

func (h *Handler) UseItemGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	var newMapID int
	var templateID int
	argObj, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}

	if mid, exists := argObj["mid"]; exists {
		switch v := mid.(type) {
		case float64:
			newMapID = int(v)
		case int:
			newMapID = v
		}
	}

	if tid, exists := argObj["tid"]; exists {
		switch v := tid.(type) {
		case float64:
			templateID = int(v)
		case int:
			templateID = v
		}
	}

	if newMapID <= 0 {
		return map[string]interface{}{"success": true}, nil
	}

	isGroupTransport := isGroupTransportItem(templateID)
	priority := transportRegularPriority
	cost := transportRegularGoldCost
	if isGroupTransport {
		priority = transportSeniorPriority
		cost = transportSeniorGoldCost
	}

	return h.chargeAndTransport(ctx, characterID, newMapID, priority, cost, isGroupTransport)
}

var groupTransportTemplateIDs = map[int]struct{}{
	itemTransportSenior:          {},
	itemTransportSeniorWeek:      {},
	itemTransportSeniorHalfMonth: {},
	itemTransportSeniorMonth:     {},
	itemTransportSeniorWeekTrue:  {},
	itemTransportSeniorHalfDay:   {},
	itemTransportSeniorDay:       {},
}

func isGroupTransportItem(templateID int) bool {
	_, ok := groupTransportTemplateIDs[templateID]
	return ok
}

func (h *Handler) sendEffectCallbacks(ctx *rtmp.RPCContext, result map[string]interface{}, char *character.Character) {
	if result == nil {
		return
	}

	if msg, ok := result["message"].(string); ok && msg != "" {
		ctx.Connection.SendCallback("onSystemMidMsgOrNote", msg)
	}
	if sysSay, ok := result["system_say"].(string); ok && sysSay != "" {
		ctx.Connection.SendCallback("onSystemSay", sysSay)
	}
	if grantedItems, ok := result["granted_items"].([]*appitem.GrantedItemResult); ok {
		for _, gi := range grantedItems {
			if gi.Item != nil {
				ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(gi.Item))
			}
		}
	}
	if pets, ok := result["pets"].([]map[string]interface{}); ok {
		for _, petDTO := range pets {
			sendOnAddPetSafe(ctx.Connection, petDTO)
		}
	}
	if updatedPets, ok := result["updated_pets"].([]*domainpet.Pet); ok && len(updatedPets) > 0 {
		sendUpdatedPetCallbacks(ctx.Connection, updatedPets)
	}
	if delta, ok := result["talent_stone_delta"].(map[string]interface{}); ok {
		ctx.Connection.SendCallback("onAddTalentStoneInBag", delta)
	}
	if bag, ok := result["pet_stone_bag"].([]interface{}); ok {
		ctx.Connection.SendCallback("updatePetStoneBagData", bag)
	}
	if tempItems, ok := result["temp_bag_items"].([]*appitem.TempBagItemData); ok && len(tempItems) > 0 {
		items := make([]map[string]interface{}, 0, len(tempItems))
		for _, ti := range tempItems {
			items = append(items, map[string]interface{}{
				"itemType": ti.ItemType,
				"itemId":   ti.ItemID,
				"stackNum": ti.StackNum,
				"quality":  ti.Quality,
				"binded":   ti.Binded,
			})
		}
		ctx.Connection.SendCallback("warnTemporaryBag", items)
	}
	h.sendStructuredRewardCallbacks(ctx, result, char)
}

func sendOnAddPetSafe(conn *rtmp.Connection, petDTO map[string]interface{}) {
	_ = rtmp.SendOnAddPet(conn, petDTO, 0, "", 400*time.Millisecond)
}

func (h *Handler) SelMultiItemByIdx(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return -1, pkgerrors.ErrInvalidArgs
	}

	packItemID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return -1, pkgerrors.ErrInvalidArgs
	}

	selectedIdx, ok := parseFlexibleInt64(args[1])
	if !ok {
		return -1, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return -1, pkgerrors.ErrUnauthorized
	}

	idx := int(selectedIdx)
	var choice *appitem.GiftBoxChoice
	h.pendingGiftBoxesMu.Lock()
	pending, hasPending := h.pendingGiftBoxes[characterID]
	if !hasPending || pending == nil || (packItemID > 0 && pending.ItemID > 0 && packItemID != pending.ItemID) {
		h.pendingGiftBoxesMu.Unlock()
		return -1, nil
	}

	hadMap := pending.ChoicesByIdx != nil
	if hadMap {
		choice = pending.ChoicesByIdx[idx]
	} else if idx >= 0 && idx < len(pending.Choices) {
		choice = pending.Choices[idx]
	}
	if choice == nil {
		h.pendingGiftBoxesMu.Unlock()
		return -1, nil
	}

	prevGetNum := pending.GetNum
	pending.GetNum--
	var remainingChoices int
	if hadMap {
		delete(pending.ChoicesByIdx, idx)
		remainingChoices = len(pending.ChoicesByIdx)
	} else {
		pending.Choices = append(pending.Choices[:idx], pending.Choices[idx+1:]...)
		remainingChoices = len(pending.Choices)
	}
	remainingGetNum := pending.GetNum
	finished := remainingGetNum <= 0 || remainingChoices == 0
	pendingItemID := pending.ItemID
	pendingSlotSID := pending.SlotSID
	if finished {
		delete(h.pendingGiftBoxes, characterID)
	}
	h.pendingGiftBoxesMu.Unlock()

	restoreChoice := func() {
		h.pendingGiftBoxesMu.Lock()
		pending.GetNum = prevGetNum
		if hadMap {
			pending.ChoicesByIdx[idx] = choice
		} else {
			if idx <= len(pending.Choices) {
				pending.Choices = append(pending.Choices[:idx], append([]*appitem.GiftBoxChoice{choice}, pending.Choices[idx:]...)...)
			} else {
				pending.Choices = append(pending.Choices, choice)
			}
		}
		if finished && h.pendingGiftBoxes[characterID] == nil {
			h.pendingGiftBoxes[characterID] = pending
		}
		h.pendingGiftBoxesMu.Unlock()
	}

	if choice.TableType == 12 {
		petSvc := h.itemService.GetPetService()
		if petSvc == nil {
			restoreChoice()
			return -1, nil
		}
		var pets []*domainpet.Pet
		var contractErr error
		if choice.Quality > 0 {
			pets, contractErr = petSvc.ContractPetsWithQuality(ctx.Context, characterID, []int{choice.ID}, choice.Quality)
		} else {
			pets, contractErr = petSvc.ContractPets(ctx.Context, characterID, []int{choice.ID})
		}
		if contractErr != nil || len(pets) == 0 {
			restoreChoice()
			return -1, nil
		}
		sendOnAddPetSafe(ctx.Connection, pets[0].ToDTO())
	} else {
		itemType := domainitem.ItemTypeConsumable
		if choice.TableType == 19 {
			itemType = domainitem.ItemTypeEquipment
		}
		var (
			newItem *domainitem.Item
			addErr  error
		)
		if choice.Quality > 0 {
			colorCode := domainitem.EquipmentColorCodeFromQuality(choice.Quality)
			newItem, addErr = h.itemService.AddItemWithColor(ctx.Context, characterID, choice.ID, itemType, choice.StackNum, colorCode)
		} else {
			newItem, addErr = h.itemService.AddItem(ctx.Context, characterID, choice.ID, itemType, choice.StackNum)
		}
		if addErr != nil {
			restoreChoice()
			return -1, nil
		}
		ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(newItem))
	}

	if finished {
		h.itemService.ConsumeItemByID(ctx.Context, characterID, pendingItemID)
		if remaining, getErr := h.itemService.GetItemByID(ctx.Context, characterID, pendingItemID); getErr == nil && remaining != nil && remaining.StackCount > 0 {
			ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(remaining))
		} else if pendingSlotSID > 0 {
			ctx.Connection.SendCallback("onDelCharactorSlot", float64(pendingItemID), float64(pendingSlotSID))
		}
		return 0, nil
	}
	return remainingGetNum, nil
}
