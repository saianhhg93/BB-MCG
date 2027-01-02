// Per-ID tombstone and single-lock lookup/mutation helpers for pet and quest entries in PlayerData.
package cache

import (
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
)

func (p *PlayerData) LookupPet(id int64) (*pet.Pet, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if pt := p.Pets[id]; pt != nil {
		return pt.Clone(), false
	}
	return nil, p.tombstonedPets[id]
}

func (p *PlayerData) UpdatePetIfAlive(pt *pet.Pet) bool {
	if pt == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedPets[pt.ID] || p.Pets[pt.ID] == nil {
		return false
	}
	p.Pets[pt.ID] = pt.Clone()
	p.dirtyPets[pt.ID] = true
	return true
}

func (p *PlayerData) UpdatePetFollowIfAlive(id int64, isFollowing bool) (*pet.Pet, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedPets[id] {
		return nil, true
	}
	existing := p.Pets[id]
	if existing == nil {
		return nil, false
	}
	cloned := existing.Clone()
	cloned.IsFollowing = isFollowing
	p.Pets[id] = cloned
	p.dirtyPets[id] = true
	return cloned.Clone(), false
}

func (p *PlayerData) DeletePetIfAlive(id int64) (*pet.Pet, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedPets[id] {
		return nil, true
	}
	existing := p.Pets[id]
	if existing == nil {
		return nil, false
	}
	removed := existing.Clone()
	p.markDeletedPetLocked(id)
	return removed, false
}

func (p *PlayerData) ConfirmDeletedPet(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !containsID(p.deletedPets, id) {
		delete(p.tombstonedPets, id)
	}
}

func (p *PlayerData) HasPetTombstone(id int64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.tombstonedPets[id]
}

func (p *PlayerData) LookupQuest(id int64) (*quest.QuestProgress, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if q := p.Quests[id]; q != nil {
		return cloneQuestProgress(q), false
	}
	return nil, p.tombstonedQuests[id]
}

func (p *PlayerData) UpdateQuestIfAlive(q *quest.QuestProgress) bool {
	if q == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedQuests[q.ID] || p.Quests[q.ID] == nil {
		return false
	}
	p.Quests[q.ID] = cloneQuestProgress(q)
	p.dirtyQuests[q.ID] = true
	return true
}

func (p *PlayerData) DeleteQuestIfAlive(id int64) (*quest.QuestProgress, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedQuests[id] {
		return nil, true
	}
	existing := p.Quests[id]
	if existing == nil {
		return nil, false
	}
	removed := cloneQuestProgress(existing)
	p.markDeletedQuestLocked(id)
	return removed, false
}

func (p *PlayerData) ConfirmDeletedQuest(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !containsID(p.deletedQuests, id) {
		delete(p.tombstonedQuests, id)
	}
}

func (p *PlayerData) HasQuestTombstone(id int64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.tombstonedQuests[id]
}
