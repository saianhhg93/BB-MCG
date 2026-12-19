// Open-sourced by BaoLT

package pet

import (
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) PetEat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 6); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	mainPetID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	costPetID, err := parseInt64Arg(args[1])
	if err != nil {
		return nil, err
	}
	useLuckItem := parseBoolArg(args[2])
	luckNum, err := parseIntArg(args[3])
	if err != nil {
		luckNum = 0
	}
	aptValue, err := parseIntArg(args[4])
	if err != nil {
		return nil, err
	}
	aptType := domainpet.AptitudeType(aptValue)
	passHash, ok := args[5].(string)
	if !ok || passHash == "" {
		h.logger.Warn("PetEat: missing secondary password", zap.Int64("character_id", characterID))
		return map[string]interface{}{"success": false}, nil
	}

	if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
		h.logger.Warn("PetEat: secondary password verification failed", zap.Int64("character_id", characterID), zap.Error(err))
		if notifyErr := rtmputils.NotifySecondaryPasswordFailure(ctx.Connection); notifyErr != nil {
			h.logger.Error("PetEat: failed to notify client about secondary password failure", zap.Error(notifyErr))
		}
		return map[string]interface{}{"success": false}, nil
	}

	p, err := h.petService.PetEat(ctx.Context, characterID, mainPetID, costPetID, useLuckItem, luckNum, aptType)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet eat completed",
		zap.Int64("character_id", characterID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int64("cost_pet_id", costPetID))

	if err := rtmputils.CacheSecondaryPassword(ctx.Connection, passHash); err != nil {
		h.logger.Error("PetEat: failed to sync client password", zap.Error(err))
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onDelPet", float64(costPetID))
	}
	sendPetAttributeRefresh(ctx, p)

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) EnsurePetEat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return map[string]interface{}{"success": true}, nil
}

func (h *Handler) PetStar(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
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

	p, err := h.petService.UpgradeStar(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet star upgraded",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("stars", p.UpgradeNum))
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "upgradeNum", float64(p.UpgradeNum))
	}
	sendPetPropRefresh(ctx, p)

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) ContractPet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	firstArg, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}

	if len(args) >= 2 || (firstArg >= 1 && firstArg <= 4) {
		autoBuy := false
		if len(args) >= 2 {
			autoBuy = parseBoolArg(args[1])
		}
		return h.runContractPetTrain(ctx, characterID, firstArg, autoBuy, 1)
	}

	p, err := h.petService.ContractPet(ctx.Context, characterID, firstArg)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet contracted",
		zap.Int64("character_id", characterID),
		zap.Int("template_id", firstArg),
		zap.Int64("pet_id", p.ID))

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) ContractPetTen(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 1); err != nil {
		return nil, err
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	selectType, err := parseIntArg(args[0])
	if err != nil {
		return nil, err
	}
	autoBuy := false
	if len(args) >= 2 {
		autoBuy = parseBoolArg(args[1])
	}
	return h.runContractPetTrain(ctx, characterID, selectType, autoBuy, 10)
}

func (h *Handler) runContractPetTrain(ctx *rtmp.RPCContext, characterID int64, selectType int, autoBuy bool, times int) (interface{}, error) {
	res, err := h.petService.TrainContractPet(ctx.Context, characterID, selectType, autoBuy, times)
	if err != nil {
		return nil, nil
	}
	if res.NeedConfirmGold > 0 {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onEnsureBuyContract", float64(res.NeedConfirmGold))
		}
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
		if res.GoldSpent > 0 && res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Char.Gold})
		}
	}
	h.refreshActivePetProp(ctx, characterID)
	return map[string]interface{}{
		"type":   res.Type,
		"newLvl": res.NewLvl,
		"newExp": res.NewExp,
	}, nil
}

func (h *Handler) PetStarClear(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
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

	p, err := h.petService.ClearStars(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet stars cleared",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID))
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "upgradeNum", float64(0))
	}
	sendPetPropRefresh(ctx, p)

	return map[string]interface{}{
		"success": true,
		"pet":     p.ToDTO(),
	}, nil
}

func (h *Handler) ToPetFeather(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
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

	useProtect := false
	if len(args) >= 2 {
		useProtect = parseBoolArg(args[1])
	}

	res, err := h.petService.FeatherPet(ctx.Context, characterID, petID, useProtect)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet feather upgrade completed",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("round", res.Round),
		zap.Int("stage", res.Stage))
	if ctx.Connection != nil {
		if res.SpentNP {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"npPnt": res.NewNpPnt})
		}
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(res.PID), "envoInfo", res.Pet.Property["envoInfo"])
	}
	sendPetPropRefresh(ctx, res.Pet)

	return map[string]interface{}{
		"num":     res.Num,
		"pid":     res.PID,
		"success": res.Success,
		"round":   res.Round,
		"stage":   res.Stage,
		"protect": res.Protect,
	}, nil
}

func (h *Handler) ToPetFeatherNextStep(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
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

	res, err := h.petService.FeatherPetNextStep(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet feather next round completed",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("round", res.Round),
		zap.Int("stage", res.Stage))
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(res.PID), "envoInfo", res.Pet.Property["envoInfo"])
	}
	sendPetPropRefresh(ctx, res.Pet)

	return map[string]interface{}{
		"num":     res.Num,
		"pid":     res.PID,
		"success": res.Success,
		"round":   res.Round,
		"stage":   res.Stage,
		"protect": res.Protect,
	}, nil
}

func (h *Handler) ToPetEnvolution(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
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

	res, err := h.petService.EvolvePetWithHandbook(ctx.Context, characterID, petID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	p := res.Pet
	h.logger.Info("Pet evolved",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("evolution_level", p.EvolutionLv),
		zap.Int("new_tid", res.TID))
	if ctx.Connection != nil {
		dto := petDTOData(p)
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "tid", float64(res.TID))
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "creatureData", dto["creatureData"])
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "envoInfo", res.Envo)
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), "evolutionLv", float64(p.EvolutionLv))
		for _, key := range []string{"aptStrength", "aptAgility", "aptStamina", "aptIntelligence", "aptEnergy"} {
			if val, ok := dto[key]; ok {
				_ = ctx.Connection.SendCallback("onUpdatePet", float64(p.ID), key, val)
			}
		}
	}
	sendPetPropRefresh(ctx, p)

	return map[string]interface{}{
		"success": true,
		"pid":     res.PID,
		"tid":     res.TID,
		"envo":    res.Envo,
		"pet":     p.ToDetailDTO(),
	}, nil
}
