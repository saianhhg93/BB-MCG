// Test fakes for FIX_121 Part C NPC backfill tests.
package npc_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
)

type f121CharRepo struct {
	mu   sync.Mutex
	char *domainchar.Character
}

func (r *f121CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *r.char
	return &cp, nil
}
func (r *f121CharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *f121CharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *f121CharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, errors.New("not found")
}
func (r *f121CharRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.char = c
	return nil
}
func (r *f121CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.char = c
	return nil
}
func (r *f121CharRepo) Delete(context.Context, int64) error                { return nil }
func (r *f121CharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *f121CharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *f121CharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *f121CharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type f121ItemRepo struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]*domainitem.Item
	reads  atomic.Int64
}

func newF121ItemRepo() *f121ItemRepo {
	return &f121ItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
}
func (r *f121ItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.reads.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return nil, pkgerrors.ErrItemNotFound
	}
	cp := *it
	return &cp, nil
}
func (r *f121ItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	r.reads.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *f121ItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	r.reads.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *f121ItemRepo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	r.reads.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == idx {
			cp := *it
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *f121ItemRepo) FindEquipped(ctx context.Context, cid int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, cid, domainitem.SlotTypeEquipped)
}
func (r *f121ItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *it
	cp.ID = r.nextID
	r.nextID++
	r.items[cp.ID] = &cp
	it.ID = cp.ID
	return nil
}
func (r *f121ItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[it.ID]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	cp := *it
	r.items[it.ID] = &cp
	return nil
}
func (r *f121ItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}
func (r *f121ItemRepo) DeleteByCharacterID(_ context.Context, cid int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, it := range r.items {
		if it.CharacterID == cid {
			delete(r.items, id)
		}
	}
	return nil
}
func (r *f121ItemRepo) MoveItem(_ context.Context, id int64, st domainitem.SlotType, idx int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.SlotType, it.SlotIndex = st, idx
	return nil
}
func (r *f121ItemRepo) UpdateStack(_ context.Context, id int64, n int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.StackCount = n
	return nil
}
func (r *f121ItemRepo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	occ := make(map[int]bool)
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			occ[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !occ[i] {
			return i, nil
		}
	}
	return -1, pkgerrors.ErrInventoryFull
}
func (r *f121ItemRepo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
	r.reads.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	c := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			c++
		}
	}
	return c, nil
}
func (r *f121ItemRepo) countTemplate(cid int64, tid int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.TemplateID == tid {
			total += it.StackCount
		}
	}
	return total
}

type f121QuestRepo struct {
	mu     sync.Mutex
	active []*domainquest.QuestProgress
}

func (r *f121QuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *qp
	cp.Objectives = append([]domainquest.Objective(nil), qp.Objectives...)
	r.active = append(r.active, &cp)
	return nil
}
func (r *f121QuestRepo) FindByID(context.Context, int64) (*domainquest.QuestProgress, error) {
	return nil, pkgerrors.ErrNotFound
}
func (r *f121QuestRepo) FindByCharacterAndQuest(_ context.Context, cid int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, qp := range r.active {
		if qp.CharacterID == cid && qp.QuestID == qid {
			cp := *qp
			cp.Objectives = append([]domainquest.Objective(nil), qp.Objectives...)
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *f121QuestRepo) FindActiveByCharacter(_ context.Context, cid int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, qp := range r.active {
		if qp.CharacterID == cid && qp.Status == domainquest.QuestStatusActive {
			cp := *qp
			cp.Objectives = append([]domainquest.Objective(nil), qp.Objectives...)
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *f121QuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *f121QuestRepo) FindAllByCharacter(ctx context.Context, cid int64) ([]*domainquest.QuestProgress, error) {
	return r.FindActiveByCharacter(ctx, cid)
}
func (r *f121QuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, cur := range r.active {
		if cur.ID == qp.ID || (cur.CharacterID == qp.CharacterID && cur.QuestID == qp.QuestID) {
			cp := *qp
			cp.Objectives = append([]domainquest.Objective(nil), qp.Objectives...)
			r.active[i] = &cp
			return nil
		}
	}
	return pkgerrors.ErrNotFound
}
func (r *f121QuestRepo) Delete(context.Context, int64) error                            { return nil }
func (r *f121QuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error { return nil }
func (r *f121QuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error)     { return nil, nil }

type f121BattleRepo struct {
	mu      sync.Mutex
	battles map[string]*domaincombat.Battle
}

func newF121BattleRepo() *f121BattleRepo {
	return &f121BattleRepo{battles: make(map[string]*domaincombat.Battle)}
}
func (r *f121BattleRepo) GetByID(id string) (*domaincombat.Battle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.battles[id]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return b, nil
}
func (r *f121BattleRepo) GetByParticipant(pid string) (*domaincombat.Battle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, b := range r.battles {
		for _, p := range b.Participants {
			if p.ID == pid {
				return b, nil
			}
		}
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *f121BattleRepo) Store(b *domaincombat.Battle) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.battles[b.ID] = b
	return nil
}
func (r *f121BattleRepo) Remove(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.battles, id)
	return nil
}
func (r *f121BattleRepo) GetAllActive() []*domaincombat.Battle {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domaincombat.Battle
	for _, b := range r.battles {
		if b.IsActive() {
			out = append(out, b)
		}
	}
	return out
}
func (r *f121BattleRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.battles)
}

type f121PetRepo struct{ domainpet.Repository }

func (r *f121PetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (r *f121PetRepo) FindActivePet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}

type f121Transport struct {
	mu    sync.Mutex
	calls []string
}

func (t *f121Transport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, m)
	return nil
}
func (t *f121Transport) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return t.WriteCommand(ctx, m, a)
}
func (t *f121Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *f121Transport) WriteError(context.Context, int64, error) error        { return nil }
func (t *f121Transport) Close() error                                          { return nil }
func (t *f121Transport) Kind() string                                          { return "mock" }
