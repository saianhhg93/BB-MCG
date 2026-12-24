// Wish Tree NPC 387 menu handler for Flash fallback and H5 LottoPanel dispatch.
package npc

import (
	"fmt"
	"strconv"
	"strings"

	applotto "mcgame-server/internal/application/lotto"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) handleWishTreeNPCClick(ctx *rtmp.RPCContext, npcID int) {
	if ctx.Connection != nil && ctx.Connection.IsWebSocket() {
		if err := ctx.Connection.SendCallback("showLottoPanel"); err != nil {
			h.logger.Error("Failed to send showLottoPanel callback", zap.Error(err))
		}
		return
	}

	npcName := "Cây Ước Nguyện"
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
			npcName = npc.Name
		}
	}

	content := "Cây hoa hồng này đã lớn, đang nở hoa. Hãy chọn loại ước nguyện (phần thưởng sẽ lưu trong Túi ước nguyện):"
	options := []map[string]interface{}{
		{"label": "Thành tâm ước nguyện (Miễn phí - 5 lượt/ngày)", "func": "lotto_wish_0_1"},
		{"label": "Thắp nến ước nguyện x1 (20 Vàng)", "func": "lotto_wish_1_1"},
		{"label": "Thắp nến ước nguyện x10 (160 Vàng)", "func": "lotto_wish_1_10"},
		{"label": "Gấp hạc giấy ước nguyện x1 (100 Vàng)", "func": "lotto_wish_2_1"},
		{"label": "Ước nguyện trước sao băng x1 (200 Vàng)", "func": "lotto_wish_3_1"},
		{"label": "Mở Túi ước nguyện (Nhận thưởng)", "func": "lotto_open_bag"},
	}

	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
		h.logger.Error("Failed to send Wish Tree onList callback", zap.Error(err))
	}
}

func (h *Handler) handleWishTreeScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	if funcID == "lotto_open_bag" {
		if err := ctx.Connection.SendCallback("showLottoPanel"); err != nil {
			h.logger.Error("Failed to open lotto bag", zap.Error(err))
		}
		return true, nil
	}
	if !strings.HasPrefix(funcID, "lotto_wish_") {
		return false, nil
	}
	if h.lottoService == nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", 387, "Tính năng Cây Ước Nguyện tạm thời không khả dụng.")
		return true, nil
	}

	parts := strings.Split(strings.TrimPrefix(funcID, "lotto_wish_"), "_")
	if len(parts) != 2 {
		return true, nil
	}
	drawType, err1 := strconv.Atoi(parts[0])
	num, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return true, nil
	}

	res, err := h.lottoService.DrawWithResult(ctx.Context, characterID, drawType, num)
	if err != nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", 387, err.Error())
		return true, nil
	}

	_ = ctx.Connection.SendCallback("updateLottoBag", res.Bag)
	if res.GoldUpdated {
		_ = ctx.Connection.SendCallback("upp", map[string]interface{}{"gold": float64(res.RemainingGold)})
	}
	msg := fmt.Sprintf("Ước nguyện thành công! Đã nhận %d phần thưởng trong Túi ước nguyện.", len(res.Drawn))
	if res.UsedFree {
		msg = fmt.Sprintf("Ước nguyện miễn phí thành công (%d/5 hôm nay)! Đã nhận %d phần thưởng trong Túi ước nguyện.", res.FreeUsed, len(res.Drawn))
	}
	for _, notice := range applotto.BlueMsgPayloads(res.Drawn) {
		_ = ctx.Connection.SendCallback("lottoBlueMsg", notice)
	}
	_ = ctx.Connection.SendCallback("onBlueMsg", msg)
	_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", msg)
	return true, nil
}
