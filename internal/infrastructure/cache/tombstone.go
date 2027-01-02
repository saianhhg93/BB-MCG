// Per-ID tombstones and single-lock lookup/mutation helpers for PlayerData.
// Tombstones stay set throughout write-behind persistence and are cleared only when the DB confirms deletion or the ID is legitimately re-added.
package cache

import (
	"time"

	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/skill"
)

func markTombstone(m *map[int64]bool, id int64) {
	if *m == nil {
		*m = make(map[int64]bool)
	}
	(*m)[id] = true
}

func containsID(ids []int64, id int64) bool {
	for _, existing := range ids {
		if existing == id {
			return true
		}
	}
	return false
}

func removeID(ids []int64, id int64) []int64 {
	if len(ids) == 0 {
		return ids
	}
	kept := ids[:0]
	for _, existing := range ids {
		if existing != id {
			kept = append(kept, existing)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

func (p *PlayerData) clearAllTombstonesLocked() {
	p.tombstonedItems = nil
	p.tombstonedSkills = nil
	p.tombstonedPets = nil
	p.tombstonedQuests = nil
}

func (p *PlayerData) markDeletedItemLocked(id int64) {
	delete(p.Items, id)
	delete(p.dirtyItems, id)
	p.deletedItems = appendUniqueID(p.deletedItems, id)
	markTombstone(&p.tombstonedItems, id)
}

func (p *PlayerData) markDeletedSkillLocked(id int64) {
	delete(p.Skills, id)
	delete(p.dirtySkills, id)
	p.deletedSkills = appendUniqueID(p.deletedSkills, id)
	markTombstone(&p.tombstonedSkills, id)
}

func (p *PlayerData) markDeletedPetLocked(id int64) {
	delete(p.Pets, id)
	delete(p.dirtyPets, id)
	p.deletedPets = appendUniqueID(p.deletedPets, id)
	markTombstone(&p.tombstonedPets, id)
}

func (p *PlayerData) markDeletedQuestLocked(id int64) {
	delete(p.Quests, id)
	delete(p.dirtyQuests, id)
	p.deletedQuests = appendUniqueID(p.deletedQuests, id)
	markTombstone(&p.tombstonedQuests, id)
}

func (p *PlayerData) clearItemTombstoneLocked(id int64) {
	delete(p.tombstonedItems, id)
	p.deletedItems = removeID(p.deletedItems, id)
}

func (p *PlayerData) clearSkillTombstoneLocked(id int64) {
	delete(p.tombstonedSkills, id)
	p.deletedSkills = removeID(p.deletedSkills, id)
}

func (p *PlayerData) clearPetTombstoneLocked(id int64) {
	delete(p.tombstonedPets, id)
	p.deletedPets = removeID(p.deletedPets, id)
}

func (p *PlayerData) clearQuestTombstoneLocked(id int64) {
	delete(p.tombstonedQuests, id)
	p.deletedQuests = removeID(p.deletedQuests, id)
}

func (p *PlayerData) LookupItem(id int64) (*item.Item, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if it := p.Items[id]; it != nil {
		return it.Clone(), false
	}
	return nil, p.tombstonedItems[id]
}

func (p *PlayerData) UpdateItemIfAlive(it *item.Item) bool {
	if it == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedItems[it.ID] || p.Items[it.ID] == nil {
		return false
	}
	p.Items[it.ID] = it.Clone()
	p.dirtyItems[it.ID] = true
	return true
}

func (p *PlayerData) MoveItemIfAlive(id int64, slotType item.SlotType, slotIndex int) (*item.Item, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedItems[id] {
		return nil, true
	}
	existing := p.Items[id]
	if existing == nil {
		return nil, false
	}
	cloned := existing.Clone()
	cloned.SlotType = slotType
	cloned.SlotIndex = slotIndex
	p.Items[id] = cloned
	p.dirtyItems[id] = true
	return cloned.Clone(), false
}

func (p *PlayerData) UpdateItemStackIfAlive(id int64, stackCount int) (bool, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedItems[id] {
		return false, true
	}
	existing := p.Items[id]
	if existing == nil {
		return false, false
	}
	cloned := existing.Clone()
	cloned.StackCount = stackCount
	p.Items[id] = cloned
	p.dirtyItems[id] = true
	return true, false
}

func (p *PlayerData) DeleteItemIfAlive(id int64) (*item.Item, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedItems[id] {
		return nil, true
	}
	existing := p.Items[id]
	if existing == nil {
		return nil, false
	}
	removed := existing.Clone()
	p.markDeletedItemLocked(id)
	return removed, false
}

func (p *PlayerData) ConfirmDeletedItem(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !containsID(p.deletedItems, id) {
		delete(p.tombstonedItems, id)
	}
}

func (p *PlayerData) HasItemTombstone(id int64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.tombstonedItems[id]
}

func (p *PlayerData) LookupSkill(id int64) (*skill.CharacterSkill, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if sk := p.Skills[id]; sk != nil {
		return cloneCharacterSkill(sk), false
	}
	return nil, p.tombstonedSkills[id]
}

func (p *PlayerData) UpdateSkillIfAlive(sk *skill.CharacterSkill) bool {
	if sk == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedSkills[sk.ID] || p.Skills[sk.ID] == nil {
		return false
	}
	p.Skills[sk.ID] = cloneCharacterSkill(sk)
	p.dirtySkills[sk.ID] = true
	return true
}

func (p *PlayerData) UpdateSkillSlotIfAlive(id int64, slot *int) (*skill.CharacterSkill, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedSkills[id] {
		return nil, true
	}
	existing := p.Skills[id]
	if existing == nil {
		return nil, false
	}
	cloned := cloneCharacterSkill(existing)
	if slot != nil {
		slotCopy := *slot
		cloned.SlotPosition = &slotCopy
	} else {
		cloned.SlotPosition = nil
	}
	p.Skills[id] = cloned
	p.dirtySkills[id] = true
	return cloneCharacterSkill(cloned), false
}

func (p *PlayerData) UpdateSkillCooldownIfAlive(id int64, cooldownEnd *string) (*skill.CharacterSkill, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedSkills[id] {
		return nil, true
	}
	existing := p.Skills[id]
	if existing == nil {
		return nil, false
	}
	cloned := cloneCharacterSkill(existing)
	if cooldownEnd != nil {
		if t, err := time.Parse(time.RFC3339, *cooldownEnd); err == nil {
			cloned.CooldownEnd = &t
		} else {
			cloned.CooldownEnd = nil
		}
	} else {
		cloned.CooldownEnd = nil
	}
	p.Skills[id] = cloned
	p.dirtySkills[id] = true
	return cloneCharacterSkill(cloned), false
}

func (p *PlayerData) DeleteSkillIfAlive(id int64) (*skill.CharacterSkill, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tombstonedSkills[id] {
		return nil, true
	}
	existing := p.Skills[id]
	if existing == nil {
		return nil, false
	}
	removed := cloneCharacterSkill(existing)
	p.markDeletedSkillLocked(id)
	return removed, false
}

func (p *PlayerData) ConfirmDeletedSkill(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !containsID(p.deletedSkills, id) {
		delete(p.tombstonedSkills, id)
	}
}

func (p *PlayerData) HasSkillTombstone(id int64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.tombstonedSkills[id]
}
