// useMultiItem RPC: batch use of a stack. Gift packages are opened one by one so every reward is delivered (the level
// card has a package type but levels the chosen pet); anything else goes to the item service in one call, which reports
// how many units were really spent. A book teaches one thing once, so a stack of books goes to useItem: one is learnt and
// one is spent.
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	appmystre "mcgame-server/internal/application/mysterytreasure"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const itemTypeFormula = 516

func (h *Handler) usedOnPet(targetType int, it *domainitem.Item) bool {
	return targetType == int(recoverTargetPet) && appitem.IsPetConsumable(h.gameData.GetItem(it.TemplateID))
}

func (h *Handler) isLearnBook(ctx *rtmp.RPCContext, charID, slotID int64) bool {
	it, err := h.itemService.GetItemByID(ctx.Context, charID, slotID)
	if err != nil || it == nil {
		slotType, slotIndex := domainitem.ParseSID(int(slotID))
		if it, err = h.itemService.GetItemInSlot(ctx.Context, charID, slotType, slotIndex); err != nil || it == nil {
			return false
		}
	}
	if it.IsEquipment() {
		return false
	}
	if appmystre.IsBiDien(it.TemplateID) {
		return true
	}
	if _, ok := lifeSkillTypeForBookTemplate(it.TemplateID); ok {
		return true
	}
	if h.gameData == nil {
		return false
	}
	tpl := h.gameData.GetItem(it.TemplateID)
	return tpl != nil && int(tpl.Type) == itemTypeFormula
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

	var numbers [4]int64
	for i := range numbers {
		value, ok := parseFlexibleInt64(args[i])
		if !ok {
			return nil, pkgerrors.ErrInvalidArgs
		}
		numbers[i] = value
	}
	targetType, petID, slotID, num := int(numbers[0]), numbers[1], numbers[2], int(numbers[3])

	if h.isLearnBook(ctx, charID, slotID) {
		return h.UseItem(ctx, args[:3])
	}

	defer h.lockCharacterItems(charID)()

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if box := h.findPackageItem(ctx, charID, slotID); box != nil && !h.usedOnPet(targetType, box) {
		if response, handled := h.useSummonStone(ctx, charID, box); handled {
			return response, nil
		}
		return h.openPackageBatch(ctx, char, box, num)
	}

	result, err := h.itemService.UseMultiItem(ctx.Context, char, slotID, num, targetType, petID)
	if err != nil {
		if h.offerWeakerBuff(ctx, charID, slotID, err) {
			return nil, nil
		}
		if message, refused := appitem.PetItemRefusalMessage(err); refused {
			h.notify(ctx, message)
			return nil, nil
		}
		if pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel) {
			h.notify(ctx, "Cấp độ không đủ!")
			return nil, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}

	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to update character after multi-item use", zap.Error(err))
	}

	_, onPet := result["updated_pets"].([]*domainpet.Pet)
	if !onPet && (result["hp_healed"] != nil || result["mp_restored"] != nil) {
		ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
		})
	}

	used, _ := result["item"].(*domainitem.Item)
	consumed, _ := result["consumed"].(int)
	sid, _ := result["sid"].(int)
	if used != nil && consumed > 0 {
		if used.StackCount <= 0 {
			ctx.Connection.SendCallback("onDelCharactorSlot", float64(used.ID), float64(sid))
		} else {
			ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(used))
		}
	}
	h.sendEffectCallbacks(ctx, result, char)

	if h.eventBus != nil && used != nil && consumed > 0 {
		h.eventBus.EmitItemUsed(ctx.Context, charID, int64(used.TemplateID), consumed)
	}

	h.logger.Info("Multi item used",
		zap.Int64("character_id", charID),
		zap.Int64("slot_id", slotID),
		zap.Int("count", consumed),
		zap.Int("target_type", targetType))

	return map[string]interface{}{
		"success": true,
		"count":   consumed,
	}, nil
}
