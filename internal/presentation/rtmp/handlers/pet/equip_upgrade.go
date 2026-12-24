// Pet equipment upgrade, color/bind/prefix modification, sublimation, restrain, element, and contract handlers.
package pet

import (
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) PetEquLevelUp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"flag": false}, nil
	}
	equID, err1 := parseInt64Arg(args[0])
	matID, err2 := parseInt64Arg(args[1])
	if err1 != nil || err2 != nil {
		return map[string]interface{}{"flag": false}, nil
	}
	material := h.trackItem(ctx, charID, matID)
	res, char, opErr := h.petService.PetEquLevelUp(ctx.Context, charID, equID, matID)
	h.finishPetEquipOperation(ctx, material, char, opErr)
	if opErr != nil {
		return map[string]interface{}{"flag": false}, nil
	}
	h.pushItemInstance(ctx, charID, equID)
	h.refreshPetByEquippedItem(ctx, charID, equID)
	return res, nil
}

func (h *Handler) PetEquModColor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"flag": false, "num": 0}, nil
	}
	equID, err1 := parseInt64Arg(args[0])
	matID, err2 := parseInt64Arg(args[1])
	if err1 != nil || err2 != nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil
	}
	material := h.trackItem(ctx, charID, matID)
	res, char, opErr := h.petService.PetEquModColor(ctx.Context, charID, equID, matID)
	h.finishPetEquipOperation(ctx, material, char, opErr)
	if opErr != nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil
	}
	if res["flag"] == true {
		h.pushItemInstance(ctx, charID, equID)
		h.refreshPetByEquippedItem(ctx, charID, equID)
	}
	return res, nil
}

func (h *Handler) PetEquModBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"f": false}, nil
	}
	equID, err1 := parseInt64Arg(args[0])
	matID, err2 := parseInt64Arg(args[1])
	if err1 != nil || err2 != nil {
		return map[string]interface{}{"f": false}, nil
	}
	material := h.trackItem(ctx, charID, matID)
	res, char, opErr := h.petService.PetEquModBind(ctx.Context, charID, equID, matID)
	h.finishPetEquipOperation(ctx, material, char, opErr)
	if opErr != nil {
		return map[string]interface{}{"f": false}, nil
	}
	return res, nil
}

func (h *Handler) SurepetEquModBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"f": ""}, nil
	}
	decision, _ := parseIntArg(args[0])
	res, equ, opErr := h.petService.SurePetEquModBind(ctx.Context, charID, decision)
	if opErr != nil {
		return map[string]interface{}{"f": ""}, nil
	}
	if equ != nil {
		h.pushItemInstance(ctx, charID, equ.ID)
		h.refreshPetByEquippedItem(ctx, charID, equ.ID)
	}
	return res, nil
}

func (h *Handler) PetEquModPre(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"f": false}, nil
	}
	equID, err1 := parseInt64Arg(args[0])
	matID, err2 := parseInt64Arg(args[1])
	if err1 != nil || err2 != nil {
		return map[string]interface{}{"f": false}, nil
	}
	material := h.trackItem(ctx, charID, matID)
	res, char, opErr := h.petService.PetEquModPre(ctx.Context, charID, equID, matID)
	h.finishPetEquipOperation(ctx, material, char, opErr)
	if opErr != nil {
		return map[string]interface{}{"f": false}, nil
	}
	return res, nil
}

func (h *Handler) SurePetEquModPre(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{"f": ""}, nil
	}
	decision, _ := parseIntArg(args[0])
	res, equ, opErr := h.petService.SurePetEquModPre(ctx.Context, charID, decision)
	if opErr != nil {
		return map[string]interface{}{"f": ""}, nil
	}
	if equ != nil {
		h.pushItemInstance(ctx, charID, equ.ID)
		h.refreshPetByEquippedItem(ctx, charID, equ.ID)
	}
	return res, nil
}

func (h *Handler) SublimePetEquip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	equID, err1 := parseInt64Arg(args[0])
	if err1 != nil {
		return nil, nil
	}
	var dustID int64
	if len(args) >= 2 && args[1] != nil {
		if parsed, parseErr := parseInt64Arg(args[1]); parseErr == nil {
			dustID = parsed
		}
	}
	autoBuy := false
	if len(args) >= 3 {
		if b, ok := args[2].(bool); ok {
			autoBuy = b
		}
	}
	res, opErr := h.petService.SublimePetEquip(ctx.Context, charID, equID, dustID, autoBuy)
	return h.finishPetSublime(ctx, charID, res, opErr, "validateSublimePet", func(gold int64) []interface{} {
		return []interface{}{float64(equID), float64(dustID), gold}
	})
}

func (h *Handler) finishPetSublime(ctx *rtmp.RPCContext, charID int64, res *appitem.SublimeResult, opErr error, confirm string, confirmArgs func(int64) []interface{}) (interface{}, error) {
	if ctx.Connection == nil {
		return nil, nil
	}
	if res != nil {
		rtmputils.SendLedger(ctx.Connection, res.Ledger, h.petService.ItemDTO)
	}
	if opErr != nil {
		h.logger.Warn("Pet sublimation step refused", zap.Int64("char_id", charID), zap.String("confirm", confirm), zap.Error(opErr))
		rtmputils.SendPetOperationFailure(ctx.Connection, opErr, appitem.RefusalText(opErr, "Thao tác thất bại, vật phẩm đã được hoàn lại!"))
		return nil, nil
	}
	if res.NeedConfirm > 0 {
		_ = ctx.Connection.SendCallback(confirm, confirmArgs(res.NeedConfirm)...)
		return nil, nil
	}
	if len(res.Wallet) > 0 {
		_ = ctx.Connection.SendCallback("onUPP", res.Wallet)
	}
	h.pushItemInstance(ctx, charID, res.Equip.ID)
	h.refreshPetByEquippedItem(ctx, charID, res.Equip.ID)
	resp := map[string]interface{}{"itemId": res.Equip.ID, "flagStr": res.FlagStr}
	if res.DustRemaining != nil {
		resp["num"] = *res.DustRemaining
	}
	return resp, nil
}

func (h *Handler) OnValidateSublimePet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, nil
	}
	dustArg := interface{}(0)
	if len(args) >= 2 {
		dustArg = args[1]
	}
	return h.SublimePetEquip(ctx, []interface{}{args[0], dustArg, true})
}

func (h *Handler) RestrainPetEquip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 3 {
		return nil, nil
	}
	equID, err1 := parseInt64Arg(args[0])
	if err1 != nil {
		return nil, nil
	}
	var dustID int64
	if args[1] != nil {
		if parsed, parseErr := parseInt64Arg(args[1]); parseErr == nil {
			dustID = parsed
		}
	}
	element, err3 := parseIntArg(args[2])
	if err3 != nil {
		return nil, nil
	}
	autoBuy := false
	if len(args) >= 4 {
		if b, ok := args[3].(bool); ok {
			autoBuy = b
		}
	}
	res, opErr := h.petService.RestrainPetEquip(ctx.Context, charID, equID, dustID, element, autoBuy)
	return h.finishPetSublime(ctx, charID, res, opErr, "validateRestrainPet", func(int64) []interface{} {
		return []interface{}{float64(equID), element}
	})
}

func (h *Handler) OnValidateRestrainPet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, nil
	}
	return h.RestrainPetEquip(ctx, []interface{}{args[0], nil, args[1], true})
}

func (h *Handler) ElementPet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	petID, err1 := parseInt64Arg(args[0])
	element, err2 := parseIntArg(args[1])
	if err1 != nil || err2 != nil {
		return nil, nil
	}
	res, opErr := h.petService.ElementPet(ctx.Context, charID, petID, element)
	if opErr != nil {
		rtmputils.SendPetOperationFailure(ctx.Connection, opErr, "Không thể đổi nguyên tố pet!")
		return nil, nil
	}
	if res.Char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": res.Char.MoneyBind, "money": res.Char.Money})
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(res.PetID), "element", float64(res.Element))
	}
	return map[string]interface{}{
		"petId":   res.PetID,
		"element": res.Element,
	}, nil
}

func (h *Handler) EnsureBuyContractPet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	selectType, err1 := parseIntArg(args[0])
	if err1 != nil {
		return nil, nil
	}
	res, opErr := h.petService.EnsureBuyContractPet(ctx.Context, charID, selectType)
	if opErr != nil {
		h.logger.Warn("EnsureBuyContractPet failed", zap.Int64("char_id", charID), zap.Error(opErr))
		rtmputils.SendPetOperationFailure(ctx.Connection, opErr, "Không thể tăng khế ước!")
		return nil, nil
	}
	if ctx.Connection != nil {
		if res.GoldSpent > 0 && res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Char.Gold})
		}
	}
	h.refreshActivePetProp(ctx, charID)
	return map[string]interface{}{
		"type":   res.Type,
		"newLvl": res.NewLvl,
		"newExp": res.NewExp,
	}, nil
}
