// CachedPetRepository wraps pet.Repository with caching.
// Save writes to DB for new pets (needs ID), updates cache for existing.
// Delete tracks deleted IDs for batch persistence.
package cache

import (
	"context"

	"mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

type CachedPetRepository struct {
	cache    *PlayerCache
	delegate pet.Repository
}

func NewCachedPetRepository(cache *PlayerCache, delegate pet.Repository) *CachedPetRepository {
	return &CachedPetRepository{cache: cache, delegate: delegate}
}

func (r *CachedPetRepository) Save(ctx context.Context, p *pet.Pet) error {
	if p == nil {
		return pkgerrors.ErrInvalidInput
	}
	if p.ID == 0 {
		if err := r.delegate.Save(ctx, p); err != nil {
			return err
		}
		if data := r.cache.GetPlayer(p.CharacterID); data != nil {
			data.AddPetWithoutDirty(p)
		}
		r.upsertColdPet(ctx, p)
		return nil
	}
	r.cache.mu.RLock()
	if data, ok := r.cache.activeSessions[p.CharacterID]; ok {
		updated := data.UpdatePetIfAlive(p)
		r.cache.mu.RUnlock()
		if !updated {
			return pkgerrors.ErrNotFound
		}
		r.upsertColdPet(ctx, p)
		return nil
	}
	for _, data := range r.cache.activeSessions {
		if data.HasPetTombstone(p.ID) {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()
	if err := r.delegate.Save(ctx, p); err != nil {
		return err
	}
	r.upsertColdPet(ctx, p)
	return nil
}

func (r *CachedPetRepository) FindByID(ctx context.Context, id int64) (*pet.Pet, error) {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		p, deleted := data.LookupPet(id)
		if p != nil {
			r.cache.mu.RUnlock()
			return p, nil
		}
		if deleted {
			r.cache.mu.RUnlock()
			return nil, pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.FindByID(ctx, id)
}

func (r *CachedPetRepository) FindByCharacterID(ctx context.Context, characterID int64) ([]*pet.Pet, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		return data.GetPets(), nil
	}

	if r.cache.coldLoader != nil {
		petMap, err := r.cache.coldLoader.GetPets(ctx, characterID)
		if err == nil && petMap != nil {
			result := make([]*pet.Pet, 0, len(petMap))
			for _, p := range petMap {
				result = append(result, p)
			}
			return result, nil
		}
	}
	return r.delegate.FindByCharacterID(ctx, characterID)
}

func (r *CachedPetRepository) FindFollowingPet(ctx context.Context, characterID int64) (*pet.Pet, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		pets := data.GetPets()
		for _, p := range pets {
			if p.IsFollowing {
				return p, nil
			}
		}
		return nil, nil
	}

	if r.cache.coldLoader != nil {
		petMap, err := r.cache.coldLoader.GetPets(ctx, characterID)
		if err == nil && petMap != nil {
			for _, p := range petMap {
				if p.IsFollowing {
					return p, nil
				}
			}
			return nil, nil
		}
	}
	return r.delegate.FindFollowingPet(ctx, characterID)
}

func (r *CachedPetRepository) Delete(ctx context.Context, id int64) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		removed, alreadyDeleted := data.DeletePetIfAlive(id)
		if alreadyDeleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
		if removed != nil {
			r.cache.mu.RUnlock()
			r.deleteColdPet(ctx, removed.CharacterID, id)
			return nil
		}
	}
	r.cache.mu.RUnlock()

	stored, _ := r.delegate.FindByID(ctx, id)
	if err := r.delegate.Delete(ctx, id); err != nil {
		return err
	}
	if stored != nil {
		r.deleteColdPet(ctx, stored.CharacterID, id)
	}
	return nil
}

func (r *CachedPetRepository) Count(ctx context.Context, characterID int64) (int, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		return len(data.GetPets()), nil
	}

	if r.cache.coldLoader != nil {
		petMap, err := r.cache.coldLoader.GetPets(ctx, characterID)
		if err == nil && petMap != nil {
			return len(petMap), nil
		}
	}
	return r.delegate.Count(ctx, characterID)
}

func (r *CachedPetRepository) UpdateFollowState(ctx context.Context, petID int64, isFollowing bool) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		updated, deleted := data.UpdatePetFollowIfAlive(petID, isFollowing)
		if deleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
		if updated != nil {
			r.cache.mu.RUnlock()
			r.upsertColdPet(ctx, updated)
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.UpdateFollowState(ctx, petID, isFollowing)
}

func (r *CachedPetRepository) ClearFollowing(ctx context.Context, characterID int64) error {
	if data := r.cache.GetPlayer(characterID); data != nil {
		data.ClearFollowingPets()

		if r.cache.coldLoader != nil {
			petMap, _ := r.cache.coldLoader.GetPets(ctx, characterID)
			if petMap != nil {
				for _, p := range petMap {
					if p != nil && p.IsFollowing {
						p.IsFollowing = false
					}
				}
				_ = r.cache.coldLoader.SavePets(ctx, characterID, petMap)
			}
		}

		return nil
	}

	if err := r.delegate.ClearFollowing(ctx, characterID); err != nil {
		return err
	}

	if r.cache.coldLoader != nil {
		petMap, err := r.cache.coldLoader.GetPets(ctx, characterID)
		if err == nil && petMap != nil {
			for _, p := range petMap {
				if p != nil && p.IsFollowing {
					p.IsFollowing = false
				}
			}
			_ = r.cache.coldLoader.SavePets(ctx, characterID, petMap)
		}
	}
	return nil
}

func (r *CachedPetRepository) upsertColdPet(ctx context.Context, p *pet.Pet) {
	if r.cache.coldLoader == nil || r.cache.coldLoader.redisClient == nil || p == nil {
		return
	}

	petMap, err := r.cache.coldLoader.GetPets(ctx, p.CharacterID)
	if err != nil || petMap == nil {
		return
	}

	petMap[p.ID] = p.Clone()
	_ = r.cache.coldLoader.SavePets(ctx, p.CharacterID, petMap)
}

func (r *CachedPetRepository) deleteColdPet(ctx context.Context, characterID int64, petID int64) {
	if r.cache.coldLoader == nil || r.cache.coldLoader.redisClient == nil || characterID == 0 {
		return
	}

	petMap, err := r.cache.coldLoader.GetPets(ctx, characterID)
	if err != nil || petMap == nil {
		return
	}

	delete(petMap, petID)
	_ = r.cache.coldLoader.SavePets(ctx, characterID, petMap)
}

type petOwnerTransferer interface {
	TransferOwner(ctx context.Context, petID, fromCharID, toCharID int64) (bool, error)
}

func (r *CachedPetRepository) TransferOwner(ctx context.Context, petID, fromCharID, toCharID int64) (bool, error) {
	transferer, ok := r.delegate.(petOwnerTransferer)
	if !ok {
		return false, nil
	}
	var snapshot *pet.Pet
	r.cache.mu.RLock()
	if fromData, online := r.cache.activeSessions[fromCharID]; online {
		pt, deleted := fromData.LookupPet(petID)
		r.cache.mu.RUnlock()
		if deleted || pt == nil {
			return false, nil
		}
		snapshot = pt
	} else {
		for _, data := range r.cache.activeSessions {
			if data.HasPetTombstone(petID) {
				r.cache.mu.RUnlock()
				return false, nil
			}
		}
		r.cache.mu.RUnlock()
	}
	if snapshot == nil {
		snapshot, _ = r.FindByID(ctx, petID)
	}
	moved, err := transferer.TransferOwner(ctx, petID, fromCharID, toCharID)
	if err != nil || !moved {
		return moved, err
	}
	if fromData := r.cache.GetPlayer(fromCharID); fromData != nil {
		fromData.RemovePetWithoutDelete(petID)
	}
	r.deleteColdPet(ctx, fromCharID, petID)
	if snapshot != nil {
		transferred := snapshot.Clone()
		transferred.CharacterID = toCharID
		transferred.IsFollowing = false
		transferred.IsMounting = false
		if toData := r.cache.GetPlayer(toCharID); toData != nil {
			toData.AddPetWithoutDirty(transferred)
		}
		r.upsertColdPet(ctx, transferred)
	}
	return true, nil
}
