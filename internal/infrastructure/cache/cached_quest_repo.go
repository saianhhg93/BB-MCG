// CachedQuestRepository wraps quest.Repository with caching.
// Save writes to DB for new quests (needs ID), updates cache for existing.
// Delete tracks deleted IDs for batch persistence.
package cache

import (
	"context"
	"time"

	"mcgame-server/internal/domain/quest"
	pkgerrors "mcgame-server/pkg/errors"
)

type CachedQuestRepository struct {
	cache    *PlayerCache
	delegate quest.Repository
}

func NewCachedQuestRepository(cache *PlayerCache, delegate quest.Repository) *CachedQuestRepository {
	return &CachedQuestRepository{cache: cache, delegate: delegate}
}

func (r *CachedQuestRepository) Save(ctx context.Context, progress *quest.QuestProgress) error {
	if progress == nil {
		return pkgerrors.ErrInvalidInput
	}
	if progress.ID == 0 {
		if data := r.cache.GetPlayer(progress.CharacterID); data != nil {
			data.saveMu.Lock()
			defer data.saveMu.Unlock()
			return r.saveNewQuest(ctx, progress)
		}
		return r.saveNewQuest(ctx, progress)
	}
	r.cache.mu.RLock()
	if data, ok := r.cache.activeSessions[progress.CharacterID]; ok {
		updated := data.UpdateQuestIfAlive(progress)
		r.cache.mu.RUnlock()
		if !updated {
			return pkgerrors.ErrNotFound
		}
		r.refreshColdQuest(ctx, progress)
		return nil
	}
	for _, data := range r.cache.activeSessions {
		if data.HasQuestTombstone(progress.ID) {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()
	if err := r.delegate.Save(ctx, progress); err != nil {
		return err
	}
	r.refreshColdQuest(ctx, progress)
	return nil
}

func (r *CachedQuestRepository) saveNewQuest(ctx context.Context, progress *quest.QuestProgress) error {
	if existing, err := r.delegate.FindByCharacterAndQuest(ctx, progress.CharacterID, progress.QuestID); err == nil && existing != nil {
		progress.ID = existing.ID
		if err := r.delegate.Update(ctx, progress); err != nil {
			return err
		}
		if cur := r.cache.GetPlayer(progress.CharacterID); cur != nil {
			cur.CancelDeletedQuest(existing.ID)
			cur.AddQuestWithoutDirty(progress)
		}
		r.refreshColdQuest(ctx, progress)
		return nil
	}
	if err := r.delegate.Save(ctx, progress); err != nil {
		return err
	}
	if cur := r.cache.GetPlayer(progress.CharacterID); cur != nil {
		cur.CancelDeletedQuest(progress.ID)
		cur.AddQuestWithoutDirty(progress)
	}
	r.refreshColdQuest(ctx, progress)
	return nil
}

func (r *CachedQuestRepository) refreshColdQuest(ctx context.Context, progress *quest.QuestProgress) {
	if r.cache.coldLoader == nil || r.cache.coldLoader.redisClient == nil || progress == nil || progress.ID == 0 {
		return
	}
	questMap, err := r.cache.coldLoader.GetQuests(ctx, progress.CharacterID)
	if err != nil || questMap == nil {
		return
	}
	questMap[progress.ID] = cloneQuestProgress(progress)
	_ = r.cache.coldLoader.SaveQuests(ctx, progress.CharacterID, questMap)
}

func (r *CachedQuestRepository) deleteColdQuest(ctx context.Context, charID, id int64) {
	if r.cache.coldLoader == nil || r.cache.coldLoader.redisClient == nil || charID == 0 {
		return
	}
	questMap, _ := r.cache.coldLoader.GetQuests(ctx, charID)
	if questMap != nil {
		delete(questMap, id)
		_ = r.cache.coldLoader.SaveQuests(ctx, charID, questMap)
	}
}

func (r *CachedQuestRepository) FindByID(ctx context.Context, id int64) (*quest.QuestProgress, error) {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		q, deleted := data.LookupQuest(id)
		if q != nil {
			r.cache.mu.RUnlock()
			return q, nil
		}
		if deleted {
			r.cache.mu.RUnlock()
			return nil, pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.FindByID(ctx, id)
}

func (r *CachedQuestRepository) FindByCharacterAndQuest(ctx context.Context, characterID int64, questID int) (*quest.QuestProgress, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		for _, q := range data.GetQuests() {
			if q.QuestID == questID {
				return q, nil
			}
		}
		return nil, pkgerrors.ErrNotFound
	}

	if r.cache.coldLoader != nil {
		questMap, err := r.cache.coldLoader.GetQuests(ctx, characterID)
		if err == nil && questMap != nil {
			for _, q := range questMap {
				if q.QuestID == questID {
					return q, nil
				}
			}
			return nil, pkgerrors.ErrNotFound
		}
	}
	return r.delegate.FindByCharacterAndQuest(ctx, characterID, questID)
}

func (r *CachedQuestRepository) FindActiveByCharacter(ctx context.Context, characterID int64) ([]*quest.QuestProgress, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		var result []*quest.QuestProgress
		for _, q := range data.GetQuests() {
			if q.Status == quest.QuestStatusActive {
				result = append(result, q)
			}
		}
		return result, nil
	}

	if r.cache.coldLoader != nil {
		questMap, err := r.cache.coldLoader.GetQuests(ctx, characterID)
		if err == nil && questMap != nil {
			var result []*quest.QuestProgress
			for _, q := range questMap {
				if q.Status == quest.QuestStatusActive {
					result = append(result, q)
				}
			}
			return result, nil
		}
	}
	return r.delegate.FindActiveByCharacter(ctx, characterID)
}

func (r *CachedQuestRepository) FindCompletedByCharacter(ctx context.Context, characterID int64) ([]*quest.QuestProgress, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		var result []*quest.QuestProgress
		for _, q := range data.GetQuests() {
			if q.Status == quest.QuestStatusCompleted {
				result = append(result, q)
			}
		}
		return result, nil
	}

	if r.cache.coldLoader != nil {
		questMap, err := r.cache.coldLoader.GetQuests(ctx, characterID)
		if err == nil && questMap != nil {
			var result []*quest.QuestProgress
			for _, q := range questMap {
				if q.Status == quest.QuestStatusCompleted {
					result = append(result, q)
				}
			}
			return result, nil
		}
	}
	return r.delegate.FindCompletedByCharacter(ctx, characterID)
}

func (r *CachedQuestRepository) FindAllByCharacter(ctx context.Context, characterID int64) ([]*quest.QuestProgress, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		return data.GetQuests(), nil
	}

	if r.cache.coldLoader != nil {
		questMap, err := r.cache.coldLoader.GetQuests(ctx, characterID)
		if err == nil && questMap != nil {
			result := make([]*quest.QuestProgress, 0, len(questMap))
			for _, q := range questMap {
				result = append(result, q)
			}
			return result, nil
		}
	}
	return r.delegate.FindAllByCharacter(ctx, characterID)
}

func (r *CachedQuestRepository) Update(ctx context.Context, progress *quest.QuestProgress) error {
	if progress == nil {
		return pkgerrors.ErrInvalidInput
	}
	r.cache.mu.RLock()
	if data, ok := r.cache.activeSessions[progress.CharacterID]; ok {
		updated := data.UpdateQuestIfAlive(progress)
		r.cache.mu.RUnlock()
		if !updated {
			return pkgerrors.ErrNotFound
		}
		r.refreshColdQuest(ctx, progress)
		return nil
	}
	for _, data := range r.cache.activeSessions {
		if data.HasQuestTombstone(progress.ID) {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
	}
	r.cache.mu.RUnlock()

	if err := r.delegate.Update(ctx, progress); err != nil {
		return err
	}
	r.refreshColdQuest(ctx, progress)
	return nil
}

func (r *CachedQuestRepository) Delete(ctx context.Context, id int64) error {
	r.cache.mu.RLock()
	for _, data := range r.cache.activeSessions {
		removed, alreadyDeleted := data.DeleteQuestIfAlive(id)
		if alreadyDeleted {
			r.cache.mu.RUnlock()
			return pkgerrors.ErrNotFound
		}
		if removed != nil {
			r.cache.mu.RUnlock()
			r.deleteColdQuest(ctx, removed.CharacterID, id)
			return nil
		}
	}
	r.cache.mu.RUnlock()
	return r.delegate.Delete(ctx, id)
}

func (r *CachedQuestRepository) RecordHistory(ctx context.Context, history *quest.QuestHistory) error {
	return r.delegate.RecordHistory(ctx, history)
}

func (r *CachedQuestRepository) GetCompletedQuestIDs(ctx context.Context, characterID int64) ([]int, error) {
	if data := r.cache.GetPlayer(characterID); data != nil {
		var result []int
		for _, q := range data.GetQuests() {
			if q.Status == quest.QuestStatusCompleted {
				result = append(result, q.QuestID)
			}
		}
		return result, nil
	}

	if r.cache.coldLoader != nil {
		questMap, err := r.cache.coldLoader.GetQuests(ctx, characterID)
		if err == nil && questMap != nil {
			var result []int
			for _, q := range questMap {
				if q.Status == quest.QuestStatusCompleted {
					result = append(result, q.QuestID)
				}
			}
			return result, nil
		}
	}
	return r.delegate.GetCompletedQuestIDs(ctx, characterID)
}

type completedWithDateRepo interface {
	GetCompletedQuestIDsWithDate(ctx context.Context, characterID int64) (map[int]time.Time, error)
}

func (r *CachedQuestRepository) GetCompletedQuestIDsWithDate(ctx context.Context, characterID int64) (map[int]time.Time, error) {
	if provider, ok := r.delegate.(completedWithDateRepo); ok {
		return provider.GetCompletedQuestIDsWithDate(ctx, characterID)
	}
	return map[int]time.Time{}, nil
}

type completionCountDelegate interface {
	CountQuestCompletionsSince(ctx context.Context, characterID int64, since time.Time) (map[int]int, error)
}

func (r *CachedQuestRepository) CountQuestCompletionsSince(ctx context.Context, characterID int64, since time.Time) (map[int]int, error) {
	if counter, ok := r.delegate.(completionCountDelegate); ok {
		return counter.CountQuestCompletionsSince(ctx, characterID, since)
	}
	return map[int]int{}, nil
}
