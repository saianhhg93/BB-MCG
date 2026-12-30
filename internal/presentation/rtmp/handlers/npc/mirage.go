// Hands the envoys, monsters, chests and menus of Ảo Cảnh Tầm Bảo to the maze handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type Mirage interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetMirage(maze Mirage) { h.mirage = maze }
