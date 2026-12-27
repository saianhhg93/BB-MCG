// In-memory character, item, group, quest repos and spy transport for FIX_80A_R1 E2E tests.
package npc_test

import (
	"context"
	"errors"
	"sync"

	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"

	"github.com/google/uuid"
)

type dtSpyTransport struct {
	mu   sync.Mutex
	msgs []dtSpyMsg
}

type dtSpyMsg struct {
	method string
	args   []interface{}
}

func (s *dtSpyTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]interface{}, len(args))
	copy(cp, args)
	s.msgs = append(s.msgs, dtSpyMsg{method: method, args: cp})
	return nil
}
func (s *dtSpyTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return s.WriteCommand(ctx, method, args)
}
func (s *dtSpyTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error { return nil }
func (s *dtSpyTransport) WriteError(_ context.Context, _ int64, _ error) error        { return nil }
func (s *dtSpyTransport) Kind() string                                                { return "spy" }
func (s *dtSpyTransport) Close() error                                                { return nil }

type dtMemCharRepo struct {
	mu    sync.Mutex
	chars map[int64]*domainchar.Character
}

func (r *dtMemCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.chars[id]; ok {
		return c.Clone(), nil
	}
	return nil, errors.New("char not found")
}
func (r *dtMemCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *dtMemCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *dtMemCharRepo) FindByName(_ context.Context, name string) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.chars {
		if c.Name == name {
			return c.Clone(), nil
		}
	}
	return nil, nil
}
func (r *dtMemCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.chars[c.ID] = c.Clone()
	return nil
}
func (r *dtMemCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.chars[c.ID] = c.Clone()
	return nil
}
func (r *dtMemCharRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.chars, id)
	return nil
}
func (r *dtMemCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *dtMemCharRepo) UpdatePosition(_ context.Context, id int64, pos domainchar.Position) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.chars[id]; c != nil {
		c.MapID, c.PosX, c.PosY, c.Direction = pos.MapID, pos.X, pos.Y, pos.Direction
	}
	return nil
}
func (r *dtMemCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *dtMemCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type dtMemItemRepo struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]*domainitem.Item
}

func newDTMemItemRepo() *dtMemItemRepo {
	return &dtMemItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
}
func (r *dtMemItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.items[id]; ok {
		return it.Clone(), nil
	}
	return nil, errors.New("item not found")
}
func (r *dtMemItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *dtMemItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *dtMemItemRepo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, errors.New("empty")
}
func (r *dtMemItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *dtMemItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it.ID = r.nextID
	r.nextID++
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *dtMemItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *dtMemItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}
func (r *dtMemItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *dtMemItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *dtMemItemRepo) UpdateStack(_ context.Context, id int64, s int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.items[id]; ok {
		it.StackCount = s
	}
	return nil
}
func (r *dtMemItemRepo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	used := map[int]bool{}
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, errors.New("full")
}
func (r *dtMemItemRepo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			n++
		}
	}
	return n, nil
}

type dtMemGroupRepo struct {
	mu     sync.Mutex
	nextID int64
	groups map[int64]*domaingroup.Group
}

func newDTMemGroupRepo() *dtMemGroupRepo {
	return &dtMemGroupRepo{nextID: 1, groups: map[int64]*domaingroup.Group{}}
}
func (r *dtMemGroupRepo) Create(_ context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g.ID = r.nextID
	r.nextID++
	cp := *g
	cp.Members = append([]domaingroup.Member(nil), g.Members...)
	r.groups[g.ID] = &cp
	return &cp, nil
}
func (r *dtMemGroupRepo) FindByID(_ context.Context, id int64) (*domaingroup.Group, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g, ok := r.groups[id]; ok {
		cp := *g
		cp.Members = append([]domaingroup.Member(nil), g.Members...)
		return &cp, nil
	}
	return nil, nil
}
func (r *dtMemGroupRepo) FindByMember(_ context.Context, cid int64) (*domaingroup.Group, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, g := range r.groups {
		for _, m := range g.Members {
			if m.CharID == cid {
				cp := *g
				cp.Members = append([]domaingroup.Member(nil), g.Members...)
				return &cp, nil
			}
		}
	}
	return nil, nil
}
func (r *dtMemGroupRepo) Update(_ context.Context, g *domaingroup.Group) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *g
	cp.Members = append([]domaingroup.Member(nil), g.Members...)
	r.groups[g.ID] = &cp
	return nil
}
func (r *dtMemGroupRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.groups, id)
	return nil
}
func (r *dtMemGroupRepo) ListByMap(context.Context, int) ([]*domaingroup.Group, error) {
	return nil, nil
}

type dtMemQuestRepo struct {
	mu        sync.Mutex
	nextID    int64
	progress  []*domainquest.QuestProgress
	completed map[int64][]int
}

func newDTMemQuestRepo() *dtMemQuestRepo {
	return &dtMemQuestRepo{nextID: 1, completed: map[int64][]int{}}
}
func (r *dtMemQuestRepo) Save(_ context.Context, p *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.ID == 0 {
		p.ID = r.nextID
		r.nextID++
	}
	for i, existing := range r.progress {
		if existing.CharacterID == p.CharacterID && existing.QuestID == p.QuestID {
			r.progress[i] = p
			return nil
		}
	}
	r.progress = append(r.progress, p)
	return nil
}
func (r *dtMemQuestRepo) FindByID(_ context.Context, id int64) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.progress {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, nil
}
func (r *dtMemQuestRepo) FindByCharacterAndQuest(_ context.Context, cid int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.progress {
		if p.CharacterID == cid && p.QuestID == qid {
			return p, nil
		}
	}
	return nil, nil
}
func (r *dtMemQuestRepo) FindActiveByCharacter(_ context.Context, cid int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, p := range r.progress {
		if p.CharacterID == cid && p.Status == domainquest.QuestStatusActive {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *dtMemQuestRepo) FindCompletedByCharacter(_ context.Context, cid int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, p := range r.progress {
		if p.CharacterID == cid && p.Status == domainquest.QuestStatusCompleted {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *dtMemQuestRepo) FindAllByCharacter(_ context.Context, cid int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, p := range r.progress {
		if p.CharacterID == cid {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *dtMemQuestRepo) Update(_ context.Context, p *domainquest.QuestProgress) error {
	return r.Save(context.Background(), p)
}
func (r *dtMemQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, p := range r.progress {
		if p.ID == id {
			r.progress = append(r.progress[:i], r.progress[i+1:]...)
			break
		}
	}
	return nil
}
func (r *dtMemQuestRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.completed[h.CharacterID] = append(r.completed[h.CharacterID], h.QuestID)
	return nil
}
func (r *dtMemQuestRepo) GetCompletedQuestIDs(_ context.Context, cid int64) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]int(nil), r.completed[cid]...), nil
}
