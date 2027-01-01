// FIX_111-4 harness: Công Viên Trên Không through the real click, script, battle, scene and group handlers on rows of the database.
package npc_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	app "mcgame-server/internal/application/skypark"
	"mcgame-server/internal/application/stagerun"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/skypark"
	skyparkhandler "mcgame-server/internal/presentation/rtmp/handlers/skypark"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap/zaptest"
)

type parkStore struct {
	rows   map[string]map[int64]app.WeekRecord
	earned map[int64][]int64
	down   bool
}

func (s *parkStore) week(week string) map[int64]app.WeekRecord {
	if s.rows[week] == nil {
		s.rows[week] = map[int64]app.WeekRecord{}
	}
	return s.rows[week]
}

func (s *parkStore) WeekStatus(_ context.Context, week string, ids []int64) (map[int64]app.WeekRecord, error) {
	out := map[int64]app.WeekRecord{}
	for _, id := range ids {
		if rec, ok := s.week(week)[id]; ok {
			out[id] = rec
		}
	}
	return out, nil
}

func (s *parkStore) MarkPassed(_ context.Context, week string, ids []int64, stage int) error {
	for _, id := range ids {
		rec := s.week(week)[id]
		rec.Passed = max(rec.Passed, stage)
		s.week(week)[id] = rec
	}
	return nil
}

func (s *parkStore) SetChest(_ context.Context, week string, id int64, stage int, taken bool) (bool, error) {
	if s.down {
		return false, fmt.Errorf("week not saved")
	}
	rec := s.week(week)[id]
	if rec.Took(stage) == taken {
		return false, nil
	}
	rec.Chests ^= 1 << (stage - 1)
	rec.Passed = max(rec.Passed, stage)
	s.week(week)[id] = rec
	return true, nil
}

func (s *parkStore) AdvanceOne(_ context.Context, id, achievement int64, _ int) error {
	s.earned[id] = append(s.earned[id], achievement)
	return nil
}

type parkTrip struct {
	*dungeonTrip
	store *parkStore
	svc   *app.Service
	h     *skyparkhandler.Handler
	now   time.Time
}

const openPark = `{"enabled":true,"start":"2027-01-01T00:00","end":"2027-01-31T00:00"}`

func newParkTrip(t *testing.T, ids ...int64) *parkTrip {
	t.Helper()
	h := newDTHarness(t, ids, app.TownMapID)
	raw, err := os.ReadFile("../../../../application/skypark/testdata/gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	for name, rows := range tables {
		if err := h.gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		h.charRepo.chars[id].Level, h.charRepo.chars[id].BagSlots = 100, 60
	}
	h.itemSvc.SetGameDataManager(h.gd)
	h.itemSvc.SetCharacterRepository(h.charRepo)
	p := &parkTrip{dungeonTrip: &dungeonTrip{dtHarness: h, ids: ids}, now: time.Date(2027, 1, 8, 12, 0, 0, 0, gametime.ICT)}
	h.runSvc.SetClock(func() time.Time { return p.now })
	p.store = &parkStore{rows: map[string]map[int64]app.WeekRecord{}, earned: map[int64][]int64{}}
	logger := zaptest.NewLogger(t)
	p.svc = app.NewService(h.runSvc, p.store, h.charSvc, h.gd, logger)
	p.h = skyparkhandler.NewHandler(skyparkhandler.Deps{
		Park: p.svc, Runs: h.runSvc, Groups: appgroup.NewService(h.groupRepo), Chars: h.charSvc, Items: h.itemSvc, Achievements: p.store,
		Battles: h.combatH, Scenes: h.sceneH, Places: places{h}, Server: h.srv, Logger: logger,
	})
	stages := stagerun.NewDispatcher()
	stages.Register(app.StageKey, p.h.OnStageBattleEnd)
	h.combatSvc.SetStageBattleRecorder(stages)
	h.npcH.AddSpawnRunner(app.DungeonKey, p.h)
	h.npcH.SetSkyPark(p.h)
	h.combatH.SetPostBattleClearHook(func(ctx context.Context, id int64) {
		p.h.AfterBattle(ctx, id)
		h.life.FlushPendingEvictAfterBattle(ctx, id)
	})
	domain.Apply([]byte(openPark))
	t.Cleanup(func() { domain.Apply(nil) })
	return p
}

func (p *parkTrip) passed(stage int, ids ...int64) {
	_ = p.store.MarkPassed(context.Background(), app.WeekKey(p.now), ids, stage)
}

func (p *parkTrip) park() *app.Park {
	p.t.Helper()
	_, park, ok := p.svc.RunOf(p.ids[0])
	if !ok {
		p.t.Fatal("no park run")
	}
	return park
}

func (p *parkTrip) enterAt(stage int) {
	p.t.Helper()
	p.passed(stage-1, p.ids...)
	p.script(p.ids[0], "sky_enter")
	if got := p.park().Stage; got != stage {
		p.t.Fatalf("entered stage %d, want %d", got, stage)
	}
}

func (p *parkTrip) spawns(npcID int) []dungeonrun.Spawn {
	var out []dungeonrun.Spawn
	for _, sp := range p.runSvc.SpawnsFor(p.ids[0], p.park().MapID()) {
		if sp.NPCID == npcID {
			out = append(out, sp)
		}
	}
	return out
}

func (p *parkTrip) ended(id int64, side combatdomain.Side, rounds int) {
	p.t.Helper()
	battle, err := p.combatSvc.GetPlayerBattle(id)
	if err != nil || battle == nil {
		p.t.Fatalf("player %d has no battle: %v", id, err)
	}
	battle.CurrentRound = rounds
	p.combatSvc.EndBattle(context.Background(), battle, side)
	for _, cid := range p.ids {
		if p.conns[cid].IsInBattle() {
			if _, err := p.combatH.EndBattle(p.ctx(cid), []interface{}{battle.ID}); err != nil {
				p.t.Fatal(err)
			}
		}
	}
}
