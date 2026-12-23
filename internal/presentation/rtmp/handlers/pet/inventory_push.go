// Inventory callbacks for pet upgrade operations: consumed material stacks and refreshed equipment instances.
package pet

import (
	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func sendMaterialUse(ctx *rtmp.RPCContext, use apppet.PetMaterialUse) {
	if ctx == nil || ctx.Connection == nil || use.ItemID <= 0 {
		return
	}
	if use.Remaining <= 0 {
		_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(use.ItemID), float64(use.SID))
		return
	}
	_ = ctx.Connection.SendCallback("onUpChaSlotStackNum", float64(use.ItemID), float64(use.Remaining), float64(use.SID))
}

func (h *Handler) trackItem(ctx *rtmp.RPCContext, charID, itemID int64) apppet.PetMaterialUse {
	_, use, _ := h.petService.ItemClientState(ctx.Context, charID, itemID)
	return use
}

func (h *Handler) pushItemInstance(ctx *rtmp.RPCContext, charID, itemID int64) {
	if ctx.Connection == nil {
		return
	}
	if dto, _, ok := h.petService.ItemClientState(ctx.Context, charID, itemID); ok {
		_ = ctx.Connection.SendCallback("onAddCharactorSlot", dto)
	}
}

func (h *Handler) finishPetEquipOperation(ctx *rtmp.RPCContext, material apppet.PetMaterialUse, char *character.Character, opErr error) {
	if opErr != nil {
		rtmputils.SendPetOperationFailure(ctx.Connection, opErr, "Không thể nâng cấp trang bị pet!")
	}
	if char == nil || ctx.Connection == nil {
		return
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "money": char.Money})
	if material.ItemID <= 0 {
		return
	}
	_, after, ok := h.petService.ItemClientState(ctx.Context, char.ID, material.ItemID)
	if !ok {
		after = apppet.PetMaterialUse{ItemID: material.ItemID, SID: material.SID}
	}
	sendMaterialUse(ctx, after)
}
