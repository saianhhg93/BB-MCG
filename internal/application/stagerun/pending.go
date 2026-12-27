// Pending reward queue and atomic ledger grant helpers shared across stage systems.
package stagerun

import (
	"context"
	"encoding/json"
	"errors"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

const PendingStateKey = "pending"

type RewardGrant struct {
	TemplateID int  `json:"tid"`
	Qty        int  `json:"qty"`
	IsBound    bool `json:"bind,omitempty"`
}

type PendingReward struct {
	ID    string        `json:"id"`
	Items []RewardGrant `json:"items"`
}

type FlushResult struct {
	GrantedCount int
	Remaining    int
	BagFull      bool
	Notice       string
	Changes      appitem.LedgerChanges
}

func ReadPending(st map[string]interface{}) []PendingReward {
	if st == nil {
		return nil
	}
	raw, exists := st[PendingStateKey]
	if !exists || raw == nil {
		return nil
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var out []PendingReward
	if err := json.Unmarshal(data, &out); err != nil {
		return nil
	}
	return out
}

func WritePending(st map[string]interface{}, list []PendingReward) {
	if len(list) == 0 {
		delete(st, PendingStateKey)
		return
	}
	st[PendingStateKey] = list
}

func QueuePending(st map[string]interface{}, pendingID string, items []RewardGrant) bool {
	if pendingID == "" || len(items) == 0 {
		return false
	}
	list := ReadPending(st)
	for _, entry := range list {
		if entry.ID == pendingID {
			return false
		}
	}
	list = append(list, PendingReward{ID: pendingID, Items: items})
	WritePending(st, list)
	return true
}

func toBagGrants(items []RewardGrant) []appitem.BagGrant {
	grants := make([]appitem.BagGrant, 0, len(items))
	for _, it := range items {
		if it.TemplateID <= 0 || it.Qty <= 0 {
			continue
		}
		grants = append(grants, appitem.BagGrant{
			TemplateID: it.TemplateID,
			ItemType:   domainitem.ItemTypeConsumable,
			Count:      it.Qty,
			IsBound:    it.IsBound,
		})
	}
	return grants
}

func mergeLedgerChanges(dst *appitem.LedgerChanges, src appitem.LedgerChanges) {
	for _, st := range src.Stacks {
		if st.Item == nil {
			continue
		}
		handled := false
		for i := range dst.Added {
			if dst.Added[i] != nil && dst.Added[i].ID == st.Item.ID {
				if st.Deleted || st.Item.StackCount <= 0 {
					dst.Added = append(dst.Added[:i], dst.Added[i+1:]...)
				} else {
					dst.Added[i] = st.Item.Clone()
				}
				handled = true
				break
			}
		}
		if handled {
			continue
		}
		for i := range dst.Stacks {
			if dst.Stacks[i].Item != nil && dst.Stacks[i].Item.ID == st.Item.ID {
				dst.Stacks[i] = appitem.InventoryChange{Item: st.Item.Clone(), Deleted: st.Deleted}
				handled = true
				break
			}
		}
		if !handled {
			dst.Stacks = append(dst.Stacks, appitem.InventoryChange{Item: st.Item.Clone(), Deleted: st.Deleted})
		}
	}
	for _, add := range src.Added {
		if add == nil {
			continue
		}
		replaced := false
		for i := range dst.Added {
			if dst.Added[i] != nil && dst.Added[i].ID == add.ID {
				dst.Added[i] = add.Clone()
				replaced = true
				break
			}
		}
		if !replaced {
			dst.Added = append(dst.Added, add.Clone())
		}
	}
	if src.TempBag {
		dst.TempBag = true
	}
}

func FlushPending(ctx context.Context, store *StateStore, itemSvc *appitem.Service, charID int64, featureKey string) (*FlushResult, error) {
	res := &FlushResult{}
	if store == nil || itemSvc == nil || charID <= 0 {
		return res, nil
	}
	err := store.WithLock(charID, func() error {
		st, loadErr := store.Load(ctx, charID, featureKey)
		if loadErr != nil {
			return loadErr
		}
		queue := ReadPending(st)
		if len(queue) == 0 {
			return nil
		}
		var kept []PendingReward
		for idx, bundle := range queue {
			grants := toBagGrants(bundle.Items)
			if len(grants) == 0 {
				continue
			}
			ledger := itemSvc.OpenLedger(charID)
			if roomErr := ledger.Room(ctx, grants...); roomErr != nil {
				if errors.Is(roomErr, pkgerrors.ErrInventoryFull) {
					kept = append(kept, queue[idx:]...)
					res.BagFull = true
					res.Notice = PendingBagFullNotice
					break
				}
				return roomErr
			}
			var giveErr error
			for _, g := range grants {
				if _, err := ledger.Give(ctx, g); err != nil {
					giveErr = err
					break
				}
			}
			if giveErr != nil {
				_ = ledger.Undo(ctx)
				if errors.Is(giveErr, pkgerrors.ErrInventoryFull) {
					kept = append(kept, queue[idx:]...)
					res.BagFull = true
					res.Notice = PendingBagFullNotice
					break
				}
				return giveErr
			}
			remaining := make([]PendingReward, 0, len(kept)+len(queue)-idx-1)
			remaining = append(remaining, kept...)
			remaining = append(remaining, queue[idx+1:]...)
			WritePending(st, remaining)
			if saveErr := store.Save(ctx, charID, featureKey, st); saveErr != nil {
				_ = ledger.Undo(ctx)
				return saveErr
			}
			mergeLedgerChanges(&res.Changes, ledger.Drain())
			res.GrantedCount++
		}
		res.Remaining = len(kept)
		return nil
	})
	return res, err
}

func GrantAtomic(ctx context.Context, itemSvc *appitem.Service, charID int64, items []RewardGrant, commit func() error) (appitem.LedgerChanges, error) {
	if itemSvc == nil {
		return appitem.LedgerChanges{}, errors.New("item service is nil")
	}
	grants := toBagGrants(items)
	ledger := itemSvc.OpenLedger(charID)
	if len(grants) > 0 {
		if err := ledger.Room(ctx, grants...); err != nil {
			return appitem.LedgerChanges{}, err
		}
		for _, g := range grants {
			if _, err := ledger.Give(ctx, g); err != nil {
				_ = ledger.Undo(ctx)
				return appitem.LedgerChanges{}, err
			}
		}
	}
	if commit != nil {
		if err := commit(); err != nil {
			_ = ledger.Undo(ctx)
			return appitem.LedgerChanges{}, err
		}
	}
	return ledger.Drain(), nil
}
