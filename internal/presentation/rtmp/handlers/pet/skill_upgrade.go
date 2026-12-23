// petUpSkill(petId, slot) handler. Neither client reads a result, so every outcome is pushed through callbacks.
package pet

import (
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) PetUpSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, petID, slot, err := parsePetItemArgs(ctx, args)
	if err != nil {
		return nil, err
	}

	result, err := h.petService.UpgradePetSkill(ctx.Context, characterID, petID, int(slot))
	if err != nil {
		h.logger.Info("Pet skill upgrade rejected",
			zap.Int64("character_id", characterID),
			zap.Int64("pet_id", petID),
			zap.Int64("slot", slot),
			zap.Error(err))
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể thăng cấp kỹ năng pet!")
		return map[string]interface{}{"success": false}, nil
	}

	for _, use := range result.Books {
		sendMaterialUse(ctx, use)
	}
	skillID := result.SkillID
	if !ctx.Connection.IsWebSocket() {
		skillID = domainpet.SWFSafeSkillID(skillID)
	}
	_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), result.SlotKey, float64(skillID))
	sendPetPropRefresh(ctx, result.Pet)
	_ = ctx.Connection.SendCallback("onSystemMidMsg", "Thăng cấp kỹ năng pet thành công!")
	return map[string]interface{}{"success": true, "skillId": skillID, "level": result.Level}, nil
}
