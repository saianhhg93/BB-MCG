// Sends what a seal operation changed: bag slots, the temp bag, then the stats (onUPP also carries dust and gold). A
// refusal tells the player why instead of failing silently. A gem goes off when its seal loses a stone, so H5 also gets
// the gems again (Flash has no skill gems).
package stoneseal

import (
	"errors"

	appstoneseal "mcgame-server/internal/application/stoneseal"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

var refusals = []struct {
	err     error
	message string
}{
	{appstoneseal.ErrNotDiamond, "Cần đúng cấp Kim cương để khai ấn!"},
	{appstoneseal.ErrItemNotFound, "Không tìm thấy vật phẩm trong túi!"},
	{appstoneseal.ErrNotSealStone, "Chỉ có thể khảm bảo thạch vào ô ấn!"},
	{appstoneseal.ErrInsufficientDust, "Không đủ Bụi Ấn Thạch!"},
	{appstoneseal.ErrInsufficientGold, "Không đủ Vàng!"},
	{appstoneseal.ErrHoleNotBored, "Ô ấn chưa được khai mở!"},
	{appstoneseal.ErrHoleAlreadyBored, "Ô ấn này đã được khai mở!"},
	{appstoneseal.ErrHoleOccupied, "Ô ấn đã có bảo thạch!"},
	{appstoneseal.ErrMaxSealLevel, "Kết ấn đã đạt cấp tối đa!"},
	{pkgerrors.ErrInventoryFull, "Túi đồ không đủ chỗ trống!"},
}

func (h *Handler) finish(ctx *rtmp.RPCContext, charID int64, method string, result *appstoneseal.Result, err error) map[string]interface{} {
	if result != nil && result.Ledger != nil && ctx.Connection != nil {
		changes := rtmputils.SendLedger(ctx.Connection, result.Ledger, h.itemDTO)
		if changes.TempBag {
			h.pushTempBag(ctx, charID)
		}
	}
	if err != nil {
		h.logger.Warn(method+" failed", zap.Int64("char_id", charID), zap.Error(err))
		for _, refusal := range refusals {
			if errors.Is(err, refusal.err) && ctx.Connection != nil {
				_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", refusal.message)
				break
			}
		}
		return failResp()
	}
	h.pushStatRefresh(ctx, charID)
	h.pushGems(ctx, charID)
	return okResp(result.Data)
}

func (h *Handler) pushGems(ctx *rtmp.RPCContext, charID int64) {
	if h.gems == nil || ctx.Connection == nil || !ctx.Connection.IsWebSocket() {
		return
	}
	if gems, err := h.gems.Gems(ctx.Context, charID); err == nil && len(gems) > 0 {
		_ = ctx.Connection.SendCallback("onSkillGems", gems)
	}
}

func (h *Handler) pushTempBag(ctx *rtmp.RPCContext, charID int64) {
	if h.bags == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendTempBag(ctx, h.bags, char)
}
