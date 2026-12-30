// Hands gatekeeper NPC 1633, guide NPCs 1938-1940, and zl_* scripts to the Zombie Lair handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type ZombieLair interface {
	IsOpen() bool
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetZombieLair(lair ZombieLair) { h.zombieLair = lair }
