// Desert Treasure Floor 4 chests (NPC 195, 196, 197, 201, 202): grant item 295 for quest 1462 or unlock gate 1425 (Q1).
package npc

import (
	"context"
	"errors"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) tryHandleDesertTreasureChestClick(ctx *rtmp.RPCContext, characterID int64, npcID int) (bool, error) {
	if !dungeonrun.IsDesertTreasureChestNPC(npcID) {
		return false, nil
	}
	curMap := h.currentMap(ctx, characterID)
	if curMap != dungeonrun.DesertTreasureChestMapID {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Bạn phải ở tầng 4 Kho Báu Đại Mạc mới có thể mở rương này.")
		return true, nil
	}
	if h.dungeonRuns == nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Hệ thống phiên phó bản chưa sẵn sàng.")
		return true, nil
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(characterID)
	if !ok || run == nil || run.Dungeon != dungeonrun.DesertTreasureKey {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Bạn không thuộc phiên Kho Báu Đại Mạc hợp lệ.")
		return true, nil
	}

	doing1462 := false
	if h.questService != nil {
		if qp, qErr := h.questService.GetQuestProgress(ctx.Context, characterID, dungeonrun.DesertTreasureChestQuestID); qErr == nil && qp != nil && qp.Status == 0 {
			doing1462 = true
		}
	}

	if doing1462 {
		if h.itemService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Hệ thống túi đồ chưa sẵn sàng.")
			return true, nil
		}
		unlock := h.itemService.LockCharacter(characterID)
		hasShard, err := h.hasBagTicket(ctx.Context, characterID, dungeonrun.DesertTreasureChestItemID)
		if err != nil {
			unlock()
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể kiểm tra túi đồ.")
			return true, nil
		}
		if hasShard {
			unlock()
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Rương trống rỗng (bạn đã có Mảnh Vỡ Chìa Khóa).")
			return true, nil
		}
		grant := appitem.BagGrant{
			TemplateID: dungeonrun.DesertTreasureChestItemID,
			ItemType:   domainitem.ItemTypeQuest,
			Count:      1,
			IsBound:    true,
		}
		ledger := h.itemService.OpenLedger(characterID)
		if roomErr := ledger.Room(ctx.Context, grant); roomErr != nil {
			unlock()
			if errors.Is(roomErr, pkgerrors.ErrInventoryFull) {
				_ = ctx.Connection.SendCallback("onSystemMidMsg", "Túi đồ đã đầy, không thể nhận Mảnh Vỡ Chìa Khóa.")
				return true, nil
			}
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể thêm vật phẩm vào túi đồ.")
			return true, nil
		}
		if _, giveErr := ledger.Give(ctx.Context, grant); giveErr != nil {
			_ = ledger.Undo(ctx.Context)
			unlock()
			if errors.Is(giveErr, pkgerrors.ErrInventoryFull) {
				_ = ctx.Connection.SendCallback("onSystemMidMsg", "Túi đồ đã đầy, không thể nhận Mảnh Vỡ Chìa Khóa.")
				return true, nil
			}
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể thêm vật phẩm vào túi đồ.")
			return true, nil
		}
		changes := ledger.Drain()
		unlock()

		if recErr := h.dungeonRuns.RecordChestOpened(ctx.Context, run.ID, characterID, false); recErr != nil {
			h.logger.Warn("record desert treasure chest opened failed", zap.Error(recErr))
		}
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, characterID, changes)
		if h.questNotify != nil {
			h.questNotify.PushCollectQuestNpcStates(ctx, characterID)
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Nhận được [Mảnh Vỡ Chìa Khóa] x1.")
		return true, nil
	}

	lookup := func(c context.Context, leaderID int64) ([]int, error) {
		if h.questService == nil {
			return nil, dungeonrun.ErrRunNotFound
		}
		return h.questService.GetCompletedQuestIDs(c, leaderID)
	}
	inQ1, err := h.dungeonRuns.IsGateInQ1State(ctx.Context, run.ID, 1425, lookup)
	if err == nil && inQ1 {
		if recErr := h.dungeonRuns.RecordChestOpened(ctx.Context, run.ID, characterID, true); recErr != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể lưu trạng thái mở rương, vui lòng thử lại.")
			return true, nil
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cơ quan Bảo Rương đã kích hoạt, lối vào tầng 5 đã mở!")
		return true, nil
	}

	_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Rương trống rỗng.")
	return true, nil
}
