// Pet pushes shared by every place that levels a pet or changes its stats: the Mệnh Hồn slot count of the pet's level
// (onPetLevelUp takes one object {pid, openNum} on both clients) and the stat block of the pet panel.
package utils

import (
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
)

type PetCallbackSender interface {
	SendCallback(method string, args ...interface{}) error
}

func SendPetSoulSlots(sender PetCallbackSender, pet *domainpet.Pet) {
	if sender == nil || pet == nil {
		return
	}
	open := pet.SoulOpenSlots()
	if open <= 0 {
		return
	}
	_ = sender.SendCallback("onPetLevelUp", map[string]interface{}{"pid": pet.ID, "openNum": open})
}

func SendPetStats(sender PetCallbackSender, pet *domainpet.Pet) {
	if sender == nil || pet == nil {
		return
	}
	_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "currentHp", strconv.Itoa(pet.CurrentHP))
	_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "currentMp", strconv.Itoa(pet.CurrentMP))
	dto := pet.ToDTO()
	if data, ok := dto["data"].(map[string]interface{}); ok {
		dto = data
	}
	if property, ok := dto["property"]; ok {
		_ = sender.SendCallback("onRefreshPetProp", map[string]interface{}{"id": pet.ID, "s": property})
	}
}
