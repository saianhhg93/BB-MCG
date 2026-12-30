// Delegates angel_accept_* and angel_decline scripts to the Angel Blessing handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type AngelBlessing interface {
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetAngelBlessing(a AngelBlessing) { h.angelBlessing = a }
