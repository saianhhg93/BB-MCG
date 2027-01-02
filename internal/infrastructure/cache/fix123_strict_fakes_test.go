// Strict Postgres-like fake repositories for FIX_123 cache tests.
// Missing rows return ErrItemNotFound, ErrNotFound, or ErrCharacterNotFound like Postgres.
package cache

import (
	"context"
	"sync"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"
)

type strictCharRepo struct {
	*mockCharacterRepo
	updateErr error
}

func (r *strictCharRepo) Update(_ context.Context, c *character.Character) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.characters[c.ID]; !ok {
		return pkgerrors.ErrCharacterNotFound
	}
	r.characters[c.ID] = c.Clone()
	return nil
}

type hookedItemRepo struct {
	*copyItemRepo
	deleteHook func(id int64)
	updateErr  error
	deleteErr  error
}

func (r *hookedItemRepo) Update(_ context.Context, it *item.Item) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[it.ID]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	r.rows[it.ID] = *it.Clone()
	return nil
}

func (r *hookedItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	hook := r.deleteHook
	r.deleteHook = nil
	r.mu.Unlock()
	if hook != nil {
		hook(id)
	}
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	delete(r.rows, id)
	return nil
}

func (r *hookedItemRepo) MoveItem(_ context.Context, id int64, slotType item.SlotType, slotIndex int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.SlotType = slotType
	it.SlotIndex = slotIndex
	r.rows[id] = it
	return nil
}

func (r *hookedItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.StackCount = stack
	r.rows[id] = it
	return nil
}

type strictSkillRepo struct {
	*copySkillRepo
	updateErr error
	deleteErr error
}

func (r *strictSkillRepo) FindByID(_ context.Context, id int64) (*skill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.rows[id]; ok {
		c := cloneCharacterSkill(&s)
		return c, nil
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *strictSkillRepo) Update(_ context.Context, s *skill.CharacterSkill) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[s.ID]; !ok {
		return pkgerrors.ErrNotFound
	}
	r.rows[s.ID] = *cloneCharacterSkill(s)
	return nil
}

func (r *strictSkillRepo) Delete(_ context.Context, id int64) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrNotFound
	}
	delete(r.rows, id)
	return nil
}

func (r *strictSkillRepo) UpdateSlot(_ context.Context, id int64, slot *int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrNotFound
	}
	s.SlotPosition = slot
	r.rows[id] = s
	return nil
}

func (r *strictSkillRepo) UpdateCooldown(_ context.Context, id int64, _ *string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrNotFound
	}
	return nil
}

type strictPetRepo struct {
	*mockPetRepo
	mu        sync.Mutex
	rows      map[int64]pet.Pet
	saveErr   error
	deleteErr error
	transfers int
	nextPetID int64
}

func (r *strictPetRepo) FindByID(_ context.Context, id int64) (*pet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p, ok := r.rows[id]; ok {
		return p.Clone(), nil
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *strictPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*pet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*pet.Pet
	for _, p := range r.rows {
		if p.CharacterID == charID {
			out = append(out, p.Clone())
		}
	}
	return out, nil
}

func (r *strictPetRepo) Save(_ context.Context, p *pet.Pet) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.ID == 0 {
		r.nextPetID++
		p.ID = r.nextPetID
		r.rows[p.ID] = *p.Clone()
		return nil
	}
	if _, ok := r.rows[p.ID]; !ok {
		return pkgerrors.ErrNotFound
	}
	r.rows[p.ID] = *p.Clone()
	return nil
}

func (r *strictPetRepo) Delete(_ context.Context, id int64) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrNotFound
	}
	delete(r.rows, id)
	return nil
}

func (r *strictPetRepo) UpdateFollowState(_ context.Context, id int64, following bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrNotFound
	}
	p.IsFollowing = following
	r.rows[id] = p
	return nil
}

func (r *strictPetRepo) TransferOwner(_ context.Context, petID, fromCharID, toCharID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.transfers++
	p, ok := r.rows[petID]
	if !ok || p.CharacterID != fromCharID {
		return false, nil
	}
	p.CharacterID = toCharID
	r.rows[petID] = p
	return true, nil
}

type strictQuestRepo struct {
	*mockQuestRepo
	mu         sync.Mutex
	rows       map[int64]quest.QuestProgress
	deleteHook func(id int64)
	updateErr  error
	deleteErr  error
	nextID     int64
}

func (r *strictQuestRepo) FindByID(_ context.Context, id int64) (*quest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if q, ok := r.rows[id]; ok {
		return cloneQuestProgress(&q), nil
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *strictQuestRepo) FindByCharacterAndQuest(_ context.Context, charID int64, questID int) (*quest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, q := range r.rows {
		if q.CharacterID == charID && q.QuestID == questID {
			return cloneQuestProgress(&q), nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *strictQuestRepo) FindAllByCharacter(_ context.Context, charID int64) ([]*quest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*quest.QuestProgress
	for _, q := range r.rows {
		if q.CharacterID == charID {
			out = append(out, cloneQuestProgress(&q))
		}
	}
	return out, nil
}

func (r *strictQuestRepo) Save(_ context.Context, q *quest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if q.ID == 0 {
		r.nextID++
		q.ID = r.nextID
		r.rows[q.ID] = *cloneQuestProgress(q)
		return nil
	}
	if _, ok := r.rows[q.ID]; !ok {
		return pkgerrors.ErrNotFound
	}
	r.rows[q.ID] = *cloneQuestProgress(q)
	return nil
}

func (r *strictQuestRepo) Update(_ context.Context, q *quest.QuestProgress) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[q.ID]; !ok {
		return pkgerrors.ErrNotFound
	}
	r.rows[q.ID] = *cloneQuestProgress(q)
	return nil
}

func (r *strictQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	hook := r.deleteHook
	r.deleteHook = nil
	r.mu.Unlock()
	if hook != nil {
		hook(id)
	}
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrNotFound
	}
	delete(r.rows, id)
	return nil
}

func newFIX123CacheEnv(t *testing.T) (*PlayerCache, *strictCharRepo, *hookedItemRepo, *strictSkillRepo, *strictPetRepo, *strictQuestRepo) {
	t.Helper()
	c, mcr, mir, msr, mpr, mqr := newTestPlayerCache(t)
	cr := &strictCharRepo{mockCharacterRepo: mcr}
	cr.characters[1] = &character.Character{ID: 1, Name: "P1"}
	cr.characters[2] = &character.Character{ID: 2, Name: "P2"}

	ir := &hookedItemRepo{copyItemRepo: &copyItemRepo{
		mockItemRepo: mir,
		rows: map[int64]item.Item{
			10: {ID: 10, CharacterID: 1, TemplateID: 5834, StackCount: 3, SlotType: item.SlotTypeBag, SlotIndex: 0},
			99: {ID: 99, CharacterID: 999, TemplateID: 5834, StackCount: 5, SlotType: item.SlotTypeBag, SlotIndex: 0},
		},
	}}
	sr := &strictSkillRepo{copySkillRepo: &copySkillRepo{
		mockSkillRepo: msr,
		rows: map[int64]skill.CharacterSkill{
			20: {ID: 20, CharacterID: 1, SkillID: 2245, Level: 1},
		},
	}}
	pr := &strictPetRepo{
		mockPetRepo: mpr,
		nextPetID:   100,
		rows: map[int64]pet.Pet{
			30: {ID: 30, CharacterID: 1, TemplateID: 1001, Name: "Dog"},
		},
	}
	qr := &strictQuestRepo{
		mockQuestRepo: mqr,
		nextID:        200,
		rows: map[int64]quest.QuestProgress{
			40: {ID: 40, CharacterID: 1, QuestID: 7411, Status: quest.QuestStatusActive},
		},
	}
	c.charRepo = cr
	c.itemRepo = ir
	c.skillRepo = sr
	c.petRepo = pr
	c.questRepo = qr
	c.coldLoader = NewColdLoader(nil, qr, sr, pr, c.logger)
	if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	return c, cr, ir, sr, pr, qr
}
