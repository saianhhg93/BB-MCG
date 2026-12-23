// Client callbacks for carried item stacks changed by an application service: removed stacks and new stack counts.
package utils

import (
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"
)

func SendInventoryChanges(conn *rtmp.Connection, changes []appitem.InventoryChange) {
	if conn == nil {
		return
	}
	for _, change := range changes {
		if change.Item == nil {
			continue
		}
		if change.Deleted || change.Item.StackCount <= 0 {
			_ = conn.SendCallback("onDelCharactorSlot", float64(change.Item.ID), float64(change.Item.CalculateSID()))
			continue
		}
		_ = conn.SendCallback("onUpChaSlotStackNum", float64(change.Item.ID), float64(change.Item.StackCount), float64(change.Item.CalculateSID()))
	}
}
