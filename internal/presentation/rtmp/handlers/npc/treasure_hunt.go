// Hands the envoy, guardians, treasure and menus of Đoạt Bảo Kỳ Binh to the hunt handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type TreasureHunt interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetTreasureHunt(hunt TreasureHunt) { h.treasureHunt = hunt }
