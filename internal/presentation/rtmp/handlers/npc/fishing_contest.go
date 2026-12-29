// Hands the NPCs, menus and casts of Thi Câu Cá to the contest handler.
package npc

import "mcgame-server/internal/infrastructure/rtmp"

type FishingContest interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
	Cancel(conn *rtmp.Connection) bool
}

func (h *Handler) SetFishingContest(contest FishingContest) { h.fishingContest = contest }

func (h *Handler) OpenShop(ctx *rtmp.RPCContext, shopID int) error {
	return sendDirectNPCShop(ctx, h.gameData, shopID)
}
