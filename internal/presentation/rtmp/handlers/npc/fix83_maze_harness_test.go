// FIX_83 harness: Mê Trận through the registered RPCs, the guide menus, real battles, scenes and logins.
package npc_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appmaze "mcgame-server/internal/application/maze"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	instancehandler "mcgame-server/internal/presentation/rtmp/handlers/instance"
	mazehandler "mcgame-server/internal/presentation/rtmp/handlers/maze"

	"go.uber.org/zap/zaptest"
)

type mazeStates struct {
	domainfeature.Repository
	rows map[int64]map[string]interface{}
	down bool
}

func (s *mazeStates) ListCharacterFeatureStates(_ context.Context, id int64) ([]*domainfeature.CharacterFeatureState, error) {
	if s.down {
		return nil, errors.New("state store is down")
	}
	if s.rows[id] == nil {
		return nil, nil
	}
	return []*domainfeature.CharacterFeatureState{{CharacterID: id, FeatureKey: domainfeature.FeatureMaze, State: s.rows[id]}}, nil
}

func (s *mazeStates) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if s.down {
		return errors.New("state store is down")
	}
	s.rows[st.CharacterID] = st.State
	return nil
}

type mazeGifts struct {
	medals, tasks []int
}

func (g *mazeGifts) AddMedalToBag(_ context.Context, _ int64, tid, count int) (int, int, error) {
	g.medals = append(g.medals, tid)
	return 1, count, nil
}

func (g *mazeGifts) RecordTask(_ context.Context, _ int64, taskID string, n int) error {
	if taskID == appmaze.ActivityID {
		g.tasks = append(g.tasks, n)
	}
	return nil
}

type mazeTrip struct {
	*dungeonTrip
	states *mazeStates
	gifts  *mazeGifts
	svc    *appmaze.Service
	h      *mazehandler.Handler
	calls  *infrartmp.RPCDispatcher
	now    time.Time
	dice   []int
	timers []func()
}

func newMazeTrip(t *testing.T, ids ...int64) *mazeTrip {
	t.Helper()
	d := newDungeonTrip(t, appmaze.ExitMapID, ids...)
	raw, err := os.ReadFile("../../../../application/maze/testdata/gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	for name, rows := range tables {
		if err := d.gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatal(err)
		}
	}
	mt := &mazeTrip{dungeonTrip: d, states: &mazeStates{rows: map[int64]map[string]interface{}{}}, gifts: &mazeGifts{}, now: time.Now()}
	for _, id := range ids {
		d.charRepo.chars[id].Level = 120
		d.charRepo.chars[id].Gold = 1000
		d.conns[id].GetSession().Protocol = "ws"
	}
	d.runSvc.SetClock(func() time.Time { return mt.now })
	logger := zaptest.NewLogger(t)
	mt.svc = appmaze.NewService(d.runSvc, mt.states, d.gd, logger)
	mt.svc.SetRandom(func(n int) int {
		if len(mt.dice) == 0 {
			return 0
		}
		got := mt.dice[0]
		mt.dice = mt.dice[1:]
		if got >= n {
			t.Fatalf("roll %d of %d", got, n)
		}
		return got
	})
	mt.h = mazehandler.NewHandler(mazehandler.Deps{
		Maze: mt.svc, Runs: d.runSvc, Groups: appgroup.NewService(d.groupRepo), Chars: d.charSvc, Items: d.itemSvc, Battles: d.combatH,
		Scenes: d.sceneH, Places: places{d.dtHarness}, Rewards: instancehandler.NewDungeonRewardService(d.runSvc, d.charSvc, d.itemSvc, logger),
		Medals: mt.gifts, Daily: mt.gifts, Data: d.gd, Server: d.srv, Logger: logger,
		Later: func(_ time.Duration, fn func()) { mt.timers = append(mt.timers, fn) },
	})
	mt.calls = infrartmp.NewRPCDispatcher(logger)
	mt.h.RegisterHandlers(mt.calls)
	stages := stagerun.NewDispatcher()
	stages.Register(appmaze.StageKey, mt.h.OnStageBattleEnd)
	d.combatSvc.SetStageBattleRecorder(stages)
	d.npcH.AddSpawnRunner(appmaze.DungeonKey, mt.h)
	d.life.SetLeaveHook(mt.h.OnLeave)
	d.combatH.SetPostBattleClearHook(func(ctx context.Context, id int64) {
		mt.h.AfterBattle(ctx, id)
		d.life.FlushPendingEvictAfterBattle(ctx, id)
	})
	return mt
}

func (mt *mazeTrip) call(id int64, method string, args ...interface{}) interface{} {
	mt.t.Helper()
	res, err := mt.calls.Dispatch(mt.conns[id], method, args)
	if err != nil {
		mt.t.Fatal(err)
	}
	return res
}

func (mt *mazeTrip) wait() {
	for len(mt.timers) > 0 {
		fn := mt.timers[0]
		mt.timers = mt.timers[1:]
		fn()
	}
}

func (mt *mazeTrip) goIn(id int64) {
	mt.t.Helper()
	if mt.call(id, "enterMaze") != true {
		mt.t.Fatalf("not let in; heard %v", mt.said(id))
	}
	mt.at(appmaze.MapID, id)
	mt.call(id, "getMazeData")
	mt.wait()
}

func (mt *mazeTrip) walk(id int64) *appmaze.Walk {
	mt.t.Helper()
	_, w, ok := mt.svc.WalkFor(id)
	if !ok {
		mt.t.Fatalf("player %d is not in the maze; heard %v", id, mt.said(id))
	}
	return w
}

func (mt *mazeTrip) edit(id int64, change map[string]interface{}) {
	mt.t.Helper()
	run, _, ok := mt.svc.WalkFor(id)
	if !ok {
		mt.t.Fatal("no walk to edit")
	}
	if _, err := mt.runSvc.MutateProgress(context.Background(), run.ID, func(p *dungeonrun.Progress) bool {
		var raw map[string]interface{}
		if err := json.Unmarshal(p.Ext, &raw); err != nil {
			mt.t.Fatal(err)
		}
		for k, v := range change {
			raw[k] = v
		}
		out, err := json.Marshal(raw)
		p.Ext = out
		return err == nil
	}); err != nil {
		mt.t.Fatal(err)
	}
}

func (mt *mazeTrip) open(id int64, cell int, dice ...int) {
	mt.t.Helper()
	mt.edit(id, map[string]interface{}{"cell": cell, "phase": "", "pos": 5})
	mt.dice = dice
}

func (mt *mazeTrip) char(id int64) *domainchar.Character {
	mt.t.Helper()
	ch, err := mt.charSvc.GetByID(context.Background(), id)
	if err != nil {
		mt.t.Fatal(err)
	}
	return ch
}

func (mt *mazeTrip) battle(id int64) *combatdomain.Battle {
	battle, _ := mt.combatSvc.GetPlayerBattle(id)
	return battle
}

func (mt *mazeTrip) settle(id int64, side combatdomain.Side) {
	mt.t.Helper()
	battle := mt.battle(id)
	if battle == nil {
		mt.t.Fatalf("no battle; heard %v", mt.said(id))
	}
	mt.combatSvc.EndBattle(context.Background(), battle, side)
	if _, err := mt.combatH.EndBattle(mt.ctx(id), []interface{}{battle.ID}); err != nil {
		mt.t.Fatal(err)
	}
}

func (mt *mazeTrip) lastDisc(id int64) int {
	pushes := mt.all(id, "showMazeDiscPanel")
	if len(pushes) == 0 {
		return 0
	}
	return pushes[len(pushes)-1][0].(map[string]interface{})["type"].(int)
}

func (mt *mazeTrip) firstSeat(id int64, itemID int) int {
	open := mt.walk(id).OpenPrizes()
	i := slices.IndexFunc(open, func(p appmaze.Prize) bool { return p.ItemID == itemID })
	if i < 0 {
		return 0
	}
	return open[i].Seat
}

func (mt *mazeTrip) fillBag(id int64) {
	mt.t.Helper()
	mt.charRepo.chars[id].BagSlots = 0
	for mt.bagHasRoom(id) {
		mt.give(id, 1977, 1)
	}
}
