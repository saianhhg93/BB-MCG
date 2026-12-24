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

	defer h.lockCharacterItems(characterID)()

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

	if response, handled := h.useSummonStone(ctx, characterID, it); handled {
		return response, nil
	}

	petEquipTarget := int64(0)
	if targetType == int(recoverTargetPet) {
		petEquipTarget = targetID
	}
	if response, handled := h.equipPetItemFromBag(ctx, characterID, it, petEquipTarget); handled {
		return response, nil
	}

	if response, handled := h.preparePaidPackage(ctx, char, it); handled {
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
		ChoiceOnly: h.packageCost(it.TemplateID) > 0,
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
		if pkgerrors.Is(err, pkgerrors.ErrInventoryFull) || pkgerrors.Is(err, appitem.ErrClassRequired) {
			h.notifyPackageError(ctx, err)
		}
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
			h.openGiftBoxPanel(ctx, characterID, usedItem, giftBox)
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
