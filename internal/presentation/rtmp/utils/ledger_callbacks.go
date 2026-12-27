// Shared RTMP bag slot sync helpers for atomic item.Ledger changes and stage pending reward flushes.
package utils

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func SendLedgerBagUpdates(_ context.Context, conn *rtmp.Connection, itemSvc *appitem.Service, _ int64, changes appitem.LedgerChanges) {
	if conn == nil || itemSvc == nil {
		return
	}
	SendInventoryChanges(conn, changes.Stacks)
	for _, it := range changes.Added {
		if it == nil {
			continue
		}
		dto := itemSvc.BuildClientItemDTO(it)
		if dto == nil {
			continue
		}
		_ = conn.SendCallback("onAddCharactorSlot", dto)
	}
}

func SendStageFlushResult(ctx context.Context, conn *rtmp.Connection, itemSvc *appitem.Service, charID int64, res *stagerun.FlushResult, flushErr error, logger *zap.Logger, stage string) {
	if flushErr != nil && logger != nil {
		logger.Warn("stage pending reward flush error",
			zap.String("stage", stage),
			zap.Int64("char_id", charID),
			zap.Error(flushErr))
	}
	if res == nil {
		return
	}
	if res.GrantedCount > 0 {
		SendLedgerBagUpdates(ctx, conn, itemSvc, charID, res.Changes)
	}
	if res.BagFull && res.Notice != "" && conn != nil {
		_ = conn.SendCallback("onSystemMidMsg", res.Notice)
	}
}
