// Open-sourced by BaoLT

package combat

import (
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func sendBattlePetProgressCallbacks(sender battleRewardCallbackSender, pet *domainpet.Pet, leveledUp bool) {
	if sender == nil || pet == nil {
		return
	}

	if pet.CurrentHP < 1 && pet.MaxHP > 0 {
		pet.CurrentHP = 1
	}
	_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "currentHp", strconv.Itoa(pet.CurrentHP))
	_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "currentMp", strconv.Itoa(pet.CurrentMP))
	_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "exp", strconv.FormatInt(pet.ClientExperience(), 10))
	_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "life", strconv.Itoa(pet.Life))
	if leveledUp {
		_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "level", strconv.Itoa(pet.Level))
		rtmputils.SendPetSoulSlots(sender, pet)
	}

	petDTO := pet.ToDTO()
	data, ok := petDTO["data"].(map[string]interface{})
	if !ok {
		return
	}
	prop, ok := data["property"]
	if !ok {
		return
	}

	_ = sender.SendCallback("onRefreshPetProp", map[string]interface{}{
		"id": pet.ID,
		"s":  prop,
	})
}
