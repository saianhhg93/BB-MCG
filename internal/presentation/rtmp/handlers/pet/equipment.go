// Open-sourced by BaoLT

// Pet equipment handlers mirror the Flash pet panel contract for equip and unequip callbacks.
package pet

import (
	"fmt"

	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) PetEquipOn(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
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

	itemID, err := parseInt64Arg(args[1])
	if err != nil {
		return nil, err
	}

	result, err := h.petService.EquipPetItem(ctx.Context, characterID, petID, itemID)
	if err != nil {
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể mặc trang bị này cho pet!")
		return rtmp.ErrorToResponse(err), nil
	}

	rtmputils.SendPetEquipOn(ctx.Connection, result)

	return map[string]interface{}{"success": true}, nil
}

func (h *Handler) PetEquipOff(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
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

	itemID, err := parseInt64Arg(args[1])
	if err != nil {
		return nil, err
	}

	result, err := h.petService.UnequipPetItem(ctx.Context, characterID, petID, itemID)
	if err != nil {
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể tháo trang bị pet!")
		return rtmp.ErrorToResponse(err), nil
	}

	slotKey := fmt.Sprintf("equ%d", result.Slot)
	_ = ctx.Connection.SendCallback("onMoveItem", float64(result.Move.FromSID), float64(result.Move.ToSID), float64(result.Move.ItemID))
	_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), slotKey, float64(0))
	rtmputils.SendPetSkillSlots(ctx.Connection, result.Pet, result.Slot)
	sendPetPropRefresh(ctx, result.Pet)
	_ = ctx.Connection.SendCallback("onPetEquipOff", map[string]interface{}{
		"pid": result.Pet.ID,
		"pos": result.Slot,
		"sid": result.ItemID,
	})

	return map[string]interface{}{"success": true}, nil
}
