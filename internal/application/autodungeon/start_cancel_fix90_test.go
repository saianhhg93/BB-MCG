// FIX_90 Part C tests: all 8 Start checks, rollback on every failure step, concurrency, and active/waiting Cancel.
package autodungeon

import (
	"context"
	"errors"
	"sync"
	"testing"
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
	defer f.mu.Unlock()
	if f.reserveErr != nil {
		return false, f.reserveErr
	}
	k := f.key(cid, dungeon, day)
	if f.reserved[k] {
		return false, nil
	}
	f.reserved[k] = true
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

func TestFix90C_StartChecks1To8(t *testing.T) {
	env := newTestEnv(120)
	day := gametime.DayKey(env.now)
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 3, false)
	env.itemRepo.addItem(env.char.ID, 3444, domainitem.SlotTypeBag, 1, 2, false)
	env.itemRepo.addItem(env.char.ID, 293, domainitem.SlotTypeBag, 2, 2, false)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.HutMauKey] = 1
	env.store.cleared[dungeonrun.DesertTreasureKey] = 1

	for _, tid := range []int{13, 14, 15} {
		res := env.svc.Start(env.ctx, env.char.ID, tid)
		if res.OK || res.Message != "Phụ bản này chưa mở." {
			t.Fatalf("tid %d must reject unopened: %#v", tid, res)
		}
	}
	for _, tid := range []int{5, 6, 8, 9} {
		res := env.svc.Start(env.ctx, env.char.ID, tid)
		if res.OK || res.Message != "Phụ bản này hiện chỉ có độ Dễ." {
			t.Fatalf("tid %d must reject non-easy: %#v", tid, res)
		}
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 999); res.OK || res.Message == "" {
		t.Fatalf("unknown tid must reject: %#v", res)
	}

	env.charRepo.c.Level = 119
	if res := env.svc.Start(env.ctx, env.char.ID, 10); res.OK {
		t.Fatalf("level 119 must fail min level 120 for quy_hut_mau: %#v", res)
	}
	env.charRepo.c.Level = 120

	env.runs.active[env.char.ID] = &dungeonrun.Run{ID: 1, Dungeon: dungeonrun.MeHuyenKey}
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("active dungeon run must block auto start: %#v", res)
	}
	delete(env.runs.active, env.char.ID)

	if res := env.svc.Start(env.ctx, env.char.ID, 12); res.OK {
		t.Fatalf("cleared diff 1 must not allow diff 3: %#v", res)
	}

	if res := env.svc.Start(env.ctx, env.char.ID, 10); !res.OK {
		t.Fatalf("valid start tid 10 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 11); res.OK {
		t.Fatalf("duplicate dungeon key (quy_hut_mau diff 2 while diff 1 active) must fail: %#v", res)
	}
	if env.itemRepo.countTemplate(env.char.ID, 3444) != 1 {
		t.Fatalf("rejected duplicate must not take ticket 3444, left=%d", env.itemRepo.countTemplate(env.char.ID, 3444))
	}

	seedState(t, env.featRepo, env.char.ID, &State{Day: day, StartedToday: DailyStartLimit})
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("6th start in day must be rejected: %#v", res)
	}
	seedState(t, env.featRepo, env.char.ID, &State{Day: day})

	env.runs.rewarded[dungeonrun.MeHuyenKey] = true
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("already rewarded today must reject: %#v", res)
	}
	delete(env.runs.rewarded, dungeonrun.MeHuyenKey)

	if res := env.svc.Start(env.ctx, env.char.ID, 2); !res.OK {
		t.Fatalf("first desert treasure auto start failed: %#v", res)
	}
	seedState(t, env.featRepo, env.char.ID, &State{Day: day})
	if res := env.svc.Start(env.ctx, env.char.ID, 2); res.OK {
		t.Fatalf("second desert treasure auto start same day must be rejected by reservation: %#v", res)
	}

	env.charRepo.c.MoneyBind = 1000
	env.charRepo.c.Money = 1000
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("insufficient silver must fail: %#v", res)
	}

	env.charRepo.c.MoneyBind = 500000
	env.charRepo.c.Level = 99
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("level 99 with no book 3630 must fail: %#v", res)
	}
	if env.itemRepo.countTemplate(env.char.ID, 3018) != 3 {
		t.Fatalf("failed starts must not consume ticket 3018")
	}
	if env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("failed starts must not leave reservation for me_huyen")
	}
}

func TestFix90C_StartRollbackAndConcurrency(t *testing.T) {
	env := newTestEnv(99)
	day := gametime.DayKey(env.now)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeQuestBag, 0, 1, false)
	env.itemRepo.addItem(env.char.ID, BookTemplateID, domainitem.SlotTypeBag, 0, 1, false)
	env.charRepo.c.MoneyBind = 60000
	env.charRepo.c.Money = 100000

	env.store.reserveErr = errors.New("reserve fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 1 {
		t.Fatalf("reserve fail must not mutate items: %#v", res)
	}
	env.store.reserveErr = nil

	env.itemRepo.deleteErr = errors.New("ticket take fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("item take fail must release reservation: %#v", res)
	}
	env.itemRepo.deleteErr = nil

	env.charRepo.updateErr = errors.New("silver fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 1 || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("silver update fail must restore ticket, book, and release reservation: %#v", res)
	}
	env.charRepo.updateErr = nil

	env.featRepo.upsertErr = errors.New("save fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.charRepo.c.MoneyBind != 60000 || env.charRepo.c.Money != 100000 || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 1 || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("saveState fail must restore silver, ticket, book, and reservation: %#v mb=%d m=%d", res, env.charRepo.c.MoneyBind, env.charRepo.c.Money)
	}
	env.featRepo.upsertErr = nil

	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if env.svc.Start(env.ctx, env.char.ID, 1).OK {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent Start must succeed once, got %d", wins)
	}
	if env.charRepo.c.MoneyBind != 0 || env.charRepo.c.Money != 60000 {
		t.Fatalf("silver must deduct MoneyBind first once: mb=%d m=%d", env.charRepo.c.MoneyBind, env.charRepo.c.Money)
	}
}

func TestFix90C_CancelActiveAndWaiting(t *testing.T) {
	env := newTestEnv(120)
	day := gametime.DayKey(env.now)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.DiTichKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 2, false)
	env.itemRepo.addItem(env.char.ID, 6104, domainitem.SlotTypeBag, 1, 2, false)
	env.charRepo.c.MoneyBind = 60000
	env.charRepo.c.Money = 500000

	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("start tid 1 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 16); !res.OK {
		t.Fatalf("start tid 16 queued failed: %#v", res)
	}

	env.now = env.now.Add(179 * time.Second)
	env.featRepo.upsertErr = errors.New("save down")
	if res := env.svc.Cancel(env.ctx, env.char.ID, 1); res.OK || env.charRepo.c.Experience != 0 {
		t.Fatalf("cancel save failure must pay 0 exp: %#v exp=%d", res, env.charRepo.c.Experience)
	}
	env.featRepo.upsertErr = nil

	env.itemRepo.maxSlots = 2
	env.itemRepo.addItem(env.char.ID, 9999, domainitem.SlotTypeBag, 2, 1, true)
	if res := env.svc.Cancel(env.ctx, env.char.ID, 16); res.OK {
		t.Fatalf("cancel waiting with full bag must fail: %#v", res)
	}
	env.itemRepo.maxSlots = 0

	stBefore, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
	wantHalfExp := stBefore.Active.Reward.Exp * 3 / 6
	env.now = env.now.Add(7 * time.Minute)
	cRes := env.svc.Cancel(env.ctx, env.char.ID, 1)
	if !cRes.OK || cRes.ExpGained != wantHalfExp {
		t.Fatalf("cancel active mid-run exp=%d, want %d: %#v", cRes.ExpGained, wantHalfExp, cRes)
	}
	if !env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("active cancel must NOT release daily reservation")
	}
	if dup := env.svc.Cancel(env.ctx, env.char.ID, 1); dup.OK || dup.ExpGained != 0 {
		t.Fatalf("double active cancel must not grant exp twice: %#v", dup)
	}

	env2 := newTestEnv(120)
	env2.store.cleared[dungeonrun.MeHuyenKey] = 1
	env2.store.cleared[dungeonrun.DiTichKey] = 1
	env2.itemRepo.addItem(env2.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env2.itemRepo.addItem(env2.char.ID, 6104, domainitem.SlotTypeBag, 1, 1, false)
	env2.charRepo.c.MoneyBind = 150000
	env2.charRepo.c.Money = 300000
	if !env2.svc.Start(env2.ctx, env2.char.ID, 1).OK {
		t.Fatalf("env2 start tid 1 failed")
	}
	if !env2.svc.Start(env2.ctx, env2.char.ID, 16).OK {
		t.Fatalf("env2 start tid 16 failed")
	}
	wRes := env2.svc.Cancel(env2.ctx, env2.char.ID, 16)
	if !wRes.OK || !wRes.Refunded {
		t.Fatalf("waiting cancel failed: %#v", wRes)
	}
	if env2.charRepo.c.MoneyBind != 50000 || env2.charRepo.c.Money != 300000 {
		t.Fatalf("waiting cancel must refund exact split (50k bind + 150k normal): mb=%d m=%d", env2.charRepo.c.MoneyBind, env2.charRepo.c.Money)
	}
	if env2.itemRepo.countTemplate(env2.char.ID, 6104) != 1 {
		t.Fatalf("waiting cancel must refund ticket 6104")
	}
	stAfter, _, _ := env2.svc.loadState(env2.ctx, env2.char.ID, env2.now)
	if stAfter.FreeUsed != 1 || stAfter.StartedToday != 1 {
		t.Fatalf("waiting cancel same day must refund free quota and startedToday: %#v", stAfter)
	}
}
