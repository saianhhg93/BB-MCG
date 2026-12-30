// World Cup shop purchase: buyWorldCupItem(slotId, type, itemId) from WorldCupShopSlot.as, always one piece. The panel
// waits for no answer, so the result goes out as messages, the bag slot and the new balance.
package shop

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) BuyWorldCupItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 3 || ctx.Connection == nil {
		return nil, nil
	}
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	res, err := h.shopService.BuyWorldCupItem(ctx.Context, charID, parseIntVal(args[0]), parseIntVal(args[2]))
	if err != nil {
		h.logger.Warn("World Cup purchase refused", zap.Int64("character_id", charID), zap.Any("args", args), zap.Error(err))
		_ = ctx.Connection.SendCallback("onRedMsg", "Mua thất bại: "+err.Error())
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onBlueMsg", fmt.Sprintf("Mua thành công! Mất %d %s.", res.Cost, purchaseCurrencyName(res)))
	_ = ctx.Connection.SendCallback("onAddItem", res.ItemData)
	sendPurchaseSlotUpdates(ctx, res)
	sendPurchaseBalance(ctx, charID, res)
	h.checkQuestUpdates(ctx, charID)
	return nil, nil
}
