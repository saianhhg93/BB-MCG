// Package memrepo holds in-memory repositories for service tests. They copy on read and write like the player cache
// does, are safe for -race tests, and FailNext makes the n-th next write fail to test rollbacks.
package memrepo

import (
	"context"
	"errors"
	"sort"
	"sync"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

var ErrStorage = errors.New("memrepo: storage failure")

type failer struct {
	countdown int
}

func (f *failer) FailNext(n int) {
	f.countdown = n
}

func (f *failer) check() error {
	if f.countdown <= 0 {
		return nil
	}
	f.countdown--
	if f.countdown == 0 {
		return ErrStorage
	}
	return nil
}

type Items struct {
	failer
	mu     sync.Mutex
	nextID int64
	rows   map[int64]*domainitem.Item
}

func NewItems(items ...*domainitem.Item) *Items {
	r := &Items{nextID: 100000, rows: map[int64]*domainitem.Item{}}
	for _, it := range items {
		r.rows[it.ID] = it.Clone()
	}
	return r
}

func (r *Items) Put(it *domainitem.Item) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[it.ID] = it.Clone()
}

func (r *Items) Get(id int64) *domainitem.Item {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rows[id].Clone()
}

func (r *Items) Total(templateID int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, it := range r.rows {
		if it.TemplateID == templateID {
			total += it.StackCount
		}
	}
	return total
}

func (r *Items) FillBag(charID int64, templateID, slots int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	used := map[int]bool{}
	for _, it := range r.rows {
		if it.CharacterID == charID && it.SlotType == domainitem.SlotTypeBag {
			used[it.SlotIndex] = true
		}
	}
	for slot := 0; slot < slots; slot++ {
		if used[slot] {
			continue
		}
		r.nextID++
		it := domainitem.NewItem(charID, templateID, domainitem.ItemTypeMaterial, domainitem.SlotTypeBag, slot)
		it.ID = r.nextID
		r.rows[it.ID] = it
	}
}

func (r *Items) list(keep func(*domainitem.Item) bool) []*domainitem.Item {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainitem.Item, 0, len(r.rows))
	for _, it := range r.rows {
		if keep(it) {
			out = append(out, it.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *Items) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if it := r.Get(id); it != nil {
		return it, nil
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (r *Items) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.list(func(it *domainitem.Item) bool { return it.CharacterID == charID }), nil
}

func (r *Items) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	return r.list(func(it *domainitem.Item) bool { return it.CharacterID == charID && it.SlotType == slotType }), nil
}

func (r *Items) FindBySlot(_ context.Context, charID int64, slotType domainitem.SlotType, slotIndex int) (*domainitem.Item, error) {
	found := r.list(func(it *domainitem.Item) bool {
		return it.CharacterID == charID && it.SlotType == slotType && it.SlotIndex == slotIndex
	})
	if len(found) == 0 {
		return nil, pkgerrors.ErrItemNotFound
	}
	return found[0], nil
}

func (r *Items) FindEquipped(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeEquipped)
}

func (r *Items) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	r.nextID++
	it.ID = r.nextID
	r.rows[it.ID] = it.Clone()
	return nil
}

func (r *Items) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	r.rows[it.ID] = it.Clone()
	return nil
}

func (r *Items) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	delete(r.rows, id)
	return nil
}

func (r *Items) DeleteByCharacterID(context.Context, int64) error { return nil }

func (r *Items) MoveItem(_ context.Context, id int64, slotType domainitem.SlotType, slotIndex int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[id].MoveTo(slotType, slotIndex)
	return nil
}

func (r *Items) UpdateStack(_ context.Context, id int64, stack int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	r.rows[id].StackCount = stack
	return nil
}

func (r *Items) FindFirstEmptySlot(ctx context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
	items, _ := r.FindByCharacterAndSlotType(ctx, charID, slotType)
	used := map[int]bool{}
	for _, it := range items {
		used[it.SlotIndex] = true
	}
	for slot := 0; slot < maxSlots; slot++ {
		if !used[slot] {
			return slot, nil
		}
	}
	return 0, pkgerrors.ErrInventoryFull
}

func (r *Items) CountBySlotType(ctx context.Context, charID int64, slotType domainitem.SlotType) (int, error) {
	items, err := r.FindByCharacterAndSlotType(ctx, charID, slotType)
	return len(items), err
}
