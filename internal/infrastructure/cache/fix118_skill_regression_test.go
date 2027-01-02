// FIX_118 Part B regression and concurrency tests for PlayerCache and CachedSkillRepository.
package cache

import (
	"context"
	"errors"
	"sync"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"
)

type copySkillRepo struct {
	*mockSkillRepo
	mu   sync.Mutex
	rows map[int64]skill.CharacterSkill
	hook func()
}

func (r *copySkillRepo) FindByCharacterID(_ context.Context, _ int64) ([]*skill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*skill.CharacterSkill, 0, len(r.rows))
	for _, v := range r.rows {
		c := v
		out = append(out, &c)
	}
	return out, nil
}

func (r *copySkillRepo) FindByCharacterAndSkill(_ context.Context, _ int64, sid int) (*skill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.rows {
		if v.SkillID == sid {
			c := v
			return &c, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *copySkillRepo) Update(_ context.Context, s *skill.CharacterSkill) error {
	r.mu.Lock()
	r.rows[s.ID] = *s
	h := r.hook
	r.hook = nil
	r.mu.Unlock()
	if h != nil {
		h()
	}
	return nil
}

type copyItemRepo struct {
	*mockItemRepo
	mu   sync.Mutex
	rows map[int64]item.Item
}

func (r *copyItemRepo) FindByID(_ context.Context, id int64) (*item.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.rows[id]; ok {
		c := *it.Clone()
		return &c, nil
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (r *copyItemRepo) FindByCharacterID(_ context.Context, _ int64) ([]*item.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*item.Item, 0, len(r.rows))
	for _, it := range r.rows {
		c := *it.Clone()
		out = append(out, &c)
	}
	return out, nil
}

func (r *copyItemRepo) Update(_ context.Context, it *item.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[it.ID] = *it.Clone()
	return nil
}

func setupFIX118SkillCache(t *testing.T) (*PlayerCache, *mockCharacterRepo, *copySkillRepo, *CachedSkillRepository) {
	t.Helper()
	c, cr, _, sr, _, _ := newTestPlayerCache(t)
	cr.characters[1] = &character.Character{ID: 1, Name: "T"}
	r := &copySkillRepo{
		mockSkillRepo: sr,
		rows: map[int64]skill.CharacterSkill{
			7: {ID: 7, CharacterID: 1, SkillID: 2245, Level: 1},
		},
	}
	c.skillRepo = r
	c.coldLoader.skillRepo = r
	if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	return c, cr, r, NewCachedSkillRepository(c, r)
}

func upgradeFIX118Skill(t *testing.T, repo *CachedSkillRepository, id, lvl int) {
	t.Helper()
	list, err := repo.FindByCharacterID(context.Background(), 1)
	if err != nil || len(list) == 0 {
		t.Fatalf("FindByCharacterID failed: list=%v err=%v", list, err)
	}
	list[0].SkillID = id
	list[0].Level = lvl
	if err := repo.Update(context.Background(), list[0]); err != nil {
		t.Fatal(err)
	}
}

func relogFIX118Skill(t *testing.T, c *PlayerCache, repo *CachedSkillRepository) int {
	t.Helper()
	_ = c.SaveAndEvict(context.Background(), 1)
	if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	list, err := repo.FindByCharacterID(context.Background(), 1)
	if err != nil || len(list) == 0 {
		t.Fatalf("FindByCharacterID after relog failed: list=%v err=%v", list, err)
	}
	return list[0].Level
}

func TestFIX118_SkillUpgradeDuringSave(t *testing.T) {
	c, _, r, repo := setupFIX118SkillCache(t)
	upgradeFIX118Skill(t, repo, 2248, 4)
	r.hook = func() {
		upgradeFIX118Skill(t, repo, 2249, 5)
	}
	if err := c.SavePlayer(context.Background(), 1); err != nil {
		t.Fatalf("SavePlayer err = %v", err)
	}
	got := relogFIX118Skill(t, c, repo)
	if got != 5 {
		t.Fatalf("level after relog = %d, want 5", got)
	}
}

func TestFIX118_SkillCharSaveFailsOnEvict(t *testing.T) {
	c, cr, _, repo := setupFIX118SkillCache(t)
	upgradeFIX118Skill(t, repo, 2249, 5)
	d := c.GetPlayer(1)
	d.SetCharacter(&character.Character{ID: 1, Name: "T"})
	cr.updateErr = errors.New("boom")

	if err := c.SaveAndEvict(context.Background(), 1); err == nil {
		t.Fatal("expected SaveAndEvict error when character save fails")
	}
	if !c.HasPlayer(1) {
		t.Fatal("session must remain cached when SaveAndEvict fails")
	}
	cr.updateErr = nil
	if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	list, err := repo.FindByCharacterID(context.Background(), 1)
	if err != nil || len(list) == 0 {
		t.Fatalf("FindByCharacterID err=%v list=%v", err, list)
	}
	if list[0].Level != 5 {
		t.Fatalf("level after relog = %d, want 5", list[0].Level)
	}
}

func TestFIX118_PendingEvictRetriedAndCleared(t *testing.T) {
	c, cr, r, repo := setupFIX118SkillCache(t)
	upgradeFIX118Skill(t, repo, 2249, 5)
	c.GetPlayer(1).SetCharacter(&character.Character{ID: 1, Name: "T"})
	cr.updateErr = errors.New("temp db error")

	if err := c.SaveAndEvict(context.Background(), 1); err == nil {
		t.Fatal("expected error on SaveAndEvict")
	}
	if !c.HasPlayer(1) {
		t.Fatal("expected player to stay cached while pending evict")
	}
	r.mu.Lock()
	dbLv := r.rows[7].Level
	r.mu.Unlock()
	if dbLv != 5 {
		t.Fatalf("skill should still have persisted even when char save failed: dbLv=%d", dbLv)
	}

	cr.updateErr = nil
	stats, err := c.SaveAllDirty(context.Background())
	if err != nil {
		t.Fatalf("SaveAllDirty err = %v", err)
	}
	if stats.SavedCount != 1 {
		t.Fatalf("expected SavedCount=1, got %+v", stats)
	}
	if c.HasPlayer(1) {
		t.Fatal("expected pending-evict session evicted after retry succeeded")
	}
}

func TestFIX118_ReloginDuringSaveCancelsEvict(t *testing.T) {
	c, _, r, repo := setupFIX118SkillCache(t)
	upgradeFIX118Skill(t, repo, 2249, 5)
	r.hook = func() {
		if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
			t.Errorf("LoadPlayer mid-save err = %v", err)
		}
	}
	if err := c.SaveAndEvict(context.Background(), 1); err != nil {
		t.Fatalf("SaveAndEvict err = %v", err)
	}
	if !c.HasPlayer(1) {
		t.Fatal("re-login during SaveAndEvict must keep session alive")
	}
}

func TestFIX118_SkillStaleRowLookup(t *testing.T) {
	_, _, _, repo := setupFIX118SkillCache(t)
	upgradeFIX118Skill(t, repo, 2249, 5)
	s, err := repo.FindByCharacterAndSkill(context.Background(), 1, 2245)
	if s != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("lookup of stale Lv1 id while Lv5 is cached returned (%+v, %v), want (nil, ErrNotFound)", s, err)
	}
	has, err := repo.HasSkill(context.Background(), 1, 2245)
	if err != nil || has {
		t.Fatalf("HasSkill(stale Lv1) = (%v, %v), want (false, nil)", has, err)
	}
	slot := 2
	sSlot, err := repo.FindBySlot(context.Background(), 1, slot)
	if sSlot != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("FindBySlot miss while online = (%+v, %v), want (nil, ErrNotFound)", sSlot, err)
	}
}

func TestFIX118_ConcurrentSkillAndItemSaveRace(t *testing.T) {
	c, cr, r, skillRepo := setupFIX118SkillCache(t)
	ir := &copyItemRepo{
		mockItemRepo: newMockItemRepo(),
		rows: map[int64]item.Item{
			100: {ID: 100, CharacterID: 1, TemplateID: 5834, StackCount: 1, SlotType: item.SlotTypeBag, SlotIndex: 0},
		},
	}
	c.itemRepo = ir
	c.GetPlayer(1).AddItemWithoutDirty(&item.Item{
		ID: 100, CharacterID: 1, TemplateID: 5834, StackCount: 1, SlotType: item.SlotTypeBag, SlotIndex: 0,
	})
	itemRepo := NewCachedItemRepository(c, ir)
	cr.characters[1] = &character.Character{ID: 1, Name: "T"}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for lvl := 1; lvl <= 30; lvl++ {
			sk := &skill.CharacterSkill{ID: 7, CharacterID: 1, SkillID: 2245 + lvl, Level: lvl}
			if err := skillRepo.Update(context.Background(), sk); err != nil {
				t.Errorf("skill Update err = %v", err)
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for cnt := 1; cnt <= 30; cnt++ {
			if err := itemRepo.UpdateStack(context.Background(), 100, cnt); err != nil {
				t.Errorf("item UpdateStack err = %v", err)
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 15; i++ {
			_, _ = c.SaveAllDirty(context.Background())
		}
	}()
	wg.Wait()

	if err := c.SaveAndEvict(context.Background(), 1); err != nil {
		t.Fatalf("SaveAndEvict err = %v", err)
	}
	r.mu.Lock()
	gotSkillLv := r.rows[7].Level
	r.mu.Unlock()
	ir.mu.Lock()
	gotItemStack := ir.rows[100].StackCount
	ir.mu.Unlock()
	if gotSkillLv != 30 {
		t.Fatalf("final persisted skill level = %d, want 30", gotSkillLv)
	}
	if gotItemStack != 30 {
		t.Fatalf("final persisted item stack = %d, want 30", gotItemStack)
	}
}
