// petXsd / petPzXsd / petXd / petEat / ensurePetEat handlers. Both clients read the short result objects below; a rejected
// request answers null, which unlocks the panel button, plus a message with the reason.
package pet

import (
	"context"
	"fmt"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type petRefineFunc func(ctx context.Context, charID, petID, itemID int64) (*apppet.PetRefineResult, error)

func (h *Handler) runPetRefine(ctx *rtmp.RPCContext, args []interface{}, refine petRefineFunc) (*apppet.PetRefineResult, error) {
	characterID, petID, itemID, err := parsePetItemArgs(ctx, args)
	if err != nil {
		return nil, err
	}
	result, err := refine(ctx.Context, characterID, petID, itemID)
	if err != nil {
		h.logger.Info("Pet refine rejected", zap.Int64("character_id", characterID), zap.Int64("pet_id", petID), zap.Error(err))
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể thực hiện, vui lòng thử lại!")
		return nil, nil
	}
	sendMaterialUse(ctx, result.Item)
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(petID), result.Key, result.Value)
	}
	sendPetPropRefresh(ctx, result.Pet)
	return result, nil
}

func petRefineResponse(result *apppet.PetRefineResult) map[string]interface{} {
	return map[string]interface{}{
		"f":       true,
		"p":       result.Pet.ID,
		"t":       result.Key,
		"type":    result.Key,
		"num":     result.Value,
		"before":  result.Before,
		"after":   result.Rolled,
		"aptHigh": result.Higher,
		"i":       result.Item.ItemID,
		"n":       result.Item.Remaining,
	}
}

func (h *Handler) PetXsd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	result, err := h.runPetRefine(ctx, args, h.petService.WashAptitude)
	if err != nil || result == nil {
		return nil, err
	}
	return petRefineResponse(result), nil
}

func (h *Handler) PetPzXsd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	result, err := h.runPetRefine(ctx, args, h.petService.RerollGrowth)
	if err != nil || result == nil {
		return nil, err
	}
	return petRefineResponse(result), nil
}

func (h *Handler) PetXd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	result, err := h.runPetRefine(ctx, args, h.petService.ResetPetPoints)
	if err != nil || result == nil {
		return nil, err
	}
	return map[string]interface{}{"f": true, "pet": petDTOData(result.Pet)}, nil
}

func (h *Handler) PetEat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 6); err != nil {
		return nil, err
	}
	characterID, mainPetID, costPetID, err := parsePetItemArgs(ctx, args)
	if err != nil {
		return nil, err
	}
	aptType, err := parseIntArg(args[4])
	if err != nil {
		return nil, err
	}
	luckItemID, luckNum := int64(0), 0
	if id, idErr := parseInt64Arg(args[2]); idErr == nil {
		luckItemID = id
		luckNum, _ = parseIntArg(args[3])
	}

	passHash, _ := args[5].(string)
	if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
		h.logger.Warn("PetEat: secondary password verification failed", zap.Int64("character_id", characterID), zap.Error(err))
		if notifyErr := rtmputils.NotifySecondaryPasswordFailure(ctx.Connection); notifyErr != nil {
			h.logger.Error("PetEat: failed to notify client about secondary password failure", zap.Error(notifyErr))
		}
		return nil, nil
	}
	if err := rtmputils.CacheSecondaryPassword(ctx.Connection, passHash); err != nil {
		h.logger.Error("PetEat: failed to sync client password", zap.Error(err))
	}

	result, err := h.petService.VirtualizePet(ctx.Context, characterID, mainPetID, costPetID, luckItemID, luckNum, aptType)
	if err != nil {
		h.logger.Info("PetEat rejected", zap.Int64("character_id", characterID), zap.Error(err))
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể ảo hóa pet!")
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onDelPet", float64(costPetID))
	}
	if result.LuckItem != nil {
		sendMaterialUse(ctx, *result.LuckItem)
	}
	return h.finishPetEat(ctx, result), nil
}

func (h *Handler) EnsurePetEat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
		return nil, err
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	result, err := h.petService.ConfirmVirtualizePet(ctx.Context, characterID, petID)
	if err != nil {
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể ảo hóa pet!")
		return nil, nil
	}
	return h.finishPetEat(ctx, result), nil
}

func (h *Handler) finishPetEat(ctx *rtmp.RPCContext, result *apppet.PetEatResult) map[string]interface{} {
	response := map[string]interface{}{
		"succ":     result.Success,
		"isHint":   result.NeedChoice,
		"petId":    result.Pet.ID,
		"aptType":  result.AptType,
		"propName": result.Key,
		"value":    result.Value,
		"costPet":  result.CostPetID,
		"costItem": result.LuckUsed,
	}
	switch {
	case result.Success:
		response["msg"] = fmt.Sprintf("Ảo hóa thành công, tư chất tăng thêm %d!", result.Value)
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), result.Key, float64(result.Value))
		}
		sendPetPropRefresh(ctx, result.Pet)
	case result.NeedChoice:
		response["msg"] = "Ảo hóa thành công, vui lòng chọn có ứng dụng kết quả mới hay không!"
	default:
		response["msg"] = "Ảo hóa thất bại, pet phụ đã mất!"
	}
	return response
}
