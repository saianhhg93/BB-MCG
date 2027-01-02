// CachedSkillRepository wraps skill.Repository with session-authoritative reads when online.
package cache

import (
	"context"

	"mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"
)

type CachedSkillRepository struct {
	cache    *PlayerCache
	delegate skill.Repository
}

func NewCachedSkillRepository(cache *PlayerCache, delegate skill.Repository) *CachedSkillRepository {
	return &CachedSkillRepository{cache: cache, delegate: delegate}
}

func (r *CachedSkillRepository) FindByID(ctx context.Context, id int64) (*skill.CharacterSkill, error) {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		sk, deleted := data.LookupSkill(id)
		if sk != nil {
			r.cache.mu.RUnlock()
			return sk, nil
		}
		if deleted {
			r.cache.mu.RUnlock()
			return nil, pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.FindByID(ctx, id)
}

func (r *CachedSkillRepository) FindByCharacterID(ctx context.Context, charID int64) ([]*skill.CharacterSkill, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		return data.GetSkills(), nil
	}

	if r.cache.coldLoader != nil {
		skillMap, err := r.cache.coldLoader.GetSkills(ctx, charID)
		if err == nil && len(skillMap) > 0 {
			return skillSliceFromMap(skillMap), nil
		}
	}

	return r.delegate.FindByCharacterID(ctx, charID)
}

func (r *CachedSkillRepository) FindByCharacterAndSkill(ctx context.Context, charID int64, skillID int) (*skill.CharacterSkill, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		for _, sk := range data.GetSkills() {
			if sk.SkillID == skillID {
				return sk, nil
			}
		}
		return nil, pkgerrors.ErrNotFound
	}

	if r.cache.coldLoader != nil {
		skillMap, err := r.cache.coldLoader.GetSkills(ctx, charID)
		if err == nil {
			for _, sk := range skillMap {
				if sk.SkillID == skillID {
					return sk, nil
				}
			}
		}
	}

	return r.delegate.FindByCharacterAndSkill(ctx, charID, skillID)
}

func (r *CachedSkillRepository) FindBySlot(ctx context.Context, charID int64, slot int) (*skill.CharacterSkill, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		for _, sk := range data.GetSkills() {
			if sk.SlotPosition != nil && *sk.SlotPosition == slot {
				return sk, nil
			}
		}
		return nil, pkgerrors.ErrNotFound
	}

	if r.cache.coldLoader != nil {
		skillMap, err := r.cache.coldLoader.GetSkills(ctx, charID)
		if err == nil {
			for _, sk := range skillMap {
				if sk.SlotPosition != nil && *sk.SlotPosition == slot {
					return sk, nil
				}
			}
		}
	}

	return r.delegate.FindBySlot(ctx, charID, slot)
}

func (r *CachedSkillRepository) Create(ctx context.Context, sk *skill.CharacterSkill) error {
	if err := r.delegate.Create(ctx, sk); err != nil {
		return err
	}
	if data := r.cache.GetPlayer(sk.CharacterID); data != nil {
		data.AddSkillWithoutDirty(sk)
	}
	if r.cache.coldLoader != nil {
		skillMap, err := r.cache.coldLoader.GetSkills(ctx, sk.CharacterID)
		if err == nil {
			if skillMap == nil {
				skillMap = make(map[int64]*skill.CharacterSkill)
			}
			skillMap[sk.ID] = cloneCharacterSkill(sk)
			_ = r.cache.coldLoader.SaveSkills(ctx, sk.CharacterID, skillMap)
		}
	}
	return nil
}

func (r *CachedSkillRepository) Update(ctx context.Context, sk *skill.CharacterSkill) error {
	if sk == nil {
		return pkgerrors.ErrInvalidInput
	}
	r.cache.mu.RLock()
	if data, ok := r.cache.activeSessions[sk.CharacterID]; ok {
		updated := data.UpdateSkillIfAlive(sk)
		r.cache.mu.RUnlock()
		if !updated {
			return pkgerrors.ErrNotFound
		}
		r.upsertColdSkill(ctx, sk)
		return nil
	}
	for _, data := range r.cache.activeSessions {
		if data.HasSkillTombstone(sk.ID) {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()

	if err := r.delegate.Update(ctx, sk); err != nil {
		return err
	}
	r.upsertColdSkill(ctx, sk)
	return nil
}

func (r *CachedSkillRepository) Delete(ctx context.Context, id int64) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		removed, alreadyDeleted := data.DeleteSkillIfAlive(id)
		if alreadyDeleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
		if removed != nil {
			r.cache.mu.RUnlock()
			r.deleteColdSkill(ctx, removed.CharacterID, id)
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.Delete(ctx, id)
}

func (r *CachedSkillRepository) UpdateSlot(ctx context.Context, id int64, slot *int) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		updated, deleted := data.UpdateSkillSlotIfAlive(id, slot)
		if deleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
		if updated != nil {
			r.cache.mu.RUnlock()
			r.upsertColdSkill(ctx, updated)
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.UpdateSlot(ctx, id, slot)
}

func (r *CachedSkillRepository) UpdateCooldown(ctx context.Context, id int64, cooldownEnd *string) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		updated, deleted := data.UpdateSkillCooldownIfAlive(id, cooldownEnd)
		if deleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
		if updated != nil {
			r.cache.mu.RUnlock()
			r.upsertColdSkill(ctx, updated)
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.UpdateCooldown(ctx, id, cooldownEnd)
}

func (r *CachedSkillRepository) upsertColdSkill(ctx context.Context, sk *skill.CharacterSkill) {
	if r.cache.coldLoader == nil || r.cache.coldLoader.redisClient == nil || sk == nil {
		return
	}
	skillMap, _ := r.cache.coldLoader.GetSkills(ctx, sk.CharacterID)
	if skillMap != nil {
		skillMap[sk.ID] = cloneCharacterSkill(sk)
		_ = r.cache.coldLoader.SaveSkills(ctx, sk.CharacterID, skillMap)
	}
}

func (r *CachedSkillRepository) deleteColdSkill(ctx context.Context, charID, id int64) {
	if r.cache.coldLoader == nil || r.cache.coldLoader.redisClient == nil || charID == 0 {
		return
	}
	skillMap, _ := r.cache.coldLoader.GetSkills(ctx, charID)
	if skillMap != nil {
		delete(skillMap, id)
		_ = r.cache.coldLoader.SaveSkills(ctx, charID, skillMap)
	}
}

func (r *CachedSkillRepository) HasSkill(ctx context.Context, charID int64, skillID int) (bool, error) {
	if data := r.cache.GetPlayer(charID); data != nil {
		for _, sk := range data.GetSkills() {
			if sk.SkillID == skillID {
				return true, nil
			}
		}
		return false, nil
	}

	if r.cache.coldLoader != nil {
		skillMap, err := r.cache.coldLoader.GetSkills(ctx, charID)
		if err == nil {
			for _, sk := range skillMap {
				if sk.SkillID == skillID {
					return true, nil
				}
			}
		}
	}

	return r.delegate.HasSkill(ctx, charID, skillID)
}

func skillSliceFromMap(skillMap map[int64]*skill.CharacterSkill) []*skill.CharacterSkill {
	result := make([]*skill.CharacterSkill, 0, len(skillMap))
	for _, sk := range skillMap {
		result = append(result, sk)
	}
	return result
}
