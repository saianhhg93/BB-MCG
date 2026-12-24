// PSV (Pet Special View) RTMP RPC handlers for activatePSV and changePSVVisible.
package pet

import (
	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func notifyPSVFailure(ctx *rtmp.RPCContext, err error, fallback string) {
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", apppet.PetOperationMessage(err, fallback))
	}
}

func (h *Handler) ActivatePSV(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 3 {
		return nil, nil
	}
	petID, err1 := parseInt64Arg(args[1])
	petTid, err2 := parseIntArg(args[2])
	if err1 != nil || err2 != nil {
		return nil, nil
	}

	res, err := h.petService.ActivatePSV(ctx.Context, characterID, petID, petTid)
	if err != nil {
		h.logger.Warn("ActivatePSV failed", zap.Int64("char_id", characterID), zap.Int64("pet_id", petID), zap.Error(err))
		notifyPSVFailure(ctx, err, "Không thể kích hoạt dị tướng!")
		return nil, nil
	}

	if ctx.Connection != nil {
		for _, delta := range res.Consumed {
			if delta.Item == nil {
				continue
			}
			if delta.Deleted {
				_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(delta.Item.ID), float64(delta.Item.CalculateSID()))
			} else {
				_ = ctx.Connection.SendCallback("onUpChaSlotStackNum", float64(delta.Item.ID), float64(delta.Remaining), float64(delta.Item.CalculateSID()))
			}
		}
		_ = ctx.Connection.SendCallback("onUpdatePetGuardData", res.GuardPayload)
		if res.IsFollowing && res.Pet != nil {
			h.notifyPetShown(ctx, res.Pet)
		}
	}
	return nil, nil
}

func (h *Handler) ChangePSVVisible(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	petID, err1 := parseInt64Arg(args[1])
	if err1 != nil {
		return nil, nil
	}
	petTid := 0
	if len(args) >= 3 {
		if parsed, parseErr := parseIntArg(args[2]); parseErr == nil {
			petTid = parsed
		}
	}

	res, err := h.petService.ChangePSVVisible(ctx.Context, characterID, petID, petTid)
	if err != nil {
		h.logger.Warn("ChangePSVVisible failed", zap.Int64("char_id", characterID), zap.Int64("pet_id", petID), zap.Error(err))
		notifyPSVFailure(ctx, err, "Không thể đổi hiển thị dị tướng!")
		return nil, nil
	}

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpdatePetGuardData", res.GuardPayload)
		if res.IsFollowing && res.Pet != nil {
			h.notifyPetShown(ctx, res.Pet)
		}
	}
	return nil, nil
}
