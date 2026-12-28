// FIX_86 Part B.2 tests for Tet wild encounter drops.
package combat

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appfestival "mcgame-server/internal/application/festival"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domcombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type tetDropRateStub struct {
	dropMult  float64
	questMult int
}

func (r tetDropRateStub) ExpMultiplier() float64       { return 1 }
func (r tetDropRateStub) DropMultiplier() float64      { return r.dropMult }
func (r tetDropRateStub) GoldMultiplier() float64      { return 1 }
func (r tetDropRateStub) QuestDropMultiplier() int     { return r.questMult }
func (r tetDropRateStub) PetExpShareRatio() float64    { return 0.5 }
func (r tetDropRateStub) PetCatchRates() PetCatchRateConfig {
	return DefaultPetCatchRateConfig()
}

type tetDropItemRepo struct {
	items   map[int64]*domainitem.Item
	nextID  int64
	failAdd bool
	adds    int
}

func newTetDropItemRepo() *tetDropItemRepo {
	return &tetDropItemRepo{items: make(map[int64]*domainitem.Item), nextID: 1}
}

func (r *tetDropItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	it, ok := r.items[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *it
	return &cp, nil
}
func (r *tetDropItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *tetDropItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *tetDropItemRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *tetDropItemRepo) FindBySlot(_ context.Context, charID int64, slotType domainitem.SlotType, slotIndex int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType && it.SlotIndex == slotIndex {
			cp := *it
			return &cp, nil
		}
	}
	return nil, errors.New("not found")
}
func (r *tetDropItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	if r.failAdd {
		return errors.New("db write failed")
	}
	r.adds++
	it.ID = r.nextID
	r.nextID++
	cp := *it
	r.items[cp.ID] = &cp
	return nil
}
func (r *tetDropItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	cp := *it
	r.items[cp.ID] = &cp
	return nil
}
func (r *tetDropItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *tetDropItemRepo) DeleteByCharacterID(_ context.Context, charID int64) error {
	for id, it := range r.items {
		if it.CharacterID == charID {
			delete(r.items, id)
		}
	}
	return nil
}
func (r *tetDropItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	if it, ok := r.items[id]; ok {
		it.StackCount = count
	}
	return nil
}
func (r *tetDropItemRepo) MoveItem(_ context.Context, itemID int64, slotType domainitem.SlotType, slotIndex int) error {
	if it, ok := r.items[itemID]; ok {
		it.SlotType = slotType
		it.SlotIndex = slotIndex
	}
	return nil
}
func (r *tetDropItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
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
func (r *tetDropItemRepo) CountBySlotType(_ context.Context, charID int64, slotType domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			n++
		}
	}
	return n, nil
}

type tetDropCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *tetDropCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	c, ok := r.chars[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *c
	return &cp, nil
}
func (r *tetDropCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *tetDropCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *tetDropCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, errors.New("not found")
}
func (r *tetDropCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.chars[cp.ID] = &cp
	return nil
}
func (r *tetDropCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.chars[cp.ID] = &cp
	return nil
}
func (r *tetDropCharRepo) Delete(_ context.Context, _ int64) error          { return nil }
func (r *tetDropCharRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }
func (r *tetDropCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *tetDropCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *tetDropCharRepo) SpendVigor(_ context.Context, _ int64, _ int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func newTetDropTestService(t *testing.T, now time.Time) (*Service, *tetDropItemRepo, *tetDropCharRepo) {
	t.Helper()
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	rawItems := make([]json.RawMessage, 0, 5)
	for _, id := range []int{1161, 1162, 1163, 1164, 1288} {
		b, _ := json.Marshal(models.ItemTemplateTemplate{ID: int64(id), Type: 508, Kind: 5, StackMax: 99999})
		rawItems = append(rawItems, b)
	}
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, rawItems)

	itemRepo := newTetDropItemRepo()
	charRepo := &tetDropCharRepo{chars: map[int64]*domainchar.Character{}}
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)

	svc := NewService(nil, nil, nil, charRepo, nil, nil, logger)
	svc.SetGameDataManager(gd)
	svc.SetItemService(itemSvc)
	svc.SetNowFunc(func() time.Time { return now })
	svc.SetTetDropConfig(appfestival.DefaultTetConfig())
	svc.SetTetDropRandFunc(func(_ int) int { return 0 })
	return svc, itemRepo, charRepo
}

func newTetWildBattle(wild bool, enemyID int64, enemyAlive bool, players ...*domcombat.Participant) *domcombat.Battle {
	b := domcombat.NewBattle(domcombat.BattleTypePVE, 40)
	b.IsWildEncounter = wild
	for _, p := range players {
		b.AddParticipant(p)
	}
	b.AddParticipant(&domcombat.Participant{
		ID: "e1", Side: domcombat.SideEnemy, IsNPC: true,
		EntityType: domcombat.ParticipantTypeCreature, EntityID: enemyID,
		IsAlive: enemyAlive, MaxHP: 100,
	})
	return b
}

func TestFIX86B_DropsWithoutNormalLootTableAndAggregatesBoundQuestBag(t *testing.T) {
	now := time.Date(2027, 2, 1, 12, 0, 0, 0, gametime.ICT)
	svc, itemRepo, charRepo := newTetDropTestService(t, now)
	c := domainchar.NewCharacter(uuid.New(), "P1", 1, 1)
	c.ID, c.Level, c.BagSlotNum = 1, 30, 30
	_ = charRepo.Create(context.Background(), c)

	p := &domcombat.Participant{ID: "1", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 1, Level: 30, IsAlive: true}
	battle := newTetWildBattle(true, 43, false, p)
	battle.AddParticipant(&domcombat.Participant{ID: "e2", Side: domcombat.SideEnemy, IsNPC: true, EntityType: domcombat.ParticipantTypeCreature, EntityID: 43, IsAlive: false, MaxHP: 100})
	result := &domcombat.BattleResult{WinnerSide: domcombat.SidePlayer}

	svc.ApplyItemDrops(context.Background(), battle, result)
	svc.ApplyTetFestivalDrops(context.Background(), battle, result)

	if itemRepo.adds != 5 {
		t.Fatalf("expected 5 aggregated AddItemToSlot calls (4 letters + candy), got %d", itemRepo.adds)
	}
	if len(result.ItemRewards) != 5 {
		t.Fatalf("expected 5 item rewards, got %d", len(result.ItemRewards))
	}
	for _, dr := range result.ItemRewards {
		if !dr.Bound || dr.StackCount != 2 {
			t.Fatalf("expected bound qty=2 for template %d, got bound=%v qty=%d", dr.TemplateID, dr.Bound, dr.StackCount)
		}
	}
	for _, it := range itemRepo.items {
		if it.SlotType != domainitem.SlotTypeQuestBag || !it.IsBound || it.StackCount != 2 {
			t.Fatalf("unexpected persisted item: %+v", it)
		}
	}
	if len(result.CharacterReward(1).ItemRewards) != 5 {
		t.Fatalf("expected 5 per-character rewards, got %d", len(result.CharacterReward(1).ItemRewards))
	}
}

func TestFIX86B_NoDropGuards(t *testing.T) {
	openTime := time.Date(2027, 2, 1, 12, 0, 0, 0, gametime.ICT)
	cases := []struct {
		name       string
		now        time.Time
		wild       bool
		winner     domcombat.Side
		enemyAlive bool
	}{
		{"before_start", time.Date(2027, 1, 29, 23, 59, 59, 0, gametime.ICT), true, domcombat.SidePlayer, false},
		{"at_drop_end", time.Date(2027, 2, 21, 0, 0, 0, 0, gametime.ICT), true, domcombat.SidePlayer, false},
		{"enemy_won", openTime, true, domcombat.SideEnemy, false},
		{"enemy_alive", openTime, true, domcombat.SidePlayer, true},
		{"not_wild", openTime, false, domcombat.SidePlayer, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, itemRepo, charRepo := newTetDropTestService(t, tc.now)
			c := domainchar.NewCharacter(uuid.New(), "P1", 1, 1)
			c.ID, c.Level, c.BagSlotNum = 1, 50, 30
			_ = charRepo.Create(context.Background(), c)
			p := &domcombat.Participant{ID: "1", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 1, Level: 50, IsAlive: true}
			battle := newTetWildBattle(tc.wild, 43, tc.enemyAlive, p)
			result := &domcombat.BattleResult{WinnerSide: tc.winner}
			svc.ApplyTetFestivalDrops(context.Background(), battle, result)
			if len(result.ItemRewards) != 0 || len(itemRepo.items) != 0 {
				t.Fatalf("expected zero drops for %s, got rewards=%d items=%d", tc.name, len(result.ItemRewards), len(itemRepo.items))
			}
		})
	}
}

func TestFIX86B_IgnoresServerDropAndQuestMultipliers(t *testing.T) {
	now := time.Date(2027, 2, 5, 10, 0, 0, 0, gametime.ICT)
	run := func(dropMult float64, questMult int) int {
		svc, _, charRepo := newTetDropTestService(t, now)
		svc.SetRateProvider(tetDropRateStub{dropMult: dropMult, questMult: questMult})
		rolls := []int{299, 300, 299, 100, 4999}
		idx := 0
		svc.SetTetDropRandFunc(func(n int) int {
			if n <= 1 || idx >= len(rolls) {
				return 0
			}
			v := rolls[idx]
			idx++
			return v % n
		})
		c := domainchar.NewCharacter(uuid.New(), "P1", 1, 1)
		c.ID, c.Level, c.BagSlotNum = 1, 40, 30
		_ = charRepo.Create(context.Background(), c)
		p := &domcombat.Participant{ID: "1", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 1, Level: 40, IsAlive: true}
		battle := newTetWildBattle(true, 5, false, p)
		result := &domcombat.BattleResult{WinnerSide: domcombat.SidePlayer}
		svc.ApplyTetFestivalDrops(context.Background(), battle, result)
		return len(result.ItemRewards)
	}
	zero := run(0, 1)
	ten := run(10, 10)
	if zero != 3 || ten != 3 {
		t.Fatalf("expected drop count 3 regardless of multipliers, got zero=%d ten=%d", zero, ten)
	}
}

func TestFIX86B_PartyDeadAndUnderLevelExcluded(t *testing.T) {
	now := time.Date(2027, 2, 5, 10, 0, 0, 0, gametime.ICT)
	svc, _, charRepo := newTetDropTestService(t, now)
	for _, spec := range []struct {
		id int64
		lv int
	}{{1, 50}, {2, 9}, {3, 24}, {4, 50}} {
		c := domainchar.NewCharacter(uuid.New(), "P", 1, 1)
		c.ID, c.Level, c.BagSlotNum = spec.id, spec.lv, 30
		_ = charRepo.Create(context.Background(), c)
	}
	dead := &domcombat.Participant{ID: "1", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 1, Level: 50, IsAlive: false}
	lv9 := &domcombat.Participant{ID: "2", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 2, Level: 9, IsAlive: true}
	lv24 := &domcombat.Participant{ID: "3", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 3, Level: 24, IsAlive: true}
	lv50 := &domcombat.Participant{ID: "4", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 4, Level: 50, IsAlive: true}

	battle := newTetWildBattle(true, 43, false, dead, lv9, lv24, lv50)
	result := &domcombat.BattleResult{WinnerSide: domcombat.SidePlayer}
	svc.ApplyTetFestivalDrops(context.Background(), battle, result)

	for _, dr := range result.ItemRewards {
		if dr.CharacterID == 1 || dr.CharacterID == 2 {
			t.Fatalf("dead or lv9 player must not receive drops: %+v", dr)
		}
		if dr.TemplateID == appfestival.TetItemCandy && dr.CharacterID == 3 {
			t.Fatalf("lv24 player must not receive candy: %+v", dr)
		}
	}
	if result.CharacterReward(4) == nil || len(result.CharacterReward(4).ItemRewards) != 1 || result.CharacterReward(4).ItemRewards[0].TemplateID != appfestival.TetItemCandy {
		t.Fatalf("expected lv50 player to receive candy, got %+v", result.CharacterReward(4))
	}
}

func TestFIX86B_AddItemErrorDoesNotPanic(t *testing.T) {
	now := time.Date(2027, 2, 5, 10, 0, 0, 0, gametime.ICT)
	svc, itemRepo, charRepo := newTetDropTestService(t, now)
	itemRepo.failAdd = true
	c := domainchar.NewCharacter(uuid.New(), "P1", 1, 1)
	c.ID, c.Level, c.BagSlotNum = 1, 50, 30
	_ = charRepo.Create(context.Background(), c)
	p := &domcombat.Participant{ID: "1", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter, EntityID: 1, Level: 50, IsAlive: true}
	battle := newTetWildBattle(true, 43, false, p)
	result := &domcombat.BattleResult{WinnerSide: domcombat.SidePlayer}
	svc.ApplyTetFestivalDrops(context.Background(), battle, result)
	if len(result.ItemRewards) != 0 {
		t.Fatalf("expected 0 recorded drops on write error, got %d", len(result.ItemRewards))
	}
}
