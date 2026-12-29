// Shared in-memory test fakes and helpers for FIX_90 autodungeon unit tests.
package autodungeon

import (
	"context"
	"errors"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type memItemRepo struct {
	mu        sync.Mutex
	nextID    int64
	items     map[int64]*domainitem.Item
	maxSlots  int
	deleteErr error
	updateErr error
	createErr error
}

func newMemItemRepo(maxSlots int) *memItemRepo {
	return &memItemRepo{nextID: 1, items: map[int64]*domainitem.Item{}, maxSlots: maxSlots}
}

func (r *memItemRepo) addItem(charID int64, tid int, slotType domainitem.SlotType, slotIdx, count int, bound bool) *domainitem.Item {
	r.mu.Lock()
	defer r.mu.Unlock()
	it := &domainitem.Item{
		ID:          r.nextID,
		CharacterID: charID,
		TemplateID:  tid,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    slotType,
		SlotIndex:   slotIdx,
		StackCount:  count,
		IsBound:     bound,
	}
	r.nextID++
	r.items[it.ID] = it
	return it.Clone()
}

func (r *memItemRepo) clearTemplate(charID int64, tid int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, it := range r.items {
		if it.CharacterID == charID && it.TemplateID == tid {
			delete(r.items, id)
		}
	}
}

func (r *memItemRepo) countTemplate(charID int64, tid int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, it := range r.items {
		if it.CharacterID == charID && it.TemplateID == tid {
			total += it.StackCount
		}
	}
	return total
}

func (r *memItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return it.Clone(), nil
}
func (r *memItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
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
func (r *memItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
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
func (r *memItemRepo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, errors.New("empty")
}
func (r *memItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *memItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.createErr != nil {
		return r.createErr
	}
	if it.ID == 0 {
		it.ID = r.nextID
		r.nextID++
	}
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *memItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.updateErr != nil {
		return r.updateErr
	}
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *memItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleteErr != nil {
		return r.deleteErr
	}
	delete(r.items, id)
	return nil
}
func (r *memItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *memItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *memItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.updateErr != nil {
		return r.updateErr
	}
	if it, ok := r.items[id]; ok {
		it.StackCount = stack
	}
	return nil
}
func (r *memItemRepo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.maxSlots > 0 && r.maxSlots < maxSlots {
		maxSlots = r.maxSlots
	}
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
func (r *memItemRepo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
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

type fakeStore struct {
	mu          sync.Mutex
	reserved    map[string]bool
	cleared     map[string]int
	reserveErr  error
	releaseErr  error
	releaseCall int
	onReserve   func()
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		reserved: map[string]bool{},
		cleared:  map[string]int{},
	}
}

func (f *fakeStore) key(cid int64, dungeon, day string) string {
	return dungeon + "|" + day
}

func (f *fakeStore) ReserveAutoDungeon(_ context.Context, cid int64, dungeon, day string) (bool, error) {
	f.mu.Lock()
	if f.reserveErr != nil {
		f.mu.Unlock()
		return false, f.reserveErr
	}
	k := f.key(cid, dungeon, day)
	if f.reserved[k] {
		f.mu.Unlock()
		return false, nil
	}
	f.reserved[k] = true
	hook := f.onReserve
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	return true, nil
}

func (f *fakeStore) ReleaseAutoDungeon(_ context.Context, cid int64, dungeon, day string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releaseCall++
	if f.releaseErr != nil {
		return false, f.releaseErr
	}
	k := f.key(cid, dungeon, day)
	if !f.reserved[k] {
		return false, nil
	}
	delete(f.reserved, k)
	return true, nil
}

func (f *fakeStore) HasClearedDungeon(_ context.Context, _ int64, dungeon string, minDifficulty int) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	maxDiff, ok := f.cleared[dungeon]
	if !ok {
		return false, nil
	}
	if minDifficulty <= 0 {
		return true, nil
	}
	return maxDiff >= minDifficulty, nil
}

type fakeRuns struct {
	active   map[int64]*dungeonrun.Run
	rewarded map[string]bool
}

func (r *fakeRuns) ActiveRunForChar(charID int64) (*dungeonrun.Run, bool) {
	run, ok := r.active[charID]
	return run, ok
}
func (r *fakeRuns) RewardedToday(_ context.Context, spec dungeonrun.DungeonSpec, charIDs []int64) ([]int64, error) {
	if r.rewarded[spec.Key] {
		return charIDs, nil
	}
	return nil, nil
}

type testEnv struct {
	ctx      context.Context
	now      time.Time
	char     *domainchar.Character
	charRepo *memCharRepo
	featRepo *memFeatRepo
	itemRepo *memItemRepo
	itemSvc  *appitem.Service
	store    *fakeStore
	runs     *fakeRuns
	svc      *Service
}

func newTestEnv(level int) *testEnv {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	c := newTestChar(100, level)
	c.SetBagSlotNum(1)
	charRepo := &memCharRepo{c: c}
	featRepo := newMemFeatRepo()
	itemRepo := newMemItemRepo(0)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	store := newFakeStore()
	runs := &fakeRuns{active: map[int64]*dungeonrun.Run{}, rewarded: map[string]bool{}}
	svc := NewService(featRepo, charRepo, store, runs, itemSvc, nil, nil)
	env := &testEnv{
		ctx:      context.Background(),
		now:      now,
		char:     c,
		charRepo: charRepo,
		featRepo: featRepo,
		itemRepo: itemRepo,
		itemSvc:  itemSvc,
		store:    store,
		runs:     runs,
		svc:      svc,
	}
	svc.SetClock(func() time.Time { return env.now })
	svc.SetRollFunc(func() float64 { return 0.99 })
	return env
}
