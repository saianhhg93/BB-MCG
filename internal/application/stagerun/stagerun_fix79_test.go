// Part A tests for stagerun: state store error safety, concurrency, pending rewards, restart persistence, and K1/K2 formations.
package stagerun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type memFeatureRepo struct {
	mu      sync.Mutex
	states  map[int64]map[string]*domainfeature.CharacterFeatureState
	listErr error
	saveErr error
}

func newMemFeatureRepo() *memFeatureRepo {
	return &memFeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
}

func (r *memFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *memFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *memFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.listErr != nil {
		return nil, r.listErr
	}
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, &domainfeature.CharacterFeatureState{
			CharacterID: st.CharacterID,
			FeatureKey:  st.FeatureKey,
			State:       CloneMap(st.State),
		})
	}
	return out, nil
}
func (r *memFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.saveErr != nil {
		return r.saveErr
	}
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = &domainfeature.CharacterFeatureState{
		CharacterID: st.CharacterID,
		FeatureKey:  st.FeatureKey,
		State:       CloneMap(st.State),
	}
	return nil
}
func (r *memFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *memFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *memFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *memFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type memItemRepo struct {
	mu      sync.Mutex
	nextID  int64
	items   map[int64]*domainitem.Item
	maxSlot int
}

func newMemItemRepo(maxSlot int) *memItemRepo {
	return &memItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item), maxSlot: maxSlot}
}

func (r *memItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it.ID == 0 {
		it.ID = r.nextID
		r.nextID++
	}
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *memItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it := r.items[id]
	if it == nil {
		return nil, pkgerrors.ErrItemNotFound
	}
	return it.Clone(), nil
}
func (r *memItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *memItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *memItemRepo) FindBySlot(_ context.Context, charID int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *memItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *memItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *memItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}
func (r *memItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *memItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *memItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it := r.items[id]; it != nil {
		it.StackCount = count
	}
	return nil
}
func (r *memItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, st domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	used := make(map[int]bool)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	limit := r.maxSlot
	if maxSlots > 0 && maxSlots < limit {
		limit = maxSlots
	}
	for i := 0; i < limit; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, pkgerrors.ErrInventoryFull
}
func (r *memItemRepo) CountBySlotType(_ context.Context, charID int64, st domainitem.SlotType) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			n++
		}
	}
	return n, nil
}
func (r *memItemRepo) countAll() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.items)
}

func makeItemSvc(repo *memItemRepo) *appitem.Service {
	gm := gamedata.NewManager(nil, zap.NewNop())
	var rows []json.RawMessage
	for _, id := range []int{3627, 3677, 4926, 4927, 4928, 4929, 4930, 4931, 4932, 4933, 4934, 4935} {
		raw, _ := json.Marshal(models.ItemTemplateTemplate{ID: int64(id), Name: fmt.Sprintf("Item%d", id), StackMax: 99999})
		rows = append(rows, raw)
	}
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, rows)
	svc := appitem.NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gm)
	return svc
}

func TestStateStore_ReadErrorNeverOverwrites(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	store := NewStateStore(repo)

	if err := store.Save(ctx, 10, domainfeature.FeatureCorridor, map[string]interface{}{"top": 6}); err != nil {
		t.Fatalf("seed save failed: %v", err)
	}
	repo.listErr = errors.New("db down")
	if _, err := store.Update(ctx, 10, domainfeature.FeatureCorridor, func(st map[string]interface{}) (bool, error) {
		st["top"] = 0
		return true, nil
	}); err == nil {
		t.Fatal("expected error when repo List fails")
	}
	repo.listErr = nil
	got, err := store.Load(ctx, 10, domainfeature.FeatureCorridor)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if ReadInt(got, "top", 0) != 6 {
		t.Fatalf("existing progress overwritten: got top=%v, want 6", got["top"])
	}
}

func TestStateStore_ConcurrentClaimsOnlyOneSucceeds(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	store := NewStateStore(repo)
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.Update(ctx, 7, domainfeature.FeatureNineFloor, func(st map[string]interface{}) (bool, error) {
				if ReadInt(st, "claimed", 0) >= 1 {
					return false, errors.New("already claimed")
				}
				st["claimed"] = 1
				return true, nil
			})
			if err == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("expected exactly 1 successful claim out of 20 concurrent calls, got %d", wins.Load())
	}
}

func TestPendingRewards_BagFullUndoAndRestartPersistence(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	itemRepo := newMemItemRepo(1)
	itemSvc := makeItemSvc(itemRepo)
	store := NewStateStore(repo)

	_, err := store.Update(ctx, 20, domainfeature.FeatureCorridor, func(st map[string]interface{}) (bool, error) {
		QueuePending(st, "corridor_first_1", []RewardGrant{{TemplateID: 4926, Qty: 1}})
		st["top"] = 1
		return true, nil
	})
	if err != nil {
		t.Fatalf("queue failed: %v", err)
	}

	_ = itemRepo.Create(ctx, &domainitem.Item{CharacterID: 20, TemplateID: 999, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1})

	res, err := FlushPending(ctx, store, itemSvc, 20, domainfeature.FeatureCorridor)
	if err != nil {
		t.Fatalf("flush bag full unexpected err: %v", err)
	}
	if !res.BagFull || res.Notice != PendingBagFullNotice || res.Remaining != 1 {
		t.Fatalf("expected bag full retention, got %+v", res)
	}

	restartedStore := NewStateStore(repo)
	stAfterRestart, err := restartedStore.Load(ctx, 20, domainfeature.FeatureCorridor)
	if err != nil || ReadInt(stAfterRestart, "top", 0) != 1 || len(ReadPending(stAfterRestart)) != 1 {
		t.Fatalf("state/pending lost across restart: err=%v st=%+v", err, stAfterRestart)
	}

	_ = itemRepo.Delete(ctx, 1)
	repo.saveErr = errors.New("save failed")
	if _, err := FlushPending(ctx, restartedStore, itemSvc, 20, domainfeature.FeatureCorridor); err == nil {
		t.Fatal("expected save error")
	}
	if itemRepo.countAll() != 0 {
		t.Fatalf("expected ledger Undo on save failure, items left=%d", itemRepo.countAll())
	}

	repo.saveErr = nil
	res2, err := FlushPending(ctx, restartedStore, itemSvc, 20, domainfeature.FeatureCorridor)
	if err != nil || res2.GrantedCount != 1 || res2.Remaining != 0 || itemRepo.countAll() != 1 {
		t.Fatalf("expected single grant after bag cleared, res=%+v count=%d err=%v", res2, itemRepo.countAll(), err)
	}
	res3, err := FlushPending(ctx, restartedStore, itemSvc, 20, domainfeature.FeatureCorridor)
	if err != nil || res3.GrantedCount != 0 || itemRepo.countAll() != 1 {
		t.Fatalf("expected no duplicate grant on second flush, res=%+v count=%d err=%v", res3, itemRepo.countAll(), err)
	}
}

func TestDispatcher_DeduplicatesByBattleID(t *testing.T) {
	d := NewDispatcher()
	var calls int
	d.Register(StageNineFloor, func(_ context.Context, _ appcombat.StageBattleResult) {
		calls++
	})
	ev := appcombat.StageBattleResult{BattleID: "b1", StageKey: StageNineFloor, StageFloor: 1, PlayerIDs: []int64{1}, Won: true, EndedAt: time.Now()}
	d.OnStageBattleEnd(context.Background(), ev)
	d.OnStageBattleEnd(context.Background(), ev)
	if calls != 1 {
		t.Fatalf("expected 1 dispatch for duplicate battleID, got %d", calls)
	}
}

func loadDBJSONArray(t *testing.T, query string) []json.RawMessage {
	t.Helper()
	cmd := exec.Command("docker", "exec", "supabase-db", "psql", "-U", "postgres", "-d", "postgres", "-t", "-A", "-c", query)
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("supabase-db unavailable: %v", err)
	}
	trimmed := strings.TrimSpace(string(out))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var rows []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
		t.Fatalf("unmarshal DB JSON failed: %v", err)
	}
	return rows
}

func TestBuildFormation_All22FormationsFromLiveDB(t *testing.T) {
	gm := gamedata.NewManager(nil, zap.NewNop())
	creRows := loadDBJSONArray(t, `SELECT json_agg(t) FROM (SELECT * FROM data.data_tbl_creature WHERE id IN (1272,1273,1315,1274,1275,1276,1277,1278,1284,1285,1286,1287,1288,1269,1292,1293,1294,1295,1307,1308,1309,1310,1311,1300,1301,1306,1289,1290,1304,1303,1312,1313,1316,1317,1318,1814,1816,1817,1818,1819,1846,1837,1843,1847,1840,1803,1802,1794,1795,1796,1797,1822,1821,1827,1828,1833,1834,1835,1836,2182,2183,2184,2185,2186,2187,2189,2190,2191,2192,2193,2194,2195,2205,2208,2209,2213,2214,2215,2240,2241,2242,2243,2244,2245)) t`)
	npcCreRows := loadDBJSONArray(t, `SELECT json_agg(t) FROM (SELECT * FROM data.data_tbl_npc_creature WHERE nid BETWEEN 2301 AND 2308) t`)
	if err := gm.GetCache().LoadTable(models.TableCreature, creRows); err != nil {
		t.Fatalf("load creatures: %v", err)
	}
	if err := gm.GetCache().LoadTable(models.TableNpcCreature, npcCreRows); err != nil {
		t.Fatalf("load npc_creature: %v", err)
	}
	if gm.GetCreature(1307) == nil {
		t.Fatalf("expected creature 1307 loaded from DB, got %d rows", len(creRows))
	}

	checks := []struct {
		stage   string
		floors  int
		tplID   int
		testLv  int
		dualSet map[int]bool
	}{
		{StageNineFloor, 9, 1307, 150, map[int]bool{8: true}},
		{StageTrials, 5, 1307, 150, map[int]bool{3: true, 4: true}},
		{StageCorridor, 8, 2192, 150, map[int]bool{}},
	}
	for _, ch := range checks {
		tpl := gm.GetCreature(ch.tplID)
		base := appcombat.CalculateCreatureStats(tpl, ch.testLv)
		cfg := StageBalanceConfigs[ch.stage]
		for f := 1; f <= ch.floors; f++ {
			enemies, bossNID, err := BuildFormation(gm, ch.stage, f, ch.testLv, zap.NewNop())
			if err != nil {
				t.Fatalf("%s floor %d build failed: %v", ch.stage, f, err)
			}
			if bossNID <= 0 || len(enemies) == 0 {
				t.Fatalf("%s floor %d invalid result bossNID=%d len=%d", ch.stage, f, bossNID, len(enemies))
			}
			pct := cfg.FloorPcts[f-1]
			wantFloorHP := scalePct(base.Life, pct)
			wantBossHP := wantFloorHP
			if ch.dualSet[f] {
				wantBossHP = scalePct(base.Life, pct*DualBossPct/100)
			}
			for _, e := range enemies {
				if e.BossFlag <= 0 {
					t.Fatalf("%s floor %d enemy %d (%s) has BossFlag=%d, want >0", ch.stage, f, e.ID, e.Name, e.BossFlag)
				}
				if e.BossFlag == 1 && e.Life != wantBossHP {
					t.Fatalf("%s floor %d boss %d HP=%d, want %d (pct=%d)", ch.stage, f, e.ID, e.Life, wantBossHP, pct)
				}
				if e.BossFlag == 2 {
					wantMinionHP := scalePct(wantFloorHP, MinionHPPct)
					if e.Life != wantMinionHP {
						t.Fatalf("%s floor %d minion %d HP=%d, want %d", ch.stage, f, e.ID, e.Life, wantMinionHP)
					}
					if e.Level != ch.testLv-MinionLevelDelta {
						t.Fatalf("%s floor %d minion %d lv=%d, want %d", ch.stage, f, e.ID, e.Level, ch.testLv-MinionLevelDelta)
					}
				}
			}
		}
	}

	emptyGM := gamedata.NewManager(nil, zap.NewNop())
	if _, _, err := BuildFormation(emptyGM, StageNineFloor, 1, 150, zap.NewNop()); err == nil {
		t.Fatal("expected error when creature data is missing")
	}
}
