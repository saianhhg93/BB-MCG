// Open-sourced by BaoLT

package pet

import (
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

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
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể tăng khế ước!")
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
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể Vũ Hóa pet!")
		return nil, nil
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
		for _, charm := range res.Charms {
			sendMaterialUse(ctx, charm)
		}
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
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể Vũ Hóa pet!")
		return nil, nil
	}

	h.logger.Info("Pet feather next round completed",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("round", res.Round),
		zap.Int("stage", res.Stage))
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.NewGold})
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
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể Tiến Hóa pet!")
		return nil, nil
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
