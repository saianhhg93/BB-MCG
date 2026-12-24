// Bag callbacks of a crafting ledger: used stacks, changed stacks, then the new slots.
package utils

import (
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
)

func SendLedger(conn *rtmp.Connection, ledger *appitem.Ledger, dto func(*domainitem.Item) map[string]interface{}) appitem.LedgerChanges {
	changes := ledger.Drain()
	if conn == nil {
		return changes
	}
	SendInventoryChanges(conn, changes.Stacks)
	for _, added := range changes.Added {
		_ = conn.SendCallback("onAddCharactorSlot", dto(added))
	}
	return changes
}
