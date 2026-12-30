// Chests on the floors and the ranking prize at the city envoy.
package mirage

import (
	"fmt"

	appmirage "mcgame-server/internal/application/mirage"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) open(ctx *rtmp.RPCContext, charID int64, chestID int) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	ids, floor, refusal := h.climbers(ctx, charID)
	if refusal != "" {
		return refusal
	}
	if floor == 0 || floor != appmirage.FloorOf(chestID) {
		return "Bảo rương này không còn nữa."
	}
	finds, err := h.Maze.OpenChest(ctx.Context, charID, ids[1:], chestID)
	if err != nil {
		return reason(err)
	}
	h.refreshFloor(floor)
	for _, f := range finds {
		h.handFind(f, "Bảo rương mở ra: nhận")
	}
	if f := finds[0]; f.Rare {
		h.Server.BroadcastToAll("onSystemMidMsg", fmt.Sprintf("%s mở bảo rương trong Ảo Cảnh Tầm Bảo và may mắn nhận được %d %s.", h.nameOf(ctx.Context, charID), f.Count, h.itemName(f.ItemID)))
	}
	return ""
}

func (h *Handler) handFind(f appmirage.Find, what string) {
	conn := h.conn(f.CharacterID)
	if conn == nil {
		return
	}
	text := fmt.Sprintf("%s %d %s", what, f.Count, h.itemName(f.ItemID))
	if f.Ledger != nil {
		rtmputils.SendLedger(conn, f.Ledger, h.Items.BuildClientItemDTO)
	}
	if f.Mailed {
		text += " (túi đầy, đã gửi qua thư)"
	}
	note(conn, text+".")
}

func (h *Handler) prize(ctx *rtmp.RPCContext, charID int64) string {
	if placeOf(ctx.Connection) != domain.HomeMapID {
		return "Hãy đến gặp Sứ Giả Ảo Cảnh ở Đông Huyền Thành."
	}
	f, rank, err := h.Maze.ClaimPrize(ctx.Context, charID)
	if err != nil {
		return reason(err)
	}
	h.handFind(*f, fmt.Sprintf("Phần thưởng hạng %d:", rank))
	return ""
}
