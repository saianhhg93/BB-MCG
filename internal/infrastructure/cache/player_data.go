// Open-sourced by BaoLT

// PlayerData holds all cached entities for a single player/character.
// Provides dirty tracking for write-behind persistence.
// Thread-safe via sync.RWMutex for concurrent RPC access.
package cache

import (
	"sync"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/domain/skill"
)

type PlayerData struct {
	CharacterID int64
	Character   *character.Character
	Items       map[int64]*item.Item
	Skills      map[int64]*skill.CharacterSkill
	Pets        map[int64]*pet.Pet
	Quests      map[int64]*quest.QuestProgress

	dirtyChar   bool
	dirtyItems  map[int64]bool
	dirtySkills map[int64]bool
	dirtyPets   map[int64]bool
	dirtyQuests map[int64]bool

	deletedItems  []int64
	deletedSkills []int64
	deletedPets   []int64
	deletedQuests []int64

	mu sync.RWMutex
}

func NewPlayerData(charID int64) *PlayerData {
	return &PlayerData{
		CharacterID: charID,
		Items:       make(map[int64]*item.Item),
		Skills:      make(map[int64]*skill.CharacterSkill),
		Pets:        make(map[int64]*pet.Pet),
		Quests:      make(map[int64]*quest.QuestProgress),
		dirtyItems:  make(map[int64]bool),
		dirtySkills: make(map[int64]bool),
		dirtyPets:   make(map[int64]bool),
		dirtyQuests: make(map[int64]bool),
	}
}

func (p *PlayerData) IsDirty() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.dirtyChar ||
		len(p.dirtyItems) > 0 ||
		len(p.dirtySkills) > 0 ||
		len(p.dirtyPets) > 0 ||
		len(p.dirtyQuests) > 0 ||
		len(p.deletedItems) > 0 ||
		len(p.deletedSkills) > 0 ||
		len(p.deletedPets) > 0 ||
		len(p.deletedQuests) > 0
}

func (p *PlayerData) ClearDirty() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dirtyChar = false
	p.dirtyItems = make(map[int64]bool)
	p.dirtySkills = make(map[int64]bool)
	p.dirtyPets = make(map[int64]bool)
	p.dirtyQuests = make(map[int64]bool)
	p.deletedItems = nil
	p.deletedSkills = nil
	p.deletedPets = nil
	p.deletedQuests = nil
}

func (p *PlayerData) SetCharacter(char *character.Character) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Character = char.Clone()
	p.dirtyChar = true
}

func (p *PlayerData) GetCharacter() *character.Character {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Character.Clone()
}

func (p *PlayerData) UpdateCharacterPosition(pos character.Position) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Character == nil {
		return
	}
	p.Character.MoveTo(pos)
	p.dirtyChar = true
}

func (p *PlayerData) UpdateCharacterStats(hp, mp, sp int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Character == nil {
		return
	}
	p.Character.CurrentHP = hp
	p.Character.CurrentMP = mp
	p.Character.CurrentSP = sp
	p.dirtyChar = true
}

func (p *PlayerData) UpdateCharacterVigor(vigor, maxVigor int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Character == nil {
		return
	}
	p.Character.Vigor = vigor
	p.Character.MaxVigor = maxVigor
}

func (p *PlayerData) UpdateCharacterMaxVigor(maxVigor int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Character == nil {
		return
	}
	p.Character.MaxVigor = maxVigor
}

func (p *PlayerData) MarkCharacterDirty() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dirtyChar = true
}

func (p *PlayerData) SetItem(it *item.Item) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Items[it.ID] = it
	p.dirtyItems[it.ID] = true
}

func (p *PlayerData) GetItem(id int64) *item.Item {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Items[id]
}

func (p *PlayerData) GetItems() []*item.Item {
	p.mu.RLock()
	defer p.mu.RUnlock()
	items := make([]*item.Item, 0, len(p.Items))
	for _, it := range p.Items {
		items = append(items, it)
	}
	return items
}

func (p *PlayerData) DeleteItem(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.Items, id)
	delete(p.dirtyItems, id)
	p.deletedItems = append(p.deletedItems, id)
}

func (p *PlayerData) AddItemWithoutDirty(it *item.Item) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Items[it.ID] = it
}

func (p *PlayerData) SetSkill(sk *skill.CharacterSkill) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Skills[sk.ID] = sk
	p.dirtySkills[sk.ID] = true
}

func (p *PlayerData) GetSkill(id int64) *skill.CharacterSkill {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Skills[id]
}

func (p *PlayerData) GetSkills() []*skill.CharacterSkill {
	p.mu.RLock()
	defer p.mu.RUnlock()
	skills := make([]*skill.CharacterSkill, 0, len(p.Skills))
	for _, sk := range p.Skills {
		skills = append(skills, sk)
	}
	return skills
}

func (p *PlayerData) DeleteSkill(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.Skills, id)
	delete(p.dirtySkills, id)
	p.deletedSkills = append(p.deletedSkills, id)
}

func (p *PlayerData) AddSkillWithoutDirty(sk *skill.CharacterSkill) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Skills[sk.ID] = sk
}

func (p *PlayerData) SetPet(pt *pet.Pet) {
	if pt == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Pets[pt.ID] = pt.Clone()
	p.dirtyPets[pt.ID] = true
}

func (p *PlayerData) GetPet(id int64) *pet.Pet {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Pets[id].Clone()
}

func (p *PlayerData) GetPets() []*pet.Pet {
	p.mu.RLock()
	defer p.mu.RUnlock()
	pets := make([]*pet.Pet, 0, len(p.Pets))
	for _, pt := range p.Pets {
		pets = append(pets, pt.Clone())
	}
	return pets
}

func (p *PlayerData) UpdatePet(id int64, fn func(*pet.Pet)) (*pet.Pet, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	existing := p.Pets[id]
	if existing == nil {
		return nil, false
	}
	cloned := existing.Clone()
	if fn != nil {
		fn(cloned)
	}
	p.Pets[id] = cloned
	p.dirtyPets[id] = true
	return cloned.Clone(), true
}

func (p *PlayerData) ClearFollowingPets() []*pet.Pet {
	p.mu.Lock()
	defer p.mu.Unlock()
	changed := make([]*pet.Pet, 0)
	for id, pt := range p.Pets {
		if pt == nil || !pt.IsFollowing {
			continue
		}
		cloned := pt.Clone()
		cloned.IsFollowing = false
		p.Pets[id] = cloned
		p.dirtyPets[id] = true
		changed = append(changed, cloned.Clone())
	}
	return changed
}

func (p *PlayerData) DeletePet(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.Pets, id)
	delete(p.dirtyPets, id)
	p.deletedPets = append(p.deletedPets, id)
}

func (p *PlayerData) RemovePetWithoutDelete(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.Pets, id)
	delete(p.dirtyPets, id)
}

func (p *PlayerData) AddPetWithoutDirty(pt *pet.Pet) {
	if pt == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Pets[pt.ID] = pt.Clone()
}

func (p *PlayerData) SetQuest(q *quest.QuestProgress) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Quests[q.ID] = q
	p.dirtyQuests[q.ID] = true
}

func (p *PlayerData) GetQuest(id int64) *quest.QuestProgress {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Quests[id]
}

func (p *PlayerData) GetQuests() []*quest.QuestProgress {
	p.mu.RLock()
	defer p.mu.RUnlock()
	quests := make([]*quest.QuestProgress, 0, len(p.Quests))
	for _, q := range p.Quests {
		quests = append(quests, q)
	}
	return quests
}

func (p *PlayerData) DeleteQuest(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.Quests, id)
	delete(p.dirtyQuests, id)
	p.deletedQuests = append(p.deletedQuests, id)
}

func (p *PlayerData) CancelDeletedQuest(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	kept := p.deletedQuests[:0]
	for _, did := range p.deletedQuests {
		if did != id {
			kept = append(kept, did)
		}
	}
	p.deletedQuests = kept
}

func (p *PlayerData) AddQuestWithoutDirty(q *quest.QuestProgress) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Quests[q.ID] = q
}

type DirtySnapshot struct {
	Character     *character.Character
	DirtyChar     bool
	DirtyItems    map[int64]*item.Item
	DirtySkills   map[int64]*skill.CharacterSkill
	DirtyPets     map[int64]*pet.Pet
	DirtyQuests   map[int64]*quest.QuestProgress
	DeletedItems  []int64
	DeletedSkills []int64
	DeletedPets   []int64
	DeletedQuests []int64
}

func (p *PlayerData) GetDirtySnapshot() *DirtySnapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()

	snapshot := &DirtySnapshot{
		Character:     p.Character.Clone(),
		DirtyChar:     p.dirtyChar,
		DirtyItems:    make(map[int64]*item.Item),
		DirtySkills:   make(map[int64]*skill.CharacterSkill),
		DirtyPets:     make(map[int64]*pet.Pet),
		DirtyQuests:   make(map[int64]*quest.QuestProgress),
		DeletedItems:  append([]int64{}, p.deletedItems...),
		DeletedSkills: append([]int64{}, p.deletedSkills...),
		DeletedPets:   append([]int64{}, p.deletedPets...),
		DeletedQuests: append([]int64{}, p.deletedQuests...),
	}

	for id := range p.dirtyItems {
		if it, ok := p.Items[id]; ok {
			snapshot.DirtyItems[id] = it
		}
	}
	for id := range p.dirtySkills {
		if sk, ok := p.Skills[id]; ok {
			snapshot.DirtySkills[id] = sk
		}
	}
	for id := range p.dirtyPets {
		if pt, ok := p.Pets[id]; ok {
			snapshot.DirtyPets[id] = pt
		}
	}
	for id := range p.dirtyQuests {
		if q, ok := p.Quests[id]; ok {
			snapshot.DirtyQuests[id] = q
		}
	}

	return snapshot
}
