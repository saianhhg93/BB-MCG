// Routes pet gear used from the bag (useItem / equipOn) to the pet instead of the character.
// Flash double-click sends useItem(MOUSE_TARGET_PET, petId, itemId); without a target the battle/following pet is used.
package item

import (
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const petEquipFailureMessage = "Không thể mặc trang bị này cho pet!"

func (h *Handler) equipPetItemFromBag(ctx *rtmp.RPCContext, characterID int64, it *domainitem.Item, petID int64) (interface{}, bool) {
	if h.petService == nil || !h.petService.IsPetEquipmentItem(it) {
		return nil, false
	}
	failed := map[string]interface{}{"success": false}
	if petID <= 0 {
		active, err := h.petService.GetActivePet(ctx.Context, characterID)
		if err != nil || active == nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hãy chọn pet cần mặc trang bị!")
			return failed, true
		}
		petID = active.ID
	}

	result, err := h.petService.EquipPetItem(ctx.Context, characterID, petID, it.ID)
	if err != nil {
		h.logger.Info("Pet equipment rejected",
			zap.Int64("character_id", characterID),
			zap.Int64("pet_id", petID),
			zap.Int64("item_id", it.ID),
			zap.Error(err))
		rtmputils.SendPetOperationFailure(ctx.Connection, err, petEquipFailureMessage)
		return failed, true
	}
	rtmputils.SendPetEquipOn(ctx.Connection, result)
	return map[string]interface{}{"success": true, "itemId": it.ID, "effects": []interface{}{}}, true
}
