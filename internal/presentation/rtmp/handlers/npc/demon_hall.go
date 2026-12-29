// Hands the NPCs, monsters, chests and menus of Chu Ma Điện to the hall handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type DemonHall interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetDemonHall(hall DemonHall) { h.demonHall = hall }
