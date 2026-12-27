// Shared RTMP bag slot sync helper for atomic item.Ledger changes.
package utils

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
)

func SendLedgerBagUpdates(ctx context.Context, conn *rtmp.Connection, itemSvc *appitem.Service, charID int64, changes appitem.LedgerChanges) {
	if conn == nil || itemSvc == nil {
		return
	}
	for _, it := range changes.Added {
		if it == nil {
			continue
		}
		dto := itemSvc.BuildClientItemDTO(it)
		if dto == nil {
			continue
		}
		_ = conn.SendCallback("onAddItem", dto)
	}
	for _, ch := range changes.Stacks {
		if ch.Item == nil {
			continue
		}
		sid := float64(ch.Item.CalculateSID())
		if ch.Deleted || ch.Item.StackCount <= 0 {
			_ = conn.SendCallback("onDelCharactorSlot", float64(ch.Item.ID), sid)
			continue
		}
		_ = conn.SendCallback("onUpdateCharactorSlot", float64(ch.Item.ID), sid, ch.Item.StackCount)
	}
	if changes.TempBag {
		if items, err := itemSvc.GetAllItems(ctx, charID); err == nil {
			tempItems := make([]*domainitem.Item, 0)
			for _, it := range items {
				if it != nil && it.SlotType == domainitem.SlotTypeTempBag {
					tempItems = append(tempItems, it)
				}
			}
			dtos := itemSvc.BuildClientItemDTOList(tempItems)
			_ = conn.SendCallback("onUpdateTempBag", dtos)
		}
	}
}
