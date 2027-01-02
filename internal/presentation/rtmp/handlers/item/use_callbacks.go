// Pushes the client callbacks that follow a used item.
package item

import (
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) sendEffectCallbacks(ctx *rtmp.RPCContext, result map[string]interface{}, char *character.Character) {
	if result == nil {
		return
	}

	if msg, ok := result["message"].(string); ok && msg != "" {
		ctx.Connection.SendCallback("onSystemMidMsgOrNote", msg)
	}
	if sysSay, ok := result["system_say"].(string); ok && sysSay != "" {
		ctx.Connection.SendCallback("onSystemSay", sysSay)
	}
	if grantedItems, ok := result["granted_items"].([]*appitem.GrantedItemResult); ok {
		for _, gi := range grantedItems {
			if gi.Item != nil {
				ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(gi.Item))
			}
		}
	}
	if pets, ok := result["pets"].([]map[string]interface{}); ok {
		for _, petDTO := range pets {
			sendOnAddPetSafe(ctx.Connection, petDTO)
		}
	}
	if updatedPets, ok := result["updated_pets"].([]*domainpet.Pet); ok && len(updatedPets) > 0 {
		sendUpdatedPetCallbacks(ctx.Connection, updatedPets)
	}
	if wire, ok := result["monster_heart_wire"].(map[string]interface{}); ok && wire != nil {
		ctx.Connection.SendCallback("updateMonsterHeartPanel", wire)
	}
	if delta, ok := result["talent_stone_delta"].(map[string]interface{}); ok {
		ctx.Connection.SendCallback("onAddTalentStoneInBag", delta)
	}
	if bag, ok := result["pet_stone_bag"].([]interface{}); ok {
		ctx.Connection.SendCallback("updatePetStoneBagData", bag)
	}
	if tempItems, ok := result["temp_bag_items"].([]*appitem.TempBagItemData); ok && len(tempItems) > 0 {
		items := make([]map[string]interface{}, 0, len(tempItems))
		for _, ti := range tempItems {
			items = append(items, map[string]interface{}{
				"itemType": ti.ItemType,
				"itemId":   ti.ItemID,
				"stackNum": ti.StackNum,
				"quality":  ti.Quality,
				"binded":   ti.Binded,
			})
		}
		ctx.Connection.SendCallback("warnTemporaryBag", items)
	}
	h.sendStructuredRewardCallbacks(ctx, result, char)
}

func sendOnAddPetSafe(conn *rtmp.Connection, petDTO map[string]interface{}) {
	_ = rtmp.SendOnAddPet(conn, petDTO, 0, "", 400*time.Millisecond)
}
