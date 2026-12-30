// FIX_102 Part C harness: Zombie Lair wired through real npc, scene, combat, lifecycle, stageDispatcher and maze hooks.
package npc_test

import (
	"context"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appmaze "mcgame-server/internal/application/maze"
	"mcgame-server/internal/application/stagerun"
	appzombielair "mcgame-server/internal/application/zombielair"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	mazehandler "mcgame-server/internal/presentation/rtmp/handlers/maze"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap/zaptest"
	"strconv"
)

type zlFullTrip struct {
	*dungeonTrip
	chars  *zlWrapCharRepo
	daily  *zlMemDaily
	svc    *appzombielair.Service
	h      *zombielairhandler.Handler
	mazeH  *mazehandler.Handler
	stages *stagerun.Dispatcher
	now    time.Time
}

func newZLFullTrip(t *testing.T, ids ...int64) *zlFullTrip {
	t.Helper()
	d := newDungeonTrip(t, 9, ids...)
	loadZLGameData(t, d.gd)
	for _, id := range ids {
		d.charRepo.chars[id].Level = 120
		d.charRepo.chars[id].BagSlotNum = 30
	}
	if len(ids) > 1 {
		d.groupRepo = &dtMemGroupRepo{}
	}
	ft := &zlFullTrip{
		dungeonTrip: d,
		chars:       &zlWrapCharRepo{Repository: d.charRepo},
		daily:       newZLMemDaily(),
		now:         time.Date(2027, 8, 16, 10, 0, 0, 0, gametime.ICT),
	}
	d.runSvc.SetClock(func() time.Time { return ft.now })
	logger := zaptest.NewLogger(t)
	charSvc := appchar.NewService(ft.chars, logger)
	ft.svc = appzombielair.NewService(appzombielair.Deps{
		Runs: d.runSvc, Chars: charSvc, Items: d.itemSvc, Daily: ft.daily, Data: d.gd,
		Cfg: appzombielair.DefaultConfig(), NowFn: func() time.Time { return ft.now }, Roll: func(int) int { return 0 }, Logger: logger,
	})
	ft.h = zombielairhandler.NewHandler(zombielairhandler.Deps{
		Lair: ft.svc, Runs: d.runSvc, Groups: appgroup.NewService(d.groupRepo), Chars: charSvc, Items: d.itemSvc,
		Battles: d.combatH, Scenes: d.sceneH, Places: places{d.dtHarness}, Data: d.gd, Server: d.srv,
		OpenShop: d.npcH.OpenShop, Logger: logger,
	})
	mazeSvc := appmaze.NewService(d.runSvc, &mazeStates{rows: map[int64]map[string]interface{}{}}, d.gd, logger)
	ft.mazeH = mazehandler.NewHandler(mazehandler.Deps{
		Maze: mazeSvc, Runs: d.runSvc, Groups: appgroup.NewService(d.groupRepo), Chars: charSvc, Items: d.itemSvc,
		Battles: d.combatH, Scenes: d.sceneH, Places: places{d.dtHarness}, Data: d.gd, Server: d.srv, Logger: logger,
	})
	ft.stages = stagerun.NewDispatcher()
	for _, spec := range dungeonrun.AllSpecs() {
		ft.stages.Register(spec.StageKey, func(ctx context.Context, ev appcombat.StageBattleResult) {
			d.runSvc.OnStageBattleEnd(ctx, ev, nil, nil)
		})
	}
	ft.stages.Register(appzombielair.StageKey, ft.h.OnStageBattleEnd)
	ft.stages.Register(appmaze.StageKey, ft.mazeH.OnStageBattleEnd)
	d.combatSvc.SetStageBattleRecorder(ft.stages)
	d.npcH.SetZombieLair(ft.h)
	d.sceneH.AddEventSpawns(ft.h)
	d.npcH.AddSpawnRunner(appzombielair.DungeonKey, ft.h)
	d.life.SetLeaveHook(func(run *dungeonrun.Run, charID int64) {
		ft.mazeH.OnLeave(run, charID)
		ft.h.OnLeave(run, charID)
	})
	d.life.SetPreLoginCloseHook(ft.h.OnPreLoginClose)
	d.combatH.SetPostBattleClearHook(func(ctx context.Context, charID int64) {
		ft.h.AfterBattle(ctx, charID)
		d.life.FlushPendingEvictAfterBattle(ctx, charID)
	})
	return ft
}

func (ft *zlFullTrip) enter(id int64) *dungeonrun.Run {
	ft.t.Helper()
	ticket := domainitem.NewItem(id, 3902, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	ticket.StackCount = 1
	ticket.Properties = map[string]interface{}{"t": strconv.FormatInt(ft.now.Add(24*time.Hour).UnixMilli(), 10)}
	if err := ft.itemRepo.Create(context.Background(), ticket); err != nil {
		ft.t.Fatal(err)
	}
	if _, err := ft.npcH.NpcScript(ft.ctx(id), []interface{}{"zl_enter"}); err != nil {
		ft.t.Fatal(err)
	}
	run, _, ok := ft.svc.RunOf(id)
	if !ok {
		ft.t.Fatalf("player %d not in zombie lair; heard %v", id, ft.said(id))
	}
	return run
}

func (ft *zlFullTrip) startFloor(id int64) *appzombielair.Lair {
	ft.t.Helper()
	if _, err := ft.npcH.NpcScript(ft.ctx(id), []interface{}{"zl_in_start"}); err != nil {
		ft.t.Fatal(err)
	}
	_, l, ok := ft.svc.RunOf(id)
	if !ok || l.Phase != appzombielair.PhaseHunt {
		ft.t.Fatalf("floor not started: ok=%v lair=%+v heard=%v", ok, l, ft.said(id))
	}
	return l
}

func (ft *zlFullTrip) findZombie(l *appzombielair.Lair, correct bool) appzombielair.Zombie {
	ft.t.Helper()
	for _, z := range l.Zombies {
		if !z.Defeated && z.Correct == correct {
			return z
		}
	}
	ft.t.Fatalf("no alive zombie with correct=%v", correct)
	return appzombielair.Zombie{}
}

func (ft *zlFullTrip) fightAndFinish(id int64, spawnID int, side combatdomain.Side) {
	ft.t.Helper()
	if _, err := ft.npcH.ClickNpc(ft.ctx(id), []interface{}{float64(spawnID)}); err != nil {
		ft.t.Fatal(err)
	}
	battle, _ := ft.combatSvc.GetPlayerBattle(id)
	if battle == nil {
		ft.t.Fatalf("no battle started for spawn %d; heard %v", spawnID, ft.said(id))
	}
	ft.combatSvc.EndBattle(context.Background(), battle, side)
	if _, err := ft.combatH.EndBattle(ft.ctx(id), []interface{}{battle.ID}); err != nil {
		ft.t.Fatal(err)
	}
}

func (ft *zlFullTrip) countItem(charID int64, tid int) int {
	items, _ := ft.itemSvc.GetAllItems(context.Background(), charID)
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	return total
}

func (ft *zlFullTrip) char(id int64) *domainchar.Character {
	ch, err := ft.charSvc.GetByID(context.Background(), id)
	if err != nil {
		ft.t.Fatal(err)
	}
	return ch
}
