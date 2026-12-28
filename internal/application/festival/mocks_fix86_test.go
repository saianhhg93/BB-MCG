// Shared in-memory test doubles and fixtures for FIX_86 festival tests.
package festival

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type tetTestCharRepo struct {
	mu       sync.Mutex
	chars    map[int64]*domainchar.Character
	failUpd  bool
	onUpdate func()
}

func (r *tetTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.chars[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *c
	return &cp, nil
}
func (r *tetTestCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *tetTestCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *tetTestCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, errors.New("not found")
}
func (r *tetTestCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.chars[cp.ID] = &cp
	return nil
}
func (r *tetTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.onUpdate != nil {
		r.onUpdate()
	}
	if r.failUpd {
		return errors.New("char update failed")
	}
	cp := *c
	r.chars[cp.ID] = &cp
	return nil
}
func (r *tetTestCharRepo) Delete(_ context.Context, _ int64) error                { return nil }
func (r *tetTestCharRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }
func (r *tetTestCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *tetTestCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *tetTestCharRepo) SpendVigor(_ context.Context, _ int64, _ int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type tetTestItemRepo struct {
	mu            sync.Mutex
	items         map[int64]*domainitem.Item
	nextID        int64
	failAdd       bool
	failCreateAll bool
	failDelete    bool
}

func newTetTestItemRepo() *tetTestItemRepo {
	return &tetTestItemRepo{items: make(map[int64]*domainitem.Item), nextID: 1}
}
func (r *tetTestItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *it
	return &cp, nil
}
func (r *tetTestItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *tetTestItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *tetTestItemRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *tetTestItemRepo) FindBySlot(_ context.Context, charID int64, slotType domainitem.SlotType, slotIndex int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType && it.SlotIndex == slotIndex {
			cp := *it
			return &cp, nil
		}
	}
	return nil, errors.New("not found")
}
func (r *tetTestItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failCreateAll {
		return errors.New("create failed")
	}
	if r.failAdd && it.SlotType == domainitem.SlotTypeBag {
		return errors.New("give failed")
	}
	it.ID = r.nextID
	r.nextID++
	cp := *it
	r.items[cp.ID] = &cp
	return nil
}
func (r *tetTestItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *it
	r.items[cp.ID] = &cp
	return nil
}
func (r *tetTestItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failDelete {
		r.failDelete = false
		return errors.New("delete failed")
	}
	delete(r.items, id)
	return nil
}
func (r *tetTestItemRepo) DeleteByCharacterID(_ context.Context, charID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, it := range r.items {
		if it.CharacterID == charID {
			delete(r.items, id)
		}
	}
	return nil
}
func (r *tetTestItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.items[id]; ok {
		it.StackCount = count
	}
	return nil
}
func (r *tetTestItemRepo) MoveItem(_ context.Context, id int64, slotType domainitem.SlotType, slotIndex int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.items[id]; ok {
		it.SlotType = slotType
		it.SlotIndex = slotIndex
	}
	return nil
}
func (r *tetTestItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	used := make(map[int]bool)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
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
func (r *tetTestItemRepo) CountBySlotType(_ context.Context, charID int64, slotType domainitem.SlotType) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			n++
		}
	}
	return n, nil
}

type tetCounterKey struct {
	charID int64
	itemID int
	day    string
}

type tetTestLimiter struct {
	mu      sync.Mutex
	counts  map[tetCounterKey]int
	failErr error
	refunds int
}

func newTetTestLimiter() *tetTestLimiter {
	return &tetTestLimiter{counts: make(map[tetCounterKey]int)}
}
func (l *tetTestLimiter) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failErr != nil {
		return false, l.failErr
	}
	k := tetCounterKey{charID: charID, itemID: itemID, day: day.Format("2006-01-02")}
	if l.counts[k] >= limit {
		return false, nil
	}
	l.counts[k]++
	return true, nil
}
func (l *tetTestLimiter) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refunds++
	k := tetCounterKey{charID: charID, itemID: itemID, day: day.Format("2006-01-02")}
	l.counts[k] -= amount
	if l.counts[k] < 0 {
		l.counts[k] = 0
	}
	return nil
}

type tetTestSaver struct {
	failErr error
	calls   int
}

func (s *tetTestSaver) SavePlayer(_ context.Context, _ int64) error {
	s.calls++
	return s.failErr
}

func newTetServiceEnv(t *testing.T, level int, now time.Time) (*Service, *tetTestCharRepo, *tetTestItemRepo, *tetTestLimiter, *tetTestSaver) {
	t.Helper()
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	quests := []models.QuestTemplate{
		{ID: 1686, Name: "Lì Xì", Type: 6, Gender: 2, MinLevel: 25, MaxLevel: 34, MoneyNum: 500, MoneyType: 1},
		{ID: 1687, Name: "Lì Xì", Type: 6, Gender: 2, MinLevel: 35, MaxLevel: 44, MoneyNum: 700, MoneyType: 3},
		{ID: 1688, Name: "Lì Xì", Type: 6, Gender: 2, MinLevel: 45, MaxLevel: 54, MoneyNum: 1000, MoneyType: 3},
		{ID: 1689, Name: "Đại Hồng Bao", Type: 6, Gender: 2, MinLevel: 55, MaxLevel: 160, MoneyNum: 1500, MoneyType: 3},
		{ID: 1691, Name: "Chữ 2", Type: 6, Gender: 2, MinLevel: 10, MaxLevel: 160},
		{ID: 1692, Name: "Chữ 3", Type: 6, Gender: 2, MinLevel: 10, MaxLevel: 160},
		{ID: 1693, Name: "Chữ 4", Type: 6, Gender: 2, MinLevel: 10, MaxLevel: 160},
		{ID: 1762, Name: "Kẹo", Type: 6, Gender: 2, MinLevel: 25, MaxLevel: 34, AwardExpRe: 30000},
		{ID: 1763, Name: "Kẹo", Type: 6, Gender: 2, MinLevel: 35, MaxLevel: 44, AwardExpRe: 50000},
		{ID: 1764, Name: "Kẹo", Type: 6, Gender: 2, MinLevel: 45, MaxLevel: 54, AwardExpRe: 80000},
		{ID: 1765, Name: "Kẹo", Type: 6, Gender: 2, MinLevel: 55, MaxLevel: 160, AwardExpRe: 100000},
	}
	rawQ := make([]json.RawMessage, 0, len(quests))
	for _, q := range quests {
		b, _ := json.Marshal(q)
		rawQ = append(rawQ, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQ)

	items := []models.ItemTemplateTemplate{
		{ID: 731, Name: "Đông Huyền Lệnh Kỳ", Type: 550, Kind: 5, StackMax: 99999},
		{ID: 1158, Name: "Túi Quà Hai Chữ", Type: 550, Kind: 5, StackMax: 99999},
		{ID: 1159, Name: "Túi Quà Ba Chữ", Type: 550, Kind: 5, StackMax: 99999},
		{ID: 1160, Name: "Túi Quà Toàn Chữ", Type: 550, Kind: 5, StackMax: 99999},
		{ID: 1161, Name: "Mới", Type: 508, Kind: 5, StackMax: 99999},
		{ID: 1162, Name: "Năm", Type: 508, Kind: 5, StackMax: 99999},
		{ID: 1163, Name: "Vui", Type: 508, Kind: 5, StackMax: 99999},
		{ID: 1164, Name: "Vẻ", Type: 508, Kind: 5, StackMax: 99999},
		{ID: 1288, Name: "Kẹo Ngưu Ngưu", Type: 508, Kind: 5, StackMax: 99999},
	}
	rawI := make([]json.RawMessage, 0, len(items))
	for _, it := range items {
		b, _ := json.Marshal(it)
		rawI = append(rawI, b)
	}
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, rawI)

	char := domainchar.NewCharacter(uuid.New(), "TetTester", 1, 1)
	char.ID, char.Level, char.MapID, char.BagSlotNum = 1, level, TetEnvoyMapID, 30
	charRepo := &tetTestCharRepo{chars: map[int64]*domainchar.Character{1: char}}
	itemRepo := newTetTestItemRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	limiter := newTetTestLimiter()
	saver := &tetTestSaver{}
	svc := NewService(charRepo, itemSvc, nil, gd, limiter, saver, DefaultTetConfig(), logger)
	svc.SetNowFunc(func() time.Time { return now })
	return svc, charRepo, itemRepo, limiter, saver
}

func seedQuestItem(t *testing.T, itemRepo *tetTestItemRepo, charID int64, tid, qty, slot int) {
	t.Helper()
	err := itemRepo.Create(context.Background(), &domainitem.Item{
		CharacterID: charID, TemplateID: tid, ItemType: domainitem.ItemTypeQuest,
		SlotType: domainitem.SlotTypeQuestBag, SlotIndex: slot, StackCount: qty, IsBound: true,
	})
	if err != nil {
		t.Fatalf("seed item %d: %v", tid, err)
	}
}

func countQuestItem(itemRepo *tetTestItemRepo, charID int64, tid int) int {
	total := 0
	for _, it := range itemRepo.items {
		if it.CharacterID == charID && it.SlotType == domainitem.SlotTypeQuestBag && it.TemplateID == tid {
			total += it.StackCount
		}
	}
	return total
}
