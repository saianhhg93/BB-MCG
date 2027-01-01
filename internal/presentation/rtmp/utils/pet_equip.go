// Callbacks shared by every RPC that puts gear on a pet (petEquipOn, useItem, equipOn) for Flash and H5 clients.
package utils

import (
	"fmt"

	apppet "mcgame-server/internal/application/pet"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
)

func SendPetOperationFailure(conn *rtmp.Connection, err error, fallback string) {
	if conn == nil || err == nil {
		return
	}
	_ = conn.SendCallback("onSystemMidMsg", apppet.PetOperationMessage(err, fallback))
}

func SendPetPropRefresh(conn *rtmp.Connection, p *domainpet.Pet) {
	if conn == nil || p == nil {
		return
	}
	data, ok := p.ToDTO()["data"].(map[string]interface{})
	if !ok {
		return
	}
	if prop, ok := data["property"]; ok {
		_ = conn.SendCallback("onRefreshPetProp", map[string]interface{}{"id": p.ID, "s": prop})
	}
}

func SendPetEquipOn(conn *rtmp.Connection, result *apppet.PetEquipOnResult) {
	if conn == nil || result == nil || result.Pet == nil {
		return
	}
	_ = conn.SendCallback("onUpdatePet", float64(result.Pet.ID), fmt.Sprintf("equ%d", result.Slot), float64(result.NewItemID))
	for _, move := range result.Moves {
		_ = conn.SendCallback("onMoveItem", float64(move.FromSID), float64(move.ToSID), float64(move.ItemID))
	}
	SendPetSkillSlots(conn, result.Pet, result.Slot)
	SendPetPropRefresh(conn, result.Pet)
	_ = conn.SendCallback("onPetEquipOn", map[string]interface{}{
		"pid":    result.Pet.ID,
		"pos":    result.Slot,
		"oldSid": result.OldItemID,
		"newSid": result.NewItemID,
	})
}

func SendPetEquipRemovalCallbacks(conn *rtmp.Connection, p *domainpet.Pet, slot int, itemID int64, sendSlotCallback func()) {
	if conn == nil || p == nil {
		return
	}
	if sendSlotCallback != nil {
		sendSlotCallback()
	}
	_ = conn.SendCallback("onUpdatePet", float64(p.ID), fmt.Sprintf("equ%d", slot), float64(0))
	SendPetSkillSlots(conn, p, slot)
	SendPetPropRefresh(conn, p)
	_ = conn.SendCallback("onPetEquipOff", map[string]interface{}{
		"pid": p.ID,
		"pos": slot,
		"sid": itemID,
	})
}
