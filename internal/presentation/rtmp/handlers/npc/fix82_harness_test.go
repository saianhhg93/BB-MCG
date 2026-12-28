// FIX_82 harness: Sunken City through the real click, battle, scene, group and login handlers.
package npc_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	appgroup "mcgame-server/internal/application/group"
	"mcgame-server/internal/application/stagerun"
	appsunken "mcgame-server/internal/application/sunken"
	apptitle "mcgame-server/internal/application/title"
	combatdomain "mcgame-server/internal/domain/combat"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/internal/gamedata/models"
	sunkenhandler "mcgame-server/internal/presentation/rtmp/handlers/sunken"

	"go.uber.org/zap/zaptest"
)

type cityStore struct {
	weeks map[string]map[int64]appsunken.WeekRecord
	ranks []domainpk.SunkenRunRecord
	gifts map[int64]int
	title map[int64][]int
	full  bool
	down  bool
}

func (s *cityStore) ClaimWeek(_ context.Context, week string, runID int64, ids []int64) (bool, error) {
	if s.weeks[week] == nil {
		s.weeks[week] = map[int64]appsunken.WeekRecord{}
	}
	for _, id := range ids {
		if _, used := s.weeks[week][id]; used {
			return false, nil
		}
	}
	for _, id := range ids {
		s.weeks[week][id] = appsunken.WeekRecord{CharacterID: id, RunID: runID}
	}
	return true, nil
}

func (s *cityStore) WeekStatus(_ context.Context, week string, ids []int64) (map[int64]appsunken.WeekRecord, error) {
	out := map[int64]appsunken.WeekRecord{}
	for _, id := range ids {
		if rec, ok := s.weeks[week][id]; ok {
			out[id] = rec
		}
	}
	return out, nil
}

func (s *cityStore) MarkStage(_ context.Context, week string, ids []int64, stages int, cleared bool) error {
	for _, id := range ids {
		s.weeks[week][id] = appsunken.WeekRecord{CharacterID: id, Stages: stages, Cleared: cleared}
	}
	return nil
}

func (s *cityStore) SetGift(_ context.Context, week string, id int64, taken bool) (bool, error) {
	rec, ok := s.weeks[week][id]
	if !ok || rec.GiftTaken == taken {
		return false, nil
	}
	rec.GiftTaken = taken
	s.weeks[week][id] = rec
	return true, nil
}

func (s *cityStore) UpsertSunkenRun(_ context.Context, run domainpk.SunkenRunRecord) (int64, error) {
	if s.down {
		return 0, errors.New("ranking not saved")
	}
	s.ranks = append(s.ranks, run)
	return 1, nil
}

func (s *cityStore) ListSunkenRanks(_ context.Context, week string, _ int) ([]domainpk.SunkenRunRecord, error) {
	var out []domainpk.SunkenRunRecord
	for _, r := range s.ranks {
		if r.WeekKey == week {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *cityStore) GrantItem(_ context.Context, charID int64, templateID, qty int) error {
	if s.full {
		return errors.New("bag full")
	}
	s.gifts[charID] += qty
	return nil
}

func (s *cityStore) GrantTitle(_ context.Context, charID int64, titleID int) (apptitle.GrantResult, error) {
	s.title[charID] = append(s.title[charID], titleID)
	return apptitle.GrantResult{TitleID: titleID, Added: true}, nil
}

type cityTrip struct {
	*dungeonTrip
	store *cityStore
	svc   *appsunken.Service
	h     *sunkenhandler.Handler
	now   time.Time
}

func newCityTrip(t *testing.T, ids ...int64) *cityTrip {
	t.Helper()
	h := newDTHarness(t, ids, appsunken.PortMapID)
	raw, err := os.ReadFile("../../../../application/sunken/testdata/gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	tables[models.TableAnswer] = []json.RawMessage{json.RawMessage(`{"id":3,"t":"Một cộng hai?","a":"một","b":"hai","c":"ba","d":"bốn","r":"c"}`)}
	for name, rows := range tables {
		if err := h.gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		h.charRepo.chars[id].Level = 100
	}
	c := &cityTrip{dungeonTrip: &dungeonTrip{dtHarness: h, ids: ids}, now: time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)}
	h.runSvc.SetClock(func() time.Time { return c.now })
	c.store = &cityStore{weeks: map[string]map[int64]appsunken.WeekRecord{}, gifts: map[int64]int{}, title: map[int64][]int{}}
	logger := zaptest.NewLogger(t)
	c.svc = appsunken.NewService(h.runSvc, c.store, c.store, h.charSvc, h.gd, logger)
	c.h = sunkenhandler.NewHandler(sunkenhandler.Deps{
		City: c.svc, Runs: h.runSvc, Groups: appgroup.NewService(h.groupRepo), Chars: h.charSvc, Items: h.itemSvc, Gifts: c.store,
		Titles: c.store, Battles: h.combatH, Scenes: h.sceneH, Places: places{h}, Server: h.srv, Logger: logger,
	})
	stages := stagerun.NewDispatcher()
	stages.Register(appsunken.StageKey, c.h.OnStageBattleEnd)
	h.combatSvc.SetStageBattleRecorder(stages)
	h.npcH.AddSpawnRunner(appsunken.DungeonKey, c.h)
	h.life.SetStepOutHook(c.h.OnStepOut)
	h.combatH.SetPostBattleClearHook(func(ctx context.Context, id int64) {
		c.h.AfterBattle(ctx, id)
		h.life.FlushPendingEvictAfterBattle(ctx, id)
	})
	return c
}

type places struct{ h *dtHarness }

func (p places) GetSafePoint(mapID int) (int, int) {
	tpl := p.h.gd.GetMap(mapID)
	return int(tpl.SafeX), int(tpl.SafeY)
}

func (c *cityTrip) route(raw string) {
	c.t.Helper()
	if err := c.svc.SetTestRoute(raw); err != nil {
		c.t.Fatal(err)
	}
}

func (c *cityTrip) enterCity(id int64) (bool, string) {
	c.t.Helper()
	res, err := c.h.SunkenEnter(c.ctx(id), nil)
	if err != nil {
		c.t.Fatal(err)
	}
	m := res.(map[string]interface{})
	key, _ := m["e"].(string)
	return m["f"].(bool), key
}

func (c *cityTrip) city() *appsunken.City {
	c.t.Helper()
	_, city, ok := c.svc.RunOf(c.ids[0])
	if !ok {
		c.t.Fatal("no city run")
	}
	return city
}

func (c *cityTrip) end(side combatdomain.Side) {
	c.t.Helper()
	battle, err := c.combatSvc.GetPlayerBattle(c.ids[0])
	if err != nil || battle == nil {
		c.t.Fatalf("no battle: %v", err)
	}
	c.combatSvc.EndBattle(context.Background(), battle, side)
	for _, id := range c.ids {
		if _, err := c.combatH.EndBattle(c.ctx(id), []interface{}{battle.ID}); err != nil {
			c.t.Fatal(err)
		}
	}
}

func (c *cityTrip) win(npcID int) {
	c.t.Helper()
	c.openBattle(c.ids[0], npcID)
	c.end(combatdomain.SidePlayer)
}

func (c *cityTrip) lose(npcID int) {
	c.t.Helper()
	c.openBattle(c.ids[0], npcID)
	c.end(combatdomain.SideEnemy)
}

func (c *cityTrip) last(id int64, method string) interface{} {
	c.t.Helper()
	calls := c.all(id, method)
	if len(calls) == 0 {
		c.t.Fatalf("player %d never got %s", id, method)
	}
	if args := calls[len(calls)-1]; len(args) > 0 {
		return args[0]
	}
	return nil
}

func (c *cityTrip) result(id int64) map[string]interface{} {
	c.t.Helper()
	m, _ := c.last(id, "onSunkenResult").(map[string]interface{})
	return m
}

func (c *cityTrip) beans(id int64) int {
	ch, err := c.charSvc.GetByID(context.Background(), id)
	if err != nil {
		c.t.Fatal(err)
	}
	return ch.MCBeans
}
