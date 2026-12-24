// An item whose buff is weaker than the active one of its group is not used up. H5 asks the player with
// selectCoverLongBuff, and the item is paid when coverLongBuff comes back. The Flash client has no such prompt, so it
// only gets the notice and the stronger buff stays.
package item

import (
	"context"
	"errors"

	appbuff "mcgame-server/internal/application/buff"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) offerWeakerBuff(ctx *rtmp.RPCContext, charID, itemID int64, err error) bool {
	var weaker *appbuff.WeakerBuffError
	if !errors.As(err, &weaker) || h.buffService == nil {
		return false
	}
	h.notify(ctx, "Đang có hiệu ứng cùng loại ở bậc cao hơn, vật phẩm được giữ lại!")
	if ctx == nil || ctx.Connection == nil || !ctx.Connection.IsWebSocket() {
		return true
	}
	conn := ctx.Connection
	payload := h.buffService.OfferCover(charID, weaker.Request, func(payCtx context.Context) (func(context.Context), error) {
		defer h.lockCharacterItems(charID)()
		ledger := h.itemService.OpenLedger(charID)
		if err := ledger.Take(payCtx, itemID, 1); err != nil {
			return nil, err
		}
		rtmputils.SendLedger(conn, ledger, h.itemDTO)
		return func(undoCtx context.Context) {
			_ = ledger.Undo(undoCtx)
			rtmputils.SendLedger(conn, ledger, h.itemDTO)
		}, nil
	})
	_ = conn.SendCallback("selectCoverLongBuff", payload)
	return true
}
