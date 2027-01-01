// Hands the gatekeepers 2571 and 421, the stage hosts, and the sky_* scripts to Công Viên Trên Không.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

const skyParkGateNPC = 2571

type SkyPark interface {
	GateMenu() (string, []map[string]interface{})
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetSkyPark(park SkyPark) { h.skyPark = park }

func (h *Handler) skyParkMenu() (string, []map[string]interface{}) {
	if h.skyPark == nil {
		return "Lễ hội Công Viên Trên Không hiện chưa mở, hãy quay lại sau nhé!", nil
	}
	return h.skyPark.GateMenu()
}
