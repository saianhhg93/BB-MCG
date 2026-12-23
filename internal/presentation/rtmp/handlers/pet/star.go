// petStar / petStarClear handlers. Both clients keep the star panel locked until the responder fires and read
// {petId, starNum, growRateAdd, starSlotId, num, starSafeNum, flag}; a rejected request answers null plus a message.
package pet

import (
	apppet "mcgame-server/internal/application/pet"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) PetStar(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, petID, itemID, err := parsePetItemArgs(ctx, args)
	if err != nil {
		return nil, err
	}
	safeItemID := int64(0)
	if len(args) > 2 && args[2] != nil {
		if safeItemID, err = parseInt64Arg(args[2]); err != nil {
			return nil, err
		}
	}

	result, err := h.petService.UpgradeStar(ctx.Context, characterID, petID, itemID, safeItemID)
	if err != nil {
		h.logger.Info("Pet star rejected", zap.Int64("character_id", characterID), zap.Int64("pet_id", petID), zap.Error(err))
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể cường hóa pet!")
		return nil, nil
	}
	h.pushPetStar(ctx, result)
	response := petStarResponse(result)
	response["starSafeNum"] = 0
	if result.SafeItem != nil {
		response["starSafeNum"] = result.SafeItem.Remaining
	}
	if result.Reset {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cường hóa thất bại, số sao của pet đã về 0!")
	}
	return response, nil
}

func (h *Handler) PetStarClear(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, petID, itemID, err := parsePetItemArgs(ctx, args)
	if err != nil {
		return nil, err
	}

	result, err := h.petService.ClearStars(ctx.Context, characterID, petID, itemID)
	if err != nil {
		return map[string]interface{}{
			"flag": false,
			"msg":  apppet.PetOperationMessage(err, "Không thể giảm sao pet!"),
		}, nil
	}
	h.pushPetStar(ctx, result)
	response := petStarResponse(result)
	response["msg"] = "Đã giảm số sao của pet về 0!"
	return response, nil
}

func parsePetItemArgs(ctx *rtmp.RPCContext, args []interface{}) (characterID, petID, itemID int64, err error) {
	if err = requireArgs(args, 2); err != nil {
		return
	}
	if characterID, err = currentCharacterID(ctx); err != nil {
		return
	}
	if petID, err = parseInt64Arg(args[0]); err != nil {
		return
	}
	itemID, err = parseInt64Arg(args[1])
	return
}

func petStarResponse(result *apppet.PetStarResult) map[string]interface{} {
	return map[string]interface{}{
		"flag":        result.Success,
		"petId":       result.Pet.ID,
		"starNum":     result.Pet.UpgradeNum,
		"growRateAdd": result.Pet.GrowRateAdd,
		"starSlotId":  result.StarItem.ItemID,
		"num":         result.StarItem.Remaining,
	}
}

func (h *Handler) pushPetStar(ctx *rtmp.RPCContext, result *apppet.PetStarResult) {
	sendMaterialUse(ctx, result.StarItem)
	if result.SafeItem != nil {
		sendMaterialUse(ctx, *result.SafeItem)
	}
	sendPetStarState(ctx, result.Pet)
	sendPetPropRefresh(ctx, result.Pet)
}

func sendPetStarState(ctx *rtmp.RPCContext, p *domainpet.Pet) {
	if ctx.Connection == nil {
		return
	}
	_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "upgradeNum", float64(p.UpgradeNum))
	_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "growRateAdd", p.GrowRateAdd)
}
