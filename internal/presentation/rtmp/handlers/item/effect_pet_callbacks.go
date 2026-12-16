// Open-sourced by BaoLT

package item

import (
	"strconv"
	"time"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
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
	}
}
