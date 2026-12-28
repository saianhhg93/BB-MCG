// FIX_83: the weekly tower reset takes 999 gold exactly once, or nothing, and cultivation grows with the best floor.
package instance

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap/zaptest"
)

type towerRecords struct {
	best, cleared int
	used          bool
	climbing      bool
	fail          error
}

func (r *towerRecords) BestFloor(context.Context, int64) (int, error) { return r.best, r.fail }
func (r *towerRecords) Climbing(int64) bool                           { return r.climbing }
func (r *towerRecords) Reset(context.Context, int64) (func(context.Context) error, bool, error) {
	if r.fail != nil || r.used || r.cleared == 0 {
		return nil, false, r.fail
	}
	old := r.cleared
	r.cleared, r.used = 0, true
	return func(context.Context) error { r.cleared, r.used = old, false; return nil }, true, nil
}

type resetChars struct {
	mu     sync.Mutex
	gold   int64
	broken bool
	domainchar.Repository
}

func (r *resetChars) FindByID(context.Context, int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return &domainchar.Character{ID: 1, Level: 100, Gold: r.gold}, nil
}

func (r *resetChars) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.broken {
		return errors.New("gold not saved")
	}
	r.gold = c.Gold
	return nil
}

func resetDesk(t *testing.T, state map[string]interface{}) (*Service, *resetChars, *towerRecords) {
	t.Helper()
	logger := zaptest.NewLogger(t)
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	if state != nil {
		feat.states[domainfeature.FeatureHMTXLS] = &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: domainfeature.FeatureHMTXLS, State: state}
	}
	chars, tower := &resetChars{gold: 2500}, &towerRecords{best: 120, cleared: 120}
	svc := NewService(feat, chars, nil, logger)
	svc.SetItemService(appitem.NewService(newStageInstItemRepo(20), logger))
	svc.SetTowerRecords(tower)
	return svc, chars, tower
}

func TestFix83_ResetOncePerWeek(t *testing.T) {
	svc, chars, tower := resetDesk(t, nil)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := svc.ResetHMTProgress(context.Background(), 1)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				t.Error(err)
			}
			if res.OK {
				done++
			}
		}()
	}
	wg.Wait()
	if done != 1 || chars.gold != 1501 || tower.cleared != 0 || tower.best != 120 {
		t.Fatalf("resets %d, gold %d, tower %+v", done, chars.gold, tower)
	}
}

func TestFix83_ResetRefusals(t *testing.T) {
	cases := map[string]struct {
		state  map[string]interface{}
		change func(c *resetChars, r *towerRecords)
		fails  bool
	}{
		"poor":         {nil, func(c *resetChars, _ *towerRecords) { c.gold = 998 }, false},
		"climbing":     {nil, func(_ *resetChars, r *towerRecords) { r.climbing = true }, false},
		"in a room":    {map[string]interface{}{"roomType": 1}, nil, false},
		"award waits":  {map[string]interface{}{"hasAward": true}, nil, false},
		"no floors":    {nil, func(_ *resetChars, r *towerRecords) { r.cleared = 0 }, false},
		"tower down":   {nil, func(_ *resetChars, r *towerRecords) { r.fail = errors.New("down") }, true},
		"gold not cut": {nil, func(c *resetChars, _ *towerRecords) { c.broken = true }, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			svc, chars, tower := resetDesk(t, tc.state)
			if tc.change != nil {
				tc.change(chars, tower)
			}
			gold, before := chars.gold, *tower
			res, err := svc.ResetHMTProgress(context.Background(), 1)
			if res.OK || res.Message == "" || (err != nil) != tc.fails {
				t.Fatalf("%+v %v", res, err)
			}
			if chars.gold != gold || *tower != before {
				t.Fatalf("something was taken: gold %d, tower %+v", chars.gold, tower)
			}
		})
	}
}

func TestFix83_CultivationGrowsWithFloors(t *testing.T) {
	svc, _, tower := resetDesk(t, nil)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)
	svc.nowFn = func() time.Time { return now }
	expPer, silverPer := hmtBlockReward(100, hmtRoomPub)
	ctx := context.Background()
	char := &domainchar.Character{ID: 1, Level: 100}
	for _, tc := range []struct{ best, lev, pct int }{{0, 0, 100}, {120, 1, 220}, {400, 4, 500}, {900, 4, 500}} {
		tower.best = tc.best
		if got := svc.BuildHMTData(ctx, char)["lev"]; got != tc.lev {
			t.Fatalf("floor %d: tier %v, want %d", tc.best, got, tc.lev)
		}
		svc.EnterHMTPubRoom(ctx, 1)
		now = now.Add(20 * time.Minute)
		awd, _ := svc.EndHMTRoom(ctx, char, 1)["awd"].(map[string]interface{})
		if awd["exp"] != expPer*2*tc.pct/100 || awd["silver"] != silverPer*2*tc.pct/100 {
			t.Fatalf("floor %d: %v", tc.best, awd)
		}
		svc.saveFeatureMap(ctx, 1, domainfeature.FeatureHMTXLS, map[string]interface{}{})
	}
}

func TestFix83_CultivationKeptWhenTowerUnread(t *testing.T) {
	svc, _, tower := resetDesk(t, map[string]interface{}{"roomType": 1, "startMs": float64(1)})
	tower.fail = errors.New("down")
	svc.EndHMTRoom(context.Background(), &domainchar.Character{ID: 1, Level: 100}, 1)
	st := svc.loadFeatureMap(context.Background(), 1, domainfeature.FeatureHMTXLS)
	if readIntFromMap(st, "roomType", 0) != hmtRoomPub || readBoolFromMap(st, "hasAward") {
		t.Fatalf("cultivation must go on until the floor can be read: %v", st)
	}
}
