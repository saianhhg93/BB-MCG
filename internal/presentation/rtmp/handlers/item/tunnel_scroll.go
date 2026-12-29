// Mat Dao teleport scrolls (128: 60m, 2137: 240m): solo entry at any hour without gold fee or daily quota,
// consuming the exact clicked bag slot via Ledger and rolling back if session creation fails.
package item

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const msgMatDaoScrollInGroup = "Không thể dùng Sách Dịch Chuyển Mật Đạo khi đang ở trong nhóm."

type TunnelScrollRunner interface {
	HasActiveRun(charID int64) bool
	EnterMatDaoByScroll(ctx *rtmp.RPCContext, charID int64, duration time.Duration) error
}

func (h *Handler) SetTunnelScrollRunner(runner TunnelScrollRunner) {
	h.tunnelScrollRunner = runner
}

func tunnelScrollDuration(templateID int) (time.Duration, bool) {
	switch templateID {
	case dungeonrun.MatDaoScroll1HItemID:
		return dungeonrun.MatDaoDuration, true
	case dungeonrun.MatDaoScroll4HItemID:
		return dungeonrun.MatDaoScroll4HDur, true
	default:
		return 0, false
	}
}

func (h *Handler) useTunnelScroll(ctx *rtmp.RPCContext, characterID int64, char *character.Character, it *domainitem.Item) (interface{}, bool) {
	duration, ok := tunnelScrollDuration(it.TemplateID)
	if !ok {
		return nil, false
	}
	refused := map[string]interface{}{"success": false}
	if it.SlotType != domainitem.SlotTypeBag || it.StackCount <= 0 {
		return refused, true
	}
	if h.tunnelScrollRunner == nil {
		h.notify(ctx, "Hệ thống phiên phó bản chưa sẵn sàng.")
		return refused, true
	}
	if ctx.Connection != nil && ctx.Connection.IsInBattle() {
		h.notify(ctx, "Đang trong trận đấu, không thể dùng Sách Dịch Chuyển Mật Đạo.")
		return refused, true
	}
	if char == nil || char.Level < dungeonrun.MatDaoScrollMinLevel {
		h.notify(ctx, "Cấp độ không đủ!")
		return refused, true
	}
	if h.groupService != nil {
		g, err := h.groupService.GetGroupByMember(ctx.Context, characterID)
		if err != nil {
			h.notify(ctx, "Không thể kiểm tra trạng thái nhóm.")
			return refused, true
		}
		if g != nil {
			h.notify(ctx, msgMatDaoScrollInGroup)
			return refused, true
		}
	}
	if h.tunnelScrollRunner.HasActiveRun(characterID) || (ctx.Connection != nil && ctx.Connection.GetInstanceRunID() > 0) {
		h.notify(ctx, "Bạn đang ở trong một phiên phó bản, không thể dùng Sách Dịch Chuyển Mật Đạo.")
		return refused, true
	}

	ledger := h.itemService.OpenLedger(characterID)
	if err := ledger.Take(ctx.Context, it.ID, 1); err != nil {
		h.logger.Warn("Mat Dao scroll take failed", zap.Int64("char_id", characterID), zap.Int64("item_id", it.ID), zap.Error(err))
		h.notify(ctx, "Không thể sử dụng Sách Dịch Chuyển Mật Đạo, vui lòng thử lại.")
		return refused, true
	}

	if err := h.tunnelScrollRunner.EnterMatDaoByScroll(ctx, characterID, duration); err != nil {
		if undoErr := ledger.Undo(ctx.Context); undoErr != nil {
			h.logger.Error("Mat Dao scroll rollback failed", zap.Int64("char_id", characterID), zap.Int64("item_id", it.ID), zap.Error(undoErr))
		}
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, characterID, ledger.Drain())
		h.logger.Warn("Mat Dao scroll entry failed", zap.Int64("char_id", characterID), zap.Int("template_id", it.TemplateID), zap.Error(err))
		h.notify(ctx, "Không thể vào Mật Đạo, sách đã được hoàn lại.")
		return refused, true
	}

	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, characterID, ledger.Drain())
	if h.eventBus != nil {
		h.eventBus.EmitItemUsed(ctx.Context, characterID, int64(it.TemplateID), 1)
	}
	return map[string]interface{}{"success": true, "itemId": it.ID, "effects": []interface{}{}}, true
}
