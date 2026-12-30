// Digging on the field and showing what came out of the ground.
package treasurehunt

import (
	"fmt"
	"time"

	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

const preloadWait = 400 * time.Millisecond

func (h *Handler) dig(ctx *rtmp.RPCContext, charID int64, spawnID int) {
	conn := ctx.Connection
	if !onField(conn) || h.fighting(charID, conn) {
		note(conn, noteBusy)
		return
	}
	find, err := h.Hunt.Dig(ctx.Context, charID, spawnID, conn.GetChannelID())
	if err != nil {
		note(conn, reason(err))
		return
	}
	h.hide(conn.GetChannelID(), spawnID)
	if find.Ledger != nil {
		rtmputils.SendLedger(conn, find.Ledger, h.Items.BuildClientItemDTO)
	}
	if find.Pet != nil {
		_ = rtmp.SendOnAddPet(conn, find.Pet.ToDTO(), 0, "", preloadWait)
	}
	note(conn, fmt.Sprintf("Đào được %d %s.", find.Count, find.Name))
	if !find.Rare {
		return
	}
	if char, err := h.Chars.GetByID(ctx.Context, charID); err == nil && char != nil {
		h.Server.BroadcastToAll("onSystemMidMsg", fmt.Sprintf("%s đào kho báu trong Đấu Trường Đoạt Bảo và may mắn nhận được %d %s.", char.Name, find.Count, find.Name))
	}
}
