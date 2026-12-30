// NPC answers that show the character's real numbers (activity points of today, spirit points, valor medals) and the
// guides of features opened from the activity bar rather than from the NPC.
//
// Menu entries whose original rule is unknown (prices, amounts, title thresholds) are not listed by the NPCs, so a
// player never picks an entry that does nothing.
package npc

import (
	"context"
	"fmt"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type ActivityPoints interface {
	GetState(ctx context.Context, characterID int64) (map[string]interface{}, error)
}

const (
	balanceUnavailable = "Hiện chưa xem được số điểm, vui lòng thử lại sau."

	autoCultivationGuide = "Tự động thần tu nằm trong [Ủy Thác Tự Động] ở khu hoạt động: bấm biểu tượng đó rồi chọn NV Thần Tu."

	potentialDrugInfo = `Tiềm Năng Bí Dược tăng 1 điểm thuộc tính ngẫu nhiên cho nhân vật (Lực, Xảo, Nhẫn, Trí, Thần).
Mỗi người dùng tối đa 30 Tiềm Năng Bí Dược, 40 Tiềm Năng Bí Dược (2) và 50 Tiềm Năng Bí Dược (3).`

	secretRealmRules = `1. Bấm biểu tượng [Thám Hiểm Bí Cảnh] ở khu hoạt động để tham gia.
2. Đổ Xí Ngầu để tiến lên từng ô. Mỗi ngày mua tối đa 50 Xí Ngầu: Xí Ngầu Thường 20 Vàng, Xí Ngầu May Mắn 50 Vàng.
3. Các ô có thể cho vật phẩm, EXP, ngân phiếu, gặp quái hoặc dính bẫy.
4. Khi dính bẫy phải chờ hết giờ, có thể nhờ người khác giải cứu hoặc dùng Vàng để giải trừ.`
)

func (h *Handler) SetActivityPoints(points ActivityPoints) {
	h.activityPoints = points
}

func (h *Handler) tellActivityPoints(ctx *rtmp.RPCContext, characterID int64) {
	msg := balanceUnavailable
	if h.activityPoints != nil {
		state, err := h.activityPoints.GetState(ctx.Context, characterID)
		if err != nil {
			h.logger.Warn("Activity points not read", zap.Int64("character_id", characterID), zap.Error(err))
		} else if points, ok := state["act"].(int64); ok {
			msg = fmt.Sprintf("Tổng điểm năng nổ hôm nay: %d", points)
		}
	}
	_ = ctx.Connection.SendCallback("a", msg)
}

func (h *Handler) tellCurrency(ctx *rtmp.RPCContext, characterID int64, currencyType int, format string) {
	msg := balanceUnavailable
	if h.charService != nil {
		char, err := h.charService.GetByID(ctx.Context, characterID)
		if err != nil {
			h.logger.Warn("Currency not read", zap.Int64("character_id", characterID), zap.Int("currency", currencyType), zap.Error(err))
		} else if total, ok := char.GetGameCurrencyTotal(currencyType); ok {
			msg = fmt.Sprintf(format, total)
		}
	}
	_ = ctx.Connection.SendCallback("a", msg)
}
