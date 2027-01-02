// Serialized write-behind persistence for PlayerCache with atomic dirty-snapshot capture and partial failure retry.
package cache

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func isPersistNotFound(err error) bool {
	return pkgerrors.Is(err, pkgerrors.ErrItemNotFound) ||
		pkgerrors.Is(err, pkgerrors.ErrNotFound) ||
		pkgerrors.Is(err, pkgerrors.ErrCharacterNotFound)
}

func newEmptyDirtySnapshot() *DirtySnapshot {
	return &DirtySnapshot{
		DirtyItems:  make(map[int64]*item.Item),
		DirtySkills: make(map[int64]*skill.CharacterSkill),
		DirtyPets:   make(map[int64]*pet.Pet),
		DirtyQuests: make(map[int64]*quest.QuestProgress),
	}
}

func (s *DirtySnapshot) hasDirtyEntries() bool {
	if s == nil {
		return false
	}
	return (s.DirtyChar && s.Character != nil) ||
		len(s.DirtyItems) > 0 ||
		len(s.DirtySkills) > 0 ||
		len(s.DirtyPets) > 0 ||
		len(s.DirtyQuests) > 0 ||
		len(s.DeletedItems) > 0 ||
		len(s.DeletedSkills) > 0 ||
		len(s.DeletedPets) > 0 ||
		len(s.DeletedQuests) > 0
}

func (p *PlayerData) TakeDirtySnapshot() *DirtySnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()

	snapshot := p.buildDirtySnapshotLocked()
	p.dirtyChar = false
	p.dirtyItems = make(map[int64]bool)
	p.dirtySkills = make(map[int64]bool)
	p.dirtyPets = make(map[int64]bool)
	p.dirtyQuests = make(map[int64]bool)
	p.deletedItems = nil
	p.deletedSkills = nil
	p.deletedPets = nil
	p.deletedQuests = nil
	return snapshot
}

func (p *PlayerData) buildDirtySnapshotLocked() *DirtySnapshot {
	snapshot := newEmptyDirtySnapshot()
	snapshot.Character = p.Character.Clone()
	snapshot.DirtyChar = p.dirtyChar
	snapshot.DeletedItems = append([]int64{}, p.deletedItems...)
	snapshot.DeletedSkills = append([]int64{}, p.deletedSkills...)
	snapshot.DeletedPets = append([]int64{}, p.deletedPets...)
	snapshot.DeletedQuests = append([]int64{}, p.deletedQuests...)

	for id := range p.dirtyItems {
		if it, ok := p.Items[id]; ok && it != nil {
			snapshot.DirtyItems[id] = it.Clone()
		}
	}
	for id := range p.dirtySkills {
		if sk, ok := p.Skills[id]; ok && sk != nil {
			snapshot.DirtySkills[id] = cloneCharacterSkill(sk)
		}
	}
	for id := range p.dirtyPets {
		if pt, ok := p.Pets[id]; ok && pt != nil {
			snapshot.DirtyPets[id] = pt.Clone()
		}
	}
	for id := range p.dirtyQuests {
		if q, ok := p.Quests[id]; ok && q != nil {
			snapshot.DirtyQuests[id] = cloneQuestProgress(q)
		}
	}
	return snapshot
}

func appendUniqueID(dst []int64, id int64) []int64 {
	for _, existing := range dst {
		if existing == id {
			return dst
		}
	}
	return append(dst, id)
}

func (p *PlayerData) RestoreFailedDirty(failed *DirtySnapshot) {
	if failed == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if failed.DirtyChar && p.Character != nil {
		p.dirtyChar = true
	}
	for id := range failed.DirtyItems {
		if p.Items[id] != nil {
			p.dirtyItems[id] = true
		}
	}
	for id := range failed.DirtySkills {
		if p.Skills[id] != nil {
			p.dirtySkills[id] = true
		}
	}
	for id := range failed.DirtyPets {
		if p.Pets[id] != nil {
			p.dirtyPets[id] = true
		}
	}
	for id := range failed.DirtyQuests {
		if p.Quests[id] != nil {
			p.dirtyQuests[id] = true
		}
	}
	for _, id := range failed.DeletedItems {
		if p.Items[id] == nil {
			p.deletedItems = appendUniqueID(p.deletedItems, id)
			markTombstone(&p.tombstonedItems, id)
		}
	}
	for _, id := range failed.DeletedSkills {
		if p.Skills[id] == nil {
			p.deletedSkills = appendUniqueID(p.deletedSkills, id)
			markTombstone(&p.tombstonedSkills, id)
		}
	}
	for _, id := range failed.DeletedPets {
		if p.Pets[id] == nil {
			p.deletedPets = appendUniqueID(p.deletedPets, id)
			markTombstone(&p.tombstonedPets, id)
		}
	}
	for _, id := range failed.DeletedQuests {
		if p.Quests[id] == nil {
			p.deletedQuests = appendUniqueID(p.deletedQuests, id)
			markTombstone(&p.tombstonedQuests, id)
		}
	}
}

func (c *PlayerCache) persistPlayerDataLocked(ctx context.Context, data *PlayerData) error {
	snapshot := data.TakeDirtySnapshot()
	if !snapshot.hasDirtyEntries() {
		return nil
	}

	failed := newEmptyDirtySnapshot()
	hadFailure := false

	if snapshot.DirtyChar && snapshot.Character != nil {
		if err := c.charRepo.Update(ctx, snapshot.Character); err != nil {
			if isPersistNotFound(err) {
				c.logger.Error("Character row not found during persist, dropping dirty flag",
					zap.Int64("character_id", data.CharacterID),
					zap.Error(err))
			} else {
				c.logger.Warn("Failed to update character",
					zap.Int64("character_id", data.CharacterID),
					zap.Error(err))
				failed.DirtyChar = true
				failed.Character = snapshot.Character
				hadFailure = true
			}
		}
	}

	stagedFailed := c.stageDirtyItemMovesTrack(ctx, snapshot.DirtyItems)
	for id, it := range stagedFailed {
		failed.DirtyItems[id] = it
		hadFailure = true
	}

	for _, itemID := range snapshot.DeletedItems {
		if err := c.itemRepo.Delete(ctx, itemID); err != nil && !isPersistNotFound(err) {
			c.logger.Warn("Failed to delete item", zap.Int64("item_id", itemID), zap.Error(err))
			failed.DeletedItems = append(failed.DeletedItems, itemID)
			hadFailure = true
			continue
		}
		data.ConfirmDeletedItem(itemID)
	}

	updatedFailed := c.applyDirtyItemUpdatesTrack(ctx, snapshot.DirtyItems)
	for id, it := range updatedFailed {
		failed.DirtyItems[id] = it
		hadFailure = true
	}

	for _, sk := range snapshot.DirtySkills {
		if err := c.skillRepo.Update(ctx, sk); err != nil {
			if isPersistNotFound(err) {
				c.logger.Error("Skill row not found during persist, dropping dirty flag",
					zap.Int64("skill_id", sk.ID),
					zap.Error(err))
				continue
			}
			c.logger.Warn("Failed to update skill", zap.Int64("skill_id", sk.ID), zap.Error(err))
			failed.DirtySkills[sk.ID] = sk
			hadFailure = true
		}
	}

	for _, skillID := range snapshot.DeletedSkills {
		if err := c.skillRepo.Delete(ctx, skillID); err != nil && !isPersistNotFound(err) {
			c.logger.Warn("Failed to delete skill", zap.Int64("skill_id", skillID), zap.Error(err))
			failed.DeletedSkills = append(failed.DeletedSkills, skillID)
			hadFailure = true
			continue
		}
		data.ConfirmDeletedSkill(skillID)
	}

	for _, pt := range snapshot.DirtyPets {
		if err := c.petRepo.Save(ctx, pt); err != nil {
			if isPersistNotFound(err) {
				c.logger.Error("Pet row not found during persist, dropping dirty flag",
					zap.Int64("pet_id", pt.ID),
					zap.Error(err))
				continue
			}
			c.logger.Warn("Failed to save pet", zap.Int64("pet_id", pt.ID), zap.Error(err))
			failed.DirtyPets[pt.ID] = pt
			hadFailure = true
		}
	}

	for _, petID := range snapshot.DeletedPets {
		if err := c.petRepo.Delete(ctx, petID); err != nil && !isPersistNotFound(err) {
			c.logger.Warn("Failed to delete pet", zap.Int64("pet_id", petID), zap.Error(err))
			failed.DeletedPets = append(failed.DeletedPets, petID)
			hadFailure = true
			continue
		}
		data.ConfirmDeletedPet(petID)
	}

	for _, q := range snapshot.DirtyQuests {
		if err := c.questRepo.Update(ctx, q); err != nil {
			if isPersistNotFound(err) {
				c.logger.Error("Quest row not found during persist, dropping dirty flag",
					zap.Int64("quest_id", q.ID),
					zap.Error(err))
				continue
			}
			c.logger.Warn("Failed to update quest", zap.Int64("quest_id", q.ID), zap.Error(err))
			failed.DirtyQuests[q.ID] = q
			hadFailure = true
		}
	}

	for _, questID := range snapshot.DeletedQuests {
		if err := c.questRepo.Delete(ctx, questID); err != nil && !isPersistNotFound(err) {
			c.logger.Warn("Failed to delete quest", zap.Int64("quest_id", questID), zap.Error(err))
			failed.DeletedQuests = append(failed.DeletedQuests, questID)
			hadFailure = true
			continue
		}
		data.ConfirmDeletedQuest(questID)
	}

	if hadFailure {
		data.RestoreFailedDirty(failed)
		return fmt.Errorf("failed to persist one or more cached entities")
	}

	return nil
}

func (c *PlayerCache) stageDirtyItemMovesTrack(ctx context.Context, dirtyItems map[int64]*item.Item) map[int64]*item.Item {
	failed := make(map[int64]*item.Item)
	if len(dirtyItems) == 0 {
		return failed
	}
	items := sortedDirtyItems(dirtyItems)
	stageIndex := 0
	for _, it := range items {
		stored, err := c.itemRepo.FindByID(ctx, it.ID)
		if err != nil || stored == nil {
			continue
		}
		if stored.SlotType == it.SlotType && stored.SlotIndex == it.SlotIndex {
			continue
		}
		tempCopy := *it
		tempCopy.SlotType = it.SlotType
		tempCopy.SlotIndex = -1000000 - stageIndex
		stageIndex++
		if err := c.itemRepo.Update(ctx, &tempCopy); err != nil {
			if isPersistNotFound(err) {
				c.logger.Error("Item row not found during stage move, dropping dirty flag",
					zap.Int64("item_id", it.ID),
					zap.Error(err))
				continue
			}
			c.logger.Warn("Failed to stage item before final update",
				zap.Int64("item_id", it.ID),
				zap.Int("slot_type", int(it.SlotType)),
				zap.Int("slot_index", it.SlotIndex),
				zap.Error(err))
			failed[it.ID] = it
		}
	}
	return failed
}

func (c *PlayerCache) applyDirtyItemUpdatesTrack(ctx context.Context, dirtyItems map[int64]*item.Item) map[int64]*item.Item {
	failed := make(map[int64]*item.Item)
	if len(dirtyItems) == 0 {
		return failed
	}
	for _, it := range sortedDirtyItems(dirtyItems) {
		if err := c.itemRepo.Update(ctx, it); err != nil {
			if isPersistNotFound(err) {
				c.logger.Error("Item row not found during persist, dropping dirty flag",
					zap.Int64("item_id", it.ID),
					zap.Error(err))
				continue
			}
			c.logger.Warn("Failed to update item", zap.Int64("item_id", it.ID), zap.Error(err))
			failed[it.ID] = it
		}
	}
	return failed
}
