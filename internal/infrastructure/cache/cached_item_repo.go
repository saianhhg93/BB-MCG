// CachedItemRepository wraps item.Repository with caching.
// Create writes to DB (needs ID), other writes update cache only.
// Delete tracks deleted IDs for batch persistence.
package cache

import (
	"context"
	"strings"

	"mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type CachedItemRepository struct {
	cache    *PlayerCache
	delegate item.Repository
}

func NewCachedItemRepository(cache *PlayerCache, delegate item.Repository) *CachedItemRepository {
	return &CachedItemRepository{cache: cache, delegate: delegate}
}

func (r *CachedItemRepository) FindByID(ctx context.Context, id int64) (*item.Item, error) {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		it, deleted := data.LookupItem(id)
		if it != nil {
			r.cache.mu.RUnlock()
			return it, nil
		}
		if deleted {
			r.cache.mu.RUnlock()
			return nil, pkgerrors.ErrItemNotFound
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.FindByID(ctx, id)
}

func (r *CachedItemRepository) FindByCharacterID(ctx context.Context, charID int64) ([]*item.Item, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		return data.GetItems(), nil
	}

	if r.cache.warmLoader != nil {
		itemMap, err := r.cache.warmLoader.GetItems(ctx, charID)
		if err == nil && itemMap != nil {
			items := make([]*item.Item, 0, len(itemMap))
			for _, it := range itemMap {
				items = append(items, it)
			}
			return items, nil
		}
	}

	return r.delegate.FindByCharacterID(ctx, charID)
}

func (r *CachedItemRepository) FindByCharacterAndSlotType(ctx context.Context, charID int64, slotType item.SlotType) ([]*item.Item, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		items := data.GetItems()
		var result []*item.Item
		for _, it := range items {
			if it.SlotType == slotType {
				result = append(result, it)
			}
		}
		return result, nil
	}

	if r.cache.warmLoader != nil {
		itemMap, err := r.cache.warmLoader.GetItems(ctx, charID)
		if err == nil && itemMap != nil {
			var result []*item.Item
			for _, it := range itemMap {
				if it.SlotType == slotType {
					result = append(result, it)
				}
			}
			return result, nil
		}
	}

	return r.delegate.FindByCharacterAndSlotType(ctx, charID, slotType)
}

func (r *CachedItemRepository) FindBySlot(ctx context.Context, charID int64, slotType item.SlotType, slotIndex int) (*item.Item, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		items := data.GetItems()
		for _, it := range items {
			if it.SlotType == slotType && it.SlotIndex == slotIndex {
				return it, nil
			}
		}
		return nil, pkgerrors.ErrItemNotFound
	}

	if r.cache.warmLoader != nil {
		itemMap, err := r.cache.warmLoader.GetItems(ctx, charID)
		if err == nil && itemMap != nil {
			for _, it := range itemMap {
				if it.SlotType == slotType && it.SlotIndex == slotIndex {
					return it, nil
				}
			}
			return nil, pkgerrors.ErrItemNotFound
		}
	}

	return r.delegate.FindBySlot(ctx, charID, slotType, slotIndex)
}

func (r *CachedItemRepository) FindEquipped(ctx context.Context, charID int64) ([]*item.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, charID, item.SlotTypeEquipped)
}

func (r *CachedItemRepository) Create(ctx context.Context, it *item.Item) error {
	err := r.delegate.Create(ctx, it)
	if err == nil {
		if data := r.cache.GetPlayer(it.CharacterID); data != nil {
			data.AddItemWithoutDirty(it)
		}
		return nil
	}

	if isUniqueViolation(err) {
		if saveErr := r.cache.SavePlayer(ctx, it.CharacterID); saveErr != nil {
			return err
		}

		if retryErr := r.delegate.Create(ctx, it); retryErr == nil {
			if data := r.cache.GetPlayer(it.CharacterID); data != nil {
				data.AddItemWithoutDirty(it)
			}
			return nil
		} else if !isUniqueViolation(retryErr) {
			return retryErr
		}

		for attempt := 0; attempt < 5; attempt++ {
			if it.SlotType == item.SlotTypeBag {
				newSlot, slotErr := r.FindFirstEmptySlot(ctx, it.CharacterID, item.SlotTypeBag, item.DefaultBagSlots)
				if slotErr != nil {
					return slotErr
				}
				it.SlotIndex = newSlot
			}

			if retryErr := r.delegate.Create(ctx, it); retryErr == nil {
				if data := r.cache.GetPlayer(it.CharacterID); data != nil {
					data.AddItemWithoutDirty(it)
				}
				return nil
			} else if !isUniqueViolation(retryErr) {
				return retryErr
			}
		}

		return err
	}

	return err
}

func isUniqueViolation(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "23505") || strings.Contains(msg, "duplicate key")
}

func shouldTrackWarmInventorySlot(slotType item.SlotType, slotIndex int) bool {
	capacity, tracked := warmSlotCapacity(slotType)
	if !tracked {
		return false
	}
	return slotIndex >= 0 && slotIndex < capacity
}

func (r *CachedItemRepository) Update(ctx context.Context, it *item.Item) error {
	if it == nil {
		return pkgerrors.ErrInvalidInput
	}
	r.cache.mu.RLock()
	if data, ok := r.cache.activeSessions[it.CharacterID]; ok {
		updated := data.UpdateItemIfAlive(it)
		r.cache.mu.RUnlock()
		if !updated {
			return pkgerrors.ErrItemNotFound
		}
		if r.cache.warmLoader != nil && shouldTrackWarmInventorySlot(it.SlotType, it.SlotIndex) {
			_ = r.cache.warmLoader.UpdateItem(ctx, it.CharacterID, it.ID, it.SlotType, it.SlotIndex)
		}
		return nil
	}
	for _, data := range r.cache.activeSessions {
		if data.HasItemTombstone(it.ID) {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrItemNotFound
		}
	}
	r.cache.mu.RUnlock()

	if err := r.delegate.Update(ctx, it); err != nil {
		return err
	}

	if r.cache.warmLoader != nil && shouldTrackWarmInventorySlot(it.SlotType, it.SlotIndex) {
		_ = r.cache.warmLoader.UpdateItem(ctx, it.CharacterID, it.ID, it.SlotType, it.SlotIndex)
	}
	return nil
}

func (r *CachedItemRepository) Delete(ctx context.Context, id int64) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		removed, alreadyDeleted := data.DeleteItemIfAlive(id)
		if alreadyDeleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrItemNotFound
		}
		if removed != nil {
			r.cache.mu.RUnlock()
			if r.cache.warmLoader != nil {
				_ = r.cache.warmLoader.UpdateItem(ctx, removed.CharacterID, 0, removed.SlotType, removed.SlotIndex)
			}
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.Delete(ctx, id)
}

func (r *CachedItemRepository) DeleteByCharacterID(ctx context.Context, charID int64) error {
	if r.cache.warmLoader != nil {
		_ = r.cache.warmLoader.DeleteFromRedis(ctx, charID)
	}
	return r.delegate.DeleteByCharacterID(ctx, charID)
}

func (r *CachedItemRepository) MoveItem(ctx context.Context, id int64, slotType item.SlotType, slotIndex int) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		moved, deleted := data.MoveItemIfAlive(id, slotType, slotIndex)
		if deleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrItemNotFound
		}
		if moved != nil {
			r.cache.mu.RUnlock()
			if r.cache.warmLoader != nil && shouldTrackWarmInventorySlot(slotType, slotIndex) {
				_ = r.cache.warmLoader.UpdateItem(ctx, moved.CharacterID, id, slotType, slotIndex)
			}
			return nil
		}
	}
	r.cache.mu.RUnlock()

	if err := r.delegate.MoveItem(ctx, id, slotType, slotIndex); err != nil {
		return err
	}

	if r.cache.warmLoader != nil && shouldTrackWarmInventorySlot(slotType, slotIndex) {
		if it, err := r.delegate.FindByID(ctx, id); err == nil && it != nil {
			_ = r.cache.warmLoader.UpdateItem(ctx, it.CharacterID, id, slotType, slotIndex)
		}
	}

	return nil
}

func (r *CachedItemRepository) UpdateStack(ctx context.Context, id int64, stackCount int) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		found, deleted := data.UpdateItemStackIfAlive(id, stackCount)
		if deleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrItemNotFound
		}
		if found {
			r.cache.mu.RUnlock()
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.UpdateStack(ctx, id, stackCount)
}

func (r *CachedItemRepository) FindFirstEmptySlot(ctx context.Context, charID int64, slotType item.SlotType, maxSlots int) (int, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		items := data.GetItems()
		occupied := make(map[int]bool)
		for _, it := range items {
			if it.SlotType == slotType {
				occupied[it.SlotIndex] = true
			}
		}
		for i := 0; i < maxSlots; i++ {
			if !occupied[i] {
				return i, nil
			}
		}
		return -1, pkgerrors.ErrInventoryFull
	}

	if r.cache.warmLoader != nil {
		itemMap, err := r.cache.warmLoader.GetItems(ctx, charID)
		if err == nil && itemMap != nil {
			occupied := make(map[int]bool)
			for _, it := range itemMap {
				if it.SlotType == slotType {
					occupied[it.SlotIndex] = true
				}
			}
			for i := 0; i < maxSlots; i++ {
				if !occupied[i] {
					return i, nil
				}
			}
			return -1, pkgerrors.ErrInventoryFull
		}
	}

	return r.delegate.FindFirstEmptySlot(ctx, charID, slotType, maxSlots)
}

func (r *CachedItemRepository) CountBySlotType(ctx context.Context, charID int64, slotType item.SlotType) (int, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		items := data.GetItems()
		count := 0
		for _, it := range items {
			if it.SlotType == slotType {
				count++
			}
		}
		return count, nil
	}

	if r.cache.warmLoader != nil {
		itemMap, err := r.cache.warmLoader.GetItems(ctx, charID)
		if err == nil && itemMap != nil {
			count := 0
			for _, it := range itemMap {
				if it.SlotType == slotType {
					count++
				}
			}
			return count, nil
		}
	}

	return r.delegate.CountBySlotType(ctx, charID, slotType)
}
