// The feathers in the even holes of a wing belong to the pet, so putting a wing on or off changes the pet stats too.
package item

import (
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) refreshPetWearingWingFeathers(ctx *rtmp.RPCContext, charID int64) {
	if h.petService == nil {
		return
	}
	pet, err := h.petService.GetActivePet(ctx.Context, charID)
	if err != nil || pet == nil {
		return
	}
	rtmputils.SendPetPropRefresh(ctx.Connection, pet)
}
