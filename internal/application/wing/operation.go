// One wing operation: the materials and silver it spends and the client updates that follow from it. Everything
// spent is recorded, so a storage error gives it all back instead of losing the player's items.
package wing

import (
	"context"
	"errors"
	"fmt"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type Outcome struct {
	Response    map[string]interface{}
	Char        *domainchar.Character
	Wing        *domainitem.Item
	Stacks      []appitem.InventoryChange
	Added       []*domainitem.Item
	TempBag     bool
	PetFeathers bool
	LookCode    int64
	Notice      string
}

type spentStack struct {
	before *domainitem.Item
	after  *domainitem.Item
}

type operation struct {
	svc      *Service
	charID   int64
	spent    []*spentStack
	char     *domainchar.Character
	paid     int64
	paidBind int64
	granted  []appitem.InventoryChange
	added    []*domainitem.Item
}

func (s *Service) begin(charID int64) *operation {
	return &operation{svc: s, charID: charID}
}

func rejected(response map[string]interface{}, notice string) (*Outcome, error) {
	return &Outcome{Response: response, Notice: notice}, nil
}

func (o *operation) take(ctx context.Context, it *domainitem.Item, count int) error {
	if count <= 0 {
		return nil
	}
	if it == nil {
		return pkgerrors.ErrItemNotFound
	}
	if it.Guarded() {
		return pkgerrors.ErrItemGuarded
	}
	record := o.record(it.ID)
	if record == nil {
		record = &spentStack{before: cloneWing(it), after: cloneWing(it)}
	}
	if record.after.StackCount < count {
		return pkgerrors.ErrInsufficientFunds
	}
	next := cloneWing(record.after)
	next.StackCount -= count
	var err error
	if next.StackCount == 0 {
		err = o.svc.itemRepo.Delete(ctx, next.ID)
	} else {
		err = o.svc.itemRepo.Update(ctx, cloneWing(next))
	}
	if err != nil {
		return err
	}
	record.after = next
	if o.record(it.ID) == nil {
		o.spent = append(o.spent, record)
	}
	return nil
}

func (o *operation) takeTemplate(ctx context.Context, tid, count int, preferID int64) error {
	if o.svc.itemRepo == nil {
		return pkgerrors.ErrSystemError
	}
	items, err := o.svc.itemRepo.FindByCharacterAndSlotType(ctx, o.charID, domainitem.SlotTypeBag)
	if err != nil {
		return err
	}
	pool := make([]*domainitem.Item, 0, len(items))
	total := 0
	for _, it := range items {
		if it == nil || it.TemplateID != tid || it.StackCount <= 0 {
			continue
		}
		total += it.StackCount
		if it.ID == preferID {
			pool = append([]*domainitem.Item{it}, pool...)
		} else {
			pool = append(pool, it)
		}
	}
	if total < count {
		return pkgerrors.ErrInsufficientFunds
	}
	for _, it := range pool {
		if count <= 0 {
			break
		}
		part := min(count, it.StackCount)
		if err := o.take(ctx, it, part); err != nil {
			return err
		}
		count -= part
	}
	return nil
}

func (o *operation) record(itemID int64) *spentStack {
	for _, record := range o.spent {
		if record.before.ID == itemID {
			return record
		}
	}
	return nil
}

func (o *operation) left(itemID int64) int {
	if record := o.record(itemID); record != nil {
		return record.after.StackCount
	}
	return 0
}

func (o *operation) materialRef(preferID int64) (int64, int) {
	if o.record(preferID) == nil && len(o.spent) > 0 {
		preferID = o.spent[0].before.ID
	}
	return preferID, o.left(preferID)
}

func (o *operation) usedBound() bool {
	for _, record := range o.spent {
		if record.before.IsBound {
			return true
		}
	}
	return false
}

func (o *operation) pay(ctx context.Context, cost int64) error {
	if o.svc.charRepo == nil {
		return pkgerrors.ErrSystemError
	}
	char, err := o.svc.charRepo.FindByID(ctx, o.charID)
	if err != nil || char == nil {
		return pkgerrors.ErrNotFound
	}
	money, bind := char.Money, char.MoneyBind
	if err := deductSilverAuto(char, cost); err != nil {
		return err
	}
	if err := o.svc.charRepo.Update(ctx, char); err != nil {
		return err
	}
	o.char, o.paid, o.paidBind = char, money-char.Money, bind-char.MoneyBind
	return nil
}

func (o *operation) hasRoom(ctx context.Context, tid, count int, bound, freesSlot bool) bool {
	if o.svc.itemService.EnsureBagRoom(ctx, o.charID, tid, domainitem.ItemTypeMaterial, count, bound) == nil {
		return true
	}
	tpl := o.svc.gameData.GetItem(tid)
	return freesSlot && tpl != nil && count <= max(int(tpl.StackMax), 1)
}

func (o *operation) grant(ctx context.Context, tid, count int, bound bool) error {
	before := make(map[int64]int)
	items, err := o.svc.itemRepo.FindByCharacterAndSlotType(ctx, o.charID, domainitem.SlotTypeBag)
	if err != nil {
		return err
	}
	for _, it := range items {
		before[it.ID] = it.StackCount
	}
	if _, err := o.svc.itemService.AddItemWithBind(ctx, o.charID, tid, domainitem.ItemTypeMaterial, count, bound); err != nil {
		return err
	}
	if items, err = o.svc.itemRepo.FindByCharacterAndSlotType(ctx, o.charID, domainitem.SlotTypeBag); err != nil {
		return nil
	}
	for _, it := range items {
		if it.TemplateID != tid {
			continue
		}
		stack, known := before[it.ID]
		if !known {
			o.added = append(o.added, it)
		} else if stack != it.StackCount {
			o.granted = append(o.granted, appitem.InventoryChange{Item: it})
		}
	}
	return nil
}

func (o *operation) finish(response map[string]interface{}, wing *domainitem.Item) *Outcome {
	outcome := &Outcome{Response: response, Char: o.char, Wing: wing, Added: o.added}
	for _, record := range o.spent {
		if record.before.SlotType == domainitem.SlotTypeTempBag {
			outcome.TempBag = true
			continue
		}
		outcome.Stacks = append(outcome.Stacks, appitem.InventoryChange{Item: record.after, Deleted: record.after.StackCount == 0})
	}
	outcome.Stacks = append(outcome.Stacks, o.granted...)
	return outcome
}

func (o *operation) undo(ctx context.Context, response map[string]interface{}, cause error) (*Outcome, error) {
	outcome := &Outcome{Response: response}
	for _, record := range o.spent {
		back := cloneWing(record.before)
		if record.after.StackCount > 0 {
			if err := o.svc.itemRepo.Update(ctx, back); err != nil {
				cause = errors.Join(cause, fmt.Errorf("restore stack %d: %w", back.ID, err))
			}
			continue
		}
		if err := o.svc.itemRepo.Create(ctx, back); err != nil {
			cause = errors.Join(cause, fmt.Errorf("restore item %d: %w", record.before.ID, err))
			continue
		}
		if back.SlotType == domainitem.SlotTypeTempBag {
			outcome.TempBag = true
			continue
		}
		outcome.Stacks = append(outcome.Stacks, appitem.InventoryChange{Item: record.after, Deleted: true})
		outcome.Added = append(outcome.Added, back)
	}
	if o.paid > 0 || o.paidBind > 0 {
		char, err := o.svc.charRepo.FindByID(ctx, o.charID)
		if err == nil && char != nil {
			char.Money += o.paid
			char.MoneyBind += o.paidBind
			err = o.svc.charRepo.Update(ctx, char)
			outcome.Char = char
		}
		if err != nil {
			cause = errors.Join(cause, fmt.Errorf("refund silver: %w", err))
		}
	}
	return outcome, cause
}
