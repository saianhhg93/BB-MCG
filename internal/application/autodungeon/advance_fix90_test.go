// FIX_90 Part B tests: timing, ordered offline queue advance, quota by level, midnight rollover, corrupt state, and gold complete.
package autodungeon

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
)

type memCharRepo struct {
	mu        sync.Mutex
	c         *domainchar.Character
	updateErr error
	updates   int
}

func (r *memCharRepo) mutateGold(delta int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.c != nil {
		r.c.Gold += delta
	}
}

func (r *memCharRepo) getGold() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.c == nil {
		return 0
	}
	return r.c.Gold
}

func (r *memCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.c == nil {
		return nil, nil
	}
	return r.c.Clone(), nil
}
func (r *memCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *memCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *memCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.updateErr != nil {
		return r.updateErr
	}
	r.c = c.Clone()
	r.updates++
	return nil
}
func (r *memCharRepo) Delete(context.Context, int64) error                              { return nil }
func (r *memCharRepo) ExistsByName(context.Context, string) (bool, error)               { return false, nil }
func (r *memCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }
func (r *memCharRepo) UpdateStats(context.Context, int64, int, int, int) error          { return nil }
func (r *memCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type memFeatRepo struct {
	mu        sync.Mutex
	states    map[string]*domainfeature.CharacterFeatureState
	upsertErr error
	onUpsert  func()
}

func newMemFeatRepo() *memFeatRepo {
	return &memFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
}
func (r *memFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *memFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *memFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *memFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	hook := r.onUpsert
	r.mu.Unlock()
	if hook != nil {
		hook()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.states[st.FeatureKey] = st
	return nil
}
func (r *memFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *memFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *memFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *memFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func seedState(t *testing.T, feat *memFeatRepo, charID int64, st *State) {
	t.Helper()
	raw, err := marshalState(st)
	if err != nil {
		t.Fatalf("marshalState: %v", err)
	}
	feat.states[domainfeature.FeatureAutoDungeon] = &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureAutoDungeon,
		State:       raw,
	}
}

func newTestChar(id int64, level int) *domainchar.Character {
	c := domainchar.NewCharacter(uuid.New(), "AutoHero", 1, 0)
	c.ID = id
	c.Level = level
	c.MoneyBind = 1000000
	c.Money = 500000
	c.Gold = 100
	return c
}

func wireData(w map[string]interface{}) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	d := w["data"].(map[string]interface{})
	active, _ := d["data"].(map[string]interface{})
	q := d["queue"].(map[string]interface{})
	fin := d["finish"].(map[string]interface{})
	return active, q, fin
}

func TestFix90B_TimingAndTolerance(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	c := newTestChar(1, 120)
	feat := newMemFeatRepo()
	seedState(t, feat, c.ID, &State{
		Day:    gametime.DayKey(now),
		Active: &TaskItem{TID: 1, ReserveDay: gametime.DayKey(now), StartMs: now.UnixMilli()},
	})
	svc := NewService(feat, &memCharRepo{c: c}, nil, nil, nil, nil, nil)
	svc.SetClock(func() time.Time { return now })
	ctx := context.Background()

	now = now.Add(1076 * time.Second)
	w := svc.Complete(ctx, c.ID, 1)
	active, _, fin := wireData(w)
	if active == nil || active["id"] != 1 || fin["1"] != nil {
		t.Fatalf("4s remaining must not finish on Complete: %#v", w)
	}

	now = now.Add(1 * time.Second)
	w = svc.BuildWire(ctx, c.ID)
	active, _, fin = wireData(w)
	if active == nil || active["id"] != 1 || fin["1"] != nil {
		t.Fatalf("3s remaining must not finish on BuildWire: %#v", w)
	}

	w = svc.Complete(ctx, c.ID, 1)
	active, _, fin = wireData(w)
	if active != nil || fin["1"] == nil {
		t.Fatalf("3s remaining must finish on Complete: %#v", w)
	}
}

func TestFix90B_QueueOrderAndOfflineAdvance(t *testing.T) {
	t0 := time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	for i := 0; i < 60; i++ {
		c := newTestChar(1, 120)
		feat := newMemFeatRepo()
		day := gametime.DayKey(t0)
		seedState(t, feat, c.ID, &State{
			Day:    day,
			Active: &TaskItem{TID: 1, ReserveDay: day, StartMs: t0.UnixMilli()},
			Queue: []TaskItem{
				{TID: 16, ReserveDay: day},
				{TID: 4, ReserveDay: day},
			},
		})
		svc := NewService(feat, &memCharRepo{c: c}, nil, nil, nil, nil, nil)
		now := t0.Add(20 * time.Minute)
		svc.SetClock(func() time.Time { return now })

		w := svc.BuildWire(context.Background(), c.ID)
		active, q, fin := wireData(w)
		if fin["1"] == nil {
			t.Fatalf("iter %d: tid 1 must be finished after 20m: %#v", i, w)
		}
		if active == nil || active["id"] != 16 {
			t.Fatalf("iter %d: tid 16 must be active after tid 1, got %#v", i, active)
		}
		wantSt := float64(t0.Add(18 * time.Minute).UnixMilli())
		if active["st"] != wantSt {
			t.Fatalf("iter %d: tid 16 st=%v, want %v", i, active["st"], wantSt)
		}
		if q["4"] == nil || len(q) != 1 {
			t.Fatalf("iter %d: queue must only contain tid 4: %#v", i, q)
		}

		now = t0.Add(2 * time.Hour)
		w = svc.BuildWire(context.Background(), c.ID)
		active, q, fin = wireData(w)
		if active != nil || len(q) != 0 || fin["1"] == nil || fin["16"] == nil || fin["4"] == nil {
			t.Fatalf("iter %d: offline 2h must finish 1, 16, 4: %#v", i, w)
		}
	}
}

func TestFix90B_FreeQuotaByLevelAndMidnightRollover(t *testing.T) {
	now := time.Date(2026, 12, 29, 23, 50, 0, 0, gametime.ICT)
	cases := []struct {
		level int
		want  int
	}{
		{99, 0},
		{100, 1},
		{119, 1},
		{120, 2},
	}
	for _, tc := range cases {
		c := newTestChar(1, tc.level)
		svc := NewService(newMemFeatRepo(), &memCharRepo{c: c}, nil, nil, nil, nil, nil)
		svc.SetClock(func() time.Time { return now })
		w := svc.BuildWire(context.Background(), c.ID)
		if w["todayNum"] != tc.want {
			t.Fatalf("level %d: todayNum=%v, want %d", tc.level, w["todayNum"], tc.want)
		}
	}

	c := newTestChar(1, 120)
	feat := newMemFeatRepo()
	day := gametime.DayKey(now)
	seedState(t, feat, c.ID, &State{
		Day:          day,
		FreeUsed:     2,
		StartedToday: 5,
		Active:       &TaskItem{TID: 4, ReserveDay: day, StartMs: now.UnixMilli()},
		Queue:        []TaskItem{{TID: 16, ReserveDay: day}},
		Finished:     []TaskItem{{TID: 1, ReserveDay: day, Reward: dungeonrun.PendingReward{Exp: 1000}}},
	})
	svc := NewService(feat, &memCharRepo{c: c}, nil, nil, nil, nil, nil)
	now = now.Add(15 * time.Minute)
	svc.SetClock(func() time.Time { return now })

	w := svc.BuildWire(context.Background(), c.ID)
	if w["useNum"] != 0 {
		t.Fatalf("midnight rollover must reset useNum to 0, got %v", w["useNum"])
	}
	active, q, fin := wireData(w)
	if active == nil || active["id"] != 4 || q["16"] == nil || fin["1"] == nil {
		t.Fatalf("midnight rollover must preserve active/queue/finished: %#v", w)
	}
	st, _, err := svc.loadState(context.Background(), c.ID, now)
	if err != nil || st.StartedToday != 0 {
		t.Fatalf("midnight rollover must reset startedToday to 0: st=%#v err=%v", st, err)
	}
}

func TestFix90B_CorruptStateNoPanicAndGoldComplete(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	c := newTestChar(1, 120)
	feat := newMemFeatRepo()
	feat.states[domainfeature.FeatureAutoDungeon] = &domainfeature.CharacterFeatureState{
		CharacterID: c.ID,
		FeatureKey:  domainfeature.FeatureAutoDungeon,
		State: map[string]interface{}{
			"day":    12345,
			"active": "corrupt",
			"queue":  []interface{}{"bad", map[string]interface{}{"tid": "nope"}},
		},
	}
	svc := NewService(feat, &memCharRepo{c: c}, nil, nil, nil, nil, nil)
	svc.SetClock(func() time.Time { return now })
	w := svc.BuildWire(context.Background(), c.ID)
	active, q, fin := wireData(w)
	if active != nil || len(q) != 0 || len(fin) != 0 {
		t.Fatalf("corrupt state must resolve to empty: %#v", w)
	}

	day := gametime.DayKey(now)
	charRepo := &memCharRepo{c: c}
	seedState(t, feat, c.ID, &State{
		Day:    day,
		Active: &TaskItem{TID: 1, ReserveDay: day, StartMs: now.UnixMilli()},
		Queue:  []TaskItem{{TID: 16, ReserveDay: day}},
	})
	svc = NewService(feat, charRepo, nil, nil, nil, nil, nil)
	svc.SetClock(func() time.Time { return now })
	ctx := context.Background()

	if res := svc.CompleteByGold(ctx, c.ID, 4, false); res.OK || res.Message == "" {
		t.Fatalf("missing tid must fail with message: %#v", res)
	}

	prevQ := svc.CompleteByGold(ctx, c.ID, 16, true)
	if !prevQ.OK || prevQ.GoldCost != 12 {
		t.Fatalf("queued tid 16 preview gold=%d ok=%v, want 12", prevQ.GoldCost, prevQ.OK)
	}

	now = now.Add(9 * time.Minute)
	prevA := svc.CompleteByGold(ctx, c.ID, 1, true)
	if !prevA.OK || prevA.GoldCost != 5 {
		t.Fatalf("active tid 1 halfway preview gold=%d ok=%v, want 5", prevA.GoldCost, prevA.OK)
	}

	feat.upsertErr = errors.New("db down")
	failSave := svc.CompleteByGold(ctx, c.ID, 1, false)
	if failSave.OK || charRepo.c.Gold != 100 {
		t.Fatalf("saveState failure must rollback gold: res=%#v gold=%d", failSave, charRepo.c.Gold)
	}
	feat.upsertErr = nil

	buyA := svc.CompleteByGold(ctx, c.ID, 1, false)
	if !buyA.OK || buyA.GoldCost != 5 || charRepo.c.Gold != 95 {
		t.Fatalf("active gold complete failed: res=%#v gold=%d", buyA, charRepo.c.Gold)
	}
	active, _, fin = wireData(buyA.Wire)
	if fin["1"] == nil || active == nil || active["id"] != 16 || active["st"] != float64(now.UnixMilli()) {
		t.Fatalf("active gold complete must finish tid 1 and start tid 16 at now: %#v", buyA.Wire)
	}

	charRepo.c.Gold = 1
	poor := svc.CompleteByGold(ctx, c.ID, 16, false)
	if poor.OK || poor.Message != "Vàng không đủ để hoàn thành nhanh." {
		t.Fatalf("insufficient gold message mismatch: %#v", poor)
	}
}
