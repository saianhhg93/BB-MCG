// FIX_83 harness: Ảo Ma Tháp through the real click, script, battle, scene and login handlers.
package npc_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	appgroup "mcgame-server/internal/application/group"
	"mcgame-server/internal/application/stagerun"
	apptower "mcgame-server/internal/application/tower"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	towerhandler "mcgame-server/internal/presentation/rtmp/handlers/tower"

	"go.uber.org/zap/zaptest"
)

type towerStore struct {
	recs map[int64]apptower.Record
	down bool
}

func (s *towerStore) broken() error {
	if s.down {
		return errors.New("tower store is down")
	}
	return nil
}

func (s *towerStore) Get(_ context.Context, id int64) (apptower.Record, error) {
	return s.recs[id], s.broken()
}

func (s *towerStore) Win(_ context.Context, id int64, floor int, week string) error {
	if s.down {
		return s.broken()
	}
	rec := s.recs[id]
	if rec.WeekKey != week {
		rec.WeekKey, rec.WeekBest = week, 0
	}
	rec.Cleared, rec.Best, rec.WeekBest = max(rec.Cleared, floor), max(rec.Best, floor), max(rec.WeekBest, floor)
	s.recs[id] = rec
	return nil
}

func (s *towerStore) Jump(_ context.Context, id int64, floor int) (bool, error) {
	rec := s.recs[id]
	if s.down || rec.Best < floor || rec.Cleared >= floor-1 {
		return false, s.broken()
	}
	rec.Cleared = floor - 1
	s.recs[id] = rec
	return true, nil
}

func (s *towerStore) Reset(context.Context, int64, string) (bool, error) { return false, s.broken() }

func (s *towerStore) UndoReset(context.Context, int64, string, apptower.Record) error {
	return s.broken()
}

func (s *towerStore) WeekRanks(_ context.Context, week string, _ int) ([]apptower.Rank, error) {
	var out []apptower.Rank
	for id, rec := range s.recs {
		if rec.WeekKey == week {
			out = append(out, apptower.Rank{CharacterID: id, Name: "Người Leo", Level: 60, Floor: rec.WeekBest})
		}
	}
	return out, s.broken()
}

type towerTrip struct {
	*dungeonTrip
	store *towerStore
	svc   *apptower.Service
	h     *towerhandler.Handler
	now   time.Time
}

func newTowerTrip(t *testing.T, ids ...int64) *towerTrip {
	t.Helper()
	h := newDTHarness(t, ids, apptower.ExitMapID)
	raw, err := os.ReadFile("../../../../application/tower/testdata/gamedata.json")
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
	tt := &towerTrip{dungeonTrip: &dungeonTrip{dtHarness: h, ids: ids}, now: time.Now(), store: &towerStore{recs: map[int64]apptower.Record{}}}
	for _, id := range ids {
		h.charRepo.chars[id].Level = 100
		h.charRepo.chars[id].BagSlots = 60
		h.charRepo.chars[id].ExpBattle = 1000
		tt.give(id, apptower.TicketID, 1)
	}
	h.runSvc.SetClock(func() time.Time { return tt.now })
	logger := zaptest.NewLogger(t)
	tt.svc = apptower.NewService(h.runSvc, tt.store, h.gd, logger)
	tt.h = towerhandler.NewHandler(towerhandler.Deps{
		Tower: tt.svc, Runs: h.runSvc, Groups: appgroup.NewService(h.groupRepo), Chars: h.charSvc, Items: h.itemSvc, Battles: h.combatH,
		Scenes: h.sceneH, Places: places{h}, Data: h.gd, Server: h.srv, Logger: logger,
	})
	stages := stagerun.NewDispatcher()
	stages.Register(apptower.StageKey, tt.h.OnStageBattleEnd)
	h.combatSvc.SetStageBattleRecorder(stages)
	h.npcH.AddSpawnRunner(apptower.DungeonKey, tt.h)
	h.npcH.SetTowerDesk(tt.h)
	h.combatH.SetPostBattleClearHook(func(ctx context.Context, id int64) {
		tt.h.AfterBattle(ctx, id)
		h.life.FlushPendingEvictAfterBattle(ctx, id)
	})
	return tt
}

func (tt *towerTrip) char(id int64) *domainchar.Character {
	tt.t.Helper()
	ch, err := tt.charSvc.GetByID(context.Background(), id)
	if err != nil {
		tt.t.Fatal(err)
	}
	return ch
}

func (tt *towerTrip) goIn(id int64) {
	tt.t.Helper()
	tt.click(id, apptower.KeeperNPC)
	tt.pick(id, "Khiêu chiến Ảo Ma Tháp")
}

func (tt *towerTrip) floor(id int64) int {
	tt.t.Helper()
	_, c, ok := tt.svc.ClimbFor(id)
	if !ok {
		tt.t.Fatalf("player %d is not climbing; heard %v", id, tt.said(id))
	}
	return c.Floor
}

func (tt *towerTrip) guardian(id int64) int {
	tt.t.Helper()
	return apptower.GuardianNPC(tt.floor(id))
}

func (tt *towerTrip) fight(id int64) *combatdomain.Battle {
	tt.t.Helper()
	tt.touch(id, tt.guardian(id))
	tt.pick(id, "Xin chỉ giáo")
	battle, err := tt.combatSvc.GetPlayerBattle(id)
	if err != nil || battle == nil {
		tt.t.Fatalf("no battle: %v; heard %v", err, tt.said(id))
	}
	return battle
}

func (tt *towerTrip) settle(id int64, side combatdomain.Side) {
	tt.t.Helper()
	battle := tt.fight(id)
	tt.combatSvc.EndBattle(context.Background(), battle, side)
	if _, err := tt.combatH.EndBattle(tt.ctx(id), []interface{}{battle.ID}); err != nil {
		tt.t.Fatal(err)
	}
}

func (tt *towerTrip) up(id int64) {
	tt.t.Helper()
	tt.click(id, apptower.TransportNPC)
	tt.pick(id, "Lên tầng tiếp theo")
}

func (tt *towerTrip) paidFloors(id int64) int64 {
	var sum int64
	for _, text := range tt.said(id) {
		var n int64
		if _, err := fmt.Sscanf(text, "Nhận %d EXP vượt tháp.", &n); err == nil {
			sum += n
		}
	}
	return sum
}
