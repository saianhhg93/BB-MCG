// Ledger of one crafting step: every stack taken and every product given goes through it, so a failure half way gives
// the player everything back, and the handler knows exactly which bag slots to refresh. Take the inputs first and ask
// Room afterwards: a stack that was used up has already freed its slot.
package item

import (
	"context"
	"errors"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type BagGrant struct {
	TemplateID int
	ItemType   domainitem.ItemType
	Count      int
	IsBound    bool
	ColorCode  int
}

type LedgerChanges struct {
	Stacks  []InventoryChange
	Added   []*domainitem.Item
	TempBag bool
}

type ledgerEntry struct {
	before *domainitem.Item
	left   int
}

type Ledger struct {
	svc     *Service
	charID  int64
	spent   []*ledgerEntry
	given   []*ledgerEntry
	changes LedgerChanges
}

func (s *Service) OpenLedger(charID int64) *Ledger {
	return &Ledger{svc: s, charID: charID}
}

func (l *Ledger) Take(ctx context.Context, itemID int64, count int) error {
	if count <= 0 {
		return pkgerrors.ErrInvalidInput
	}
	it, err := l.svc.GetItemByID(ctx, l.charID, itemID)
	if err != nil {
		return err
	}
	if err := refuseGuarded(it); err != nil {
		return err
	}
	if it.StackCount < count {
		return pkgerrors.ErrInsufficientFunds
	}
	before := it.Clone()
	after := it.Clone()
	after.StackCount -= count
	if after.StackCount == 0 {
		err = l.svc.itemRepo.Delete(ctx, itemID)
	} else {
		err = l.svc.itemRepo.Update(ctx, after.Clone())
	}
	if err != nil {
		return err
	}
	if known := findEntry(l.spent, itemID); known != nil {
		known.left = after.StackCount
	} else {
		l.spent = append(l.spent, &ledgerEntry{before: before, left: after.StackCount})
	}
	l.noteStack(after)
	return nil
}

func (l *Ledger) UsedBound() bool {
	for _, entry := range l.spent {
		if entry.before.IsBound {
			return true
		}
	}
	return false
}

func (l *Ledger) Left(itemID int64) int {
	if entry := findEntry(l.spent, itemID); entry != nil {
		return entry.left
	}
	return 0
}

func (l *Ledger) Room(ctx context.Context, grants ...BagGrant) error {
	specs := make([]bagRewardSpec, 0, len(grants))
	for _, g := range grants {
		specs = append(specs, bagRewardSpec(g))
	}
	return l.svc.ensureBagCapacityForRewards(ctx, l.charID, specs)
}

func (l *Ledger) Give(ctx context.Context, grant BagGrant) (*domainitem.Item, error) {
	before, err := l.bag(ctx)
	if err != nil {
		return nil, err
	}
	known := make(map[int64]*domainitem.Item, len(before))
	for _, it := range before {
		known[it.ID] = it.Clone()
	}
	product, giveErr := l.svc.AddItemWithBindAndColor(ctx, l.charID, grant.TemplateID, grant.ItemType, grant.Count, grant.IsBound, grant.ColorCode)
	after, err := l.bag(ctx)
	if err != nil {
		return product, errors.Join(giveErr, err)
	}
	for _, it := range after {
		if it.TemplateID != grant.TemplateID {
			continue
		}
		old := known[it.ID]
		if old == nil {
			l.given = append(l.given, &ledgerEntry{before: it.Clone()})
			l.changes.Added = append(l.changes.Added, it.Clone())
		} else if old.StackCount != it.StackCount {
			l.given = append(l.given, &ledgerEntry{before: old, left: old.StackCount})
			l.noteStack(it.Clone())
		}
	}
	return product, giveErr
}

func (l *Ledger) GiveEquipment(ctx context.Context, grant BagGrant, quality int) error {
	grant.ColorCode = domainitem.QuestRewardEquipmentColorCodeFromQuality(quality)
	piece, err := l.Give(ctx, grant)
	if err != nil {
		return err
	}
	if piece, err = l.svc.UpdateQuestRewardEquipmentQuality(ctx, piece.ID, quality); err != nil {
		return err
	}
	l.noteStack(piece.Clone())
	return nil
}

func (l *Ledger) Undo(ctx context.Context) error {
	var failed error
	for i := len(l.given) - 1; i >= 0; i-- {
		entry := l.given[i]
		back := entry.before.Clone()
		back.StackCount = entry.left
		var err error
		if entry.left == 0 {
			err = l.svc.itemRepo.Delete(ctx, back.ID)
		} else {
			err = l.svc.itemRepo.Update(ctx, back.Clone())
		}
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("take back product %d: %w", back.ID, err))
			continue
		}
		l.noteStack(back)
	}
	for _, entry := range l.spent {
		back := entry.before.Clone()
		if entry.left > 0 {
			if err := l.svc.itemRepo.Update(ctx, back.Clone()); err != nil {
				failed = errors.Join(failed, fmt.Errorf("restore stack %d: %w", back.ID, err))
				continue
			}
			l.noteStack(back)
			continue
		}
		if err := l.svc.itemRepo.Create(ctx, back); err != nil {
			failed = errors.Join(failed, fmt.Errorf("restore item %d: %w", entry.before.ID, err))
			continue
		}
		if back.SlotType == domainitem.SlotTypeTempBag {
			l.changes.TempBag = true
			continue
		}
		l.changes.Added = append(l.changes.Added, back.Clone())
	}
	l.spent, l.given = nil, nil
	return failed
}

func (l *Ledger) Drain() LedgerChanges {
	changes := l.changes
	l.changes = LedgerChanges{}
	return changes
}

func (l *Ledger) bag(ctx context.Context) ([]*domainitem.Item, error) {
	return l.svc.itemRepo.FindByCharacterAndSlotType(ctx, l.charID, domainitem.SlotTypeBag)
}

func (l *Ledger) noteStack(it *domainitem.Item) {
	if it.SlotType == domainitem.SlotTypeTempBag {
		l.changes.TempBag = true
		return
	}
	change := InventoryChange{Item: it, Deleted: it.StackCount <= 0}
	for i := range l.changes.Added {
		if l.changes.Added[i].ID == it.ID {
			if change.Deleted {
				l.changes.Added = append(l.changes.Added[:i], l.changes.Added[i+1:]...)
				return
			}
			l.changes.Added[i] = it
			return
		}
	}
	for i := range l.changes.Stacks {
		if l.changes.Stacks[i].Item.ID == it.ID {
			l.changes.Stacks[i] = change
			return
		}
	}
	l.changes.Stacks = append(l.changes.Stacks, change)
}

func findEntry(entries []*ledgerEntry, itemID int64) *ledgerEntry {
	for _, entry := range entries {
		if entry.before.ID == itemID {
			return entry
		}
	}
	return nil
}
