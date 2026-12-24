// useMultiItem RPC: batch use of a stack. Gift packages are opened one by one so every reward is delivered.
package item

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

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

	defer h.lockCharacterItems(charID)()

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if box := h.findPackageItem(ctx, charID, slotID); box != nil {
		if response, handled := h.useSummonStone(ctx, charID, box); handled {
			return response, nil
		}
		return h.openPackageBatch(ctx, char, box, num)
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
