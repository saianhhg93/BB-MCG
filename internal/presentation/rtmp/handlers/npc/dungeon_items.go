// Bag helpers for dungeon NPCs: counting, granting one stack with rollback, and paying one item.
package npc

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

func (h *Handler) countBagItem(ctx context.Context, charID int64, templateID int) (int, error) {
	if h.itemService == nil {
		return 0, nil
	}
	items, err := h.itemService.GetInventory(ctx, charID)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == templateID && it.SlotType == domainitem.SlotTypeBag {
			total += it.StackCount
		}
	}
	return total, nil
}

func (h *Handler) giveLocked(ctx context.Context, charID int64, grant appitem.BagGrant) (*appitem.Ledger, error) {
	ledger := h.itemService.OpenLedger(charID)
	if err := ledger.Room(ctx, grant); err != nil {
		return nil, err
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		_ = ledger.Undo(ctx)
		return nil, err
	}
	return ledger, nil
}
