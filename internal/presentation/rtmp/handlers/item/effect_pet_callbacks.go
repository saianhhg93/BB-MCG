// Open-sourced by BaoLT

// Pushes that follow an item used on a pet: life, experience, level with its Mệnh Hồn slots, HP / MP and the stat
// block, for whichever pet was targeted; the battle pet also refreshes its own bar. Experience goes before the level
// because both clients announce the gain and the level-up from the experience value.
package item

import (
	"strconv"
	"time"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type itemCallbackSender interface {
	SendCallback(method string, args ...interface{}) error
}

func sendUpdatedPetCallbacks(sender itemCallbackSender, pets []*domainpet.Pet) {
	if sender == nil {
		return
	}
	if conn, ok := sender.(*rtmp.Connection); ok && conn != nil {
		missing := make(map[int]string)
		for _, pet := range pets {
			if pet != nil && pet.TemplateID > 2330 && !conn.HasLoadedCreatureTemplate(pet.TemplateID) {
				missing[pet.TemplateID] = pet.Name
			}
		}
		if len(missing) > 0 {
			rtmp.PreloadCreatureTemplates(conn, missing, 400*time.Millisecond)
		}
	}
	for _, pet := range pets {
		if pet == nil {
			continue
		}
		_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "life", strconv.Itoa(pet.Life))
		if pet.Level <= 0 {
			continue
		}
		_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "exp", strconv.FormatInt(pet.ClientExperience(), 10))
		_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "level", strconv.Itoa(pet.Level))
		_ = sender.SendCallback("onUpdatePet", float64(pet.ID), "attLastPoint", strconv.Itoa(pet.AttrPoints))
		rtmputils.SendPetSoulSlots(sender, pet)
		if pet.ClientState() == int(domainpet.PetStateBattle) {
			_ = sender.SendCallback("updateActivatePetObj", pet.ToDTO())
		}
		rtmputils.SendPetStats(sender, pet)
	}
}
