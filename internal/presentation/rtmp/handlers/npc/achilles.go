// Hands the NPCs of Trận Chiến Achilles and Đấu Trường Tu La and their menus to the handlers of these events.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type Achilles interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetAchilles(arena Achilles) { h.achilles = arena }

func (h *Handler) SetAsura(war Achilles) { h.asura = war }
