// Hands the two NPCs of Trận Chiến Achilles and their menus to the arena handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type Achilles interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetAchilles(arena Achilles) { h.achilles = arena }
