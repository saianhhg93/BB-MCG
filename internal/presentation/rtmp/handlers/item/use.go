package item

import (
	"errors"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	appmystre "mcgame-server/internal/application/mysterytreasure"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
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

	if !it.IsEquipment() {
		if h.questService != nil {
			if _, ok := h.questService.LoopBossItemQuest(it.TemplateID); ok {
				return h.useLoopBossOrderItem(ctx, characterID, char, it)
			}
		}

		if response, handled := h.useSummonStone(ctx, characterID, it); handled {
			return response, nil
		}

		if response, handled := h.useMazeCharm(ctx, characterID, it); handled {
			return response, nil
		}

		if response, handled := h.useTunnelScroll(ctx, characterID, char, it); handled {
			return response, nil
		}
	}

	petEquipTarget := int64(0)
	if targetType == int(recoverTargetPet) {
		petEquipTarget = targetID
	}
	if response, handled := h.equipPetItemFromBag(ctx, characterID, it, petEquipTarget); handled {
		return response, nil
	}

	if !it.IsEquipment() {
		if response, handled := h.preparePaidPackage(ctx, char, it); handled {
			return response, nil
		}
	}

	oldSID := it.CalculateSID()

	var pendingBookUse *pendingBookUse
	if !it.IsEquipment() {
		var earlyResponse interface{}
		var handled bool
		pendingBookUse, earlyResponse, handled = h.prepareBookUse(ctx, characterID, it)
		if handled {
			return earlyResponse, nil
		}
	}

	uctx := &appitem.UseContext{
		TargetType: targetType,
		TargetID:   targetID,
		ChoiceOnly: !it.IsEquipment() && h.packageCost(it.TemplateID) > 0,
	}
	if targetType == int(recoverTargetPet) && targetID > 0 {
		uctx.PetID = targetID
	} else if !it.IsEquipment() && targetID > 0 && h.gameData != nil {
		if tpl := h.gameData.GetItem(it.TemplateID); tpl != nil && int(tpl.Type) == 507 {
			uctx.PetID = targetID
		}
	}
	usedItem, result, err := h.itemService.UseItem(ctx.Context, char, it.ID, uctx)
	if err != nil {
		h.rollbackBookUse(ctx.Context, characterID, pendingBookUse)
		if errors.Is(err, appmystre.ErrAllThreeStarUnlocked) {
			h.notifyPackageError(ctx, err)
			return map[string]interface{}{"success": false}, nil
		}
		if pkgerrors.Is(err, pkgerrors.ErrInventoryFull) || pkgerrors.Is(err, appitem.ErrClassRequired) || pkgerrors.Is(err, appitem.ErrMountPermanent) {
			h.notifyPackageError(ctx, err)
		}
		if h.offerWeakerBuff(ctx, characterID, it.ID, err) {
			return nil, nil
		}
		if msg, limited := appitem.DailyUseLimitMessage(err); limited {
			h.notify(ctx, msg)
			return nil, nil
		}
		if message, refused := appitem.PetItemRefusalMessage(err); refused {
			h.notify(ctx, message)
			return nil, nil
		}
		if pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel) {
			ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Cấp độ không đủ!")
			return nil, nil
		}
		if pkgerrors.Is(err, pkgerrors.ErrItemExpired) {
			ctx.Connection.SendCallback("onSystemMidMsg", "Trang bị đã hết hạn!")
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

		if domainmw.IsMWTemplate(h.itemService.GetEquipmentTemplate(usedItem.TemplateID)) {
			h.syncArtifactSkills(ctx, characterID, usedItem.ID)
		}
		refreshed := rtmputils.RefreshAndPushCharacterStats(ctx, h.itemService, char)
		ctx.Connection.SendCallback("onEquipActiveList", h.itemService.BuildEquipActiveList(ctx.Context, characterID))
		h.sendEquipAppearanceCallbacks(ctx, refreshed, usedItem)

		h.logger.Info("Item auto-equipped via use",
			zap.Int64("character_id", characterID),
			zap.Int64("item_id", usedItem.ID))
	} else {
		if giftBox, ok := result["gift_box"].(*appitem.GiftBoxData); ok && giftBox != nil {
			h.openGiftBoxPanel(ctx, characterID, usedItem, giftBox)
			return map[string]interface{}{"success": true}, nil
		}

		_, updatedPetHeal := result["updated_pets"].([]*domainpet.Pet)
		_, hasHPHeal := result["hp_healed"]
		hasMPHeal := result["mp_restored"] != nil
		if !updatedPetHeal && (hasHPHeal || hasMPHeal) {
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
			if consumed, ok := result["consumed"].(bool); !ok || consumed {
				h.eventBus.EmitItemUsed(ctx.Context, characterID, int64(usedItem.TemplateID), 1)
			}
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
