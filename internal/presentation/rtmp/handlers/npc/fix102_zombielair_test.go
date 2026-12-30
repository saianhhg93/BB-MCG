// FIX_102 Part C tests: payloads, rewards, wrong zombie, invalid clicks, boss, retry, restart, timeouts and maze leave hook.
package npc_test

import (
	"context"
	"maps"
	"reflect"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appmaze "mcgame-server/internal/application/maze"
	appzombielair "mcgame-server/internal/application/zombielair"
	combatdomain "mcgame-server/internal/domain/combat"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"

	"go.uber.org/zap/zaptest"
)

func TestFix102_TenZombiePayloadsDoNotLeakAnswer(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	spawns := ft.runSvc.SpawnsFor(1, appzombielair.MapFloor1)
	if len(spawns) != 10 {
		t.Fatalf("expected 10 spawns, got %d", len(spawns))
	}
	var baseKeys []string
	for i, sp := range spawns {
		if sp.NPCID != appzombielair.ZombieSpawnNPC {
			t.Fatalf("spawn %d leaked NPCID %d, want %d", i, sp.NPCID, appzombielair.ZombieSpawnNPC)
		}
		payload := ft.sceneH.SpawnPayload(sp)
		if payload["nid"] != appzombielair.ZombieSpawnNPC || payload["resCode"] != int64(2060100000027) || payload["type"] != 19 {
			t.Fatalf("spawn %d payload mismatch: %#v", i, payload)
		}
		keys := make([]string, 0, len(payload))
		for k := range maps.Keys(payload) {
			keys = append(keys, k)
		}
		if baseKeys == nil {
			baseKeys = keys
		} else if !reflect.DeepEqual(sortedCopy(keys), sortedCopy(baseKeys)) {
			t.Fatalf("spawn %d has different key set: %v vs %v", i, keys, baseKeys)
		}
	}

	ft.charRepo.chars[1].BagSlots = 0
	for ft.bagHasRoom(1) {
		ft.give(1, 3902, 1)
	}
	right := ft.findZombie(l, true)
	wrong := ft.findZombie(l, false)
	ft.spies[1].mu.Lock()
	ft.spies[1].msgs = nil
	ft.spies[1].mu.Unlock()
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, right.Slot))})
	rightMsg := ft.said(1)
	ft.spies[1].mu.Lock()
	ft.spies[1].msgs = nil
	ft.spies[1].mu.Unlock()
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, wrong.Slot))})
	wrongMsg := ft.said(1)
	if !reflect.DeepEqual(rightMsg, wrongMsg) || len(rightMsg) == 0 {
		t.Fatalf("bag-full message differs between right (%v) and wrong (%v)", rightMsg, wrongMsg)
	}
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func TestFix102_RewardsByFloorAndLevel(t *testing.T) {
	for _, lv := range []int{50, 120, 160} {
		ft := newZLFullTrip(t, 1)
		ft.charRepo.chars[1].Level = lv
		run := ft.enter(1)
		for floor := 1; floor <= 3; floor++ {
			l := ft.startFloor(1)
			for n := 1; n <= 5; n++ {
				beforeExp := ft.char(1).Experience
				beforeMoney := ft.char(1).MoneyBind
				beforeCoins := ft.countItem(1, 3901)
				beforeGift := ft.countItem(1, 291)
				z := ft.findZombie(l, true)
				ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
				want := appzombielair.CorrectZombieReward(floor, lv, n == 5)
				gotExp := ft.char(1).Experience - beforeExp
				gotMoney := ft.char(1).MoneyBind - beforeMoney
				gotCoins := ft.countItem(1, 3901) - beforeCoins
				gotGift := ft.countItem(1, 291) - beforeGift
				if gotExp != want.Exp || gotMoney != want.MoneyBind || gotCoins != want.Coins || gotGift != want.ItemQty {
					t.Fatalf("lv=%d floor=%d n=%d: got (exp=%d money=%d coins=%d gift=%d) want (exp=%d money=%d coins=%d gift=%d)",
						lv, floor, n, gotExp, gotMoney, gotCoins, gotGift, want.Exp, want.MoneyBind, want.Coins, want.ItemQty)
				}
				_, l, _ = ft.svc.RunOf(1)
			}
			if floor < 3 {
				if _, err := ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_next"}); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestFix102_WrongZombieAndBattleLoss(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)

	wrong := ft.findZombie(l, false)
	ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, wrong.Slot), combatdomain.SidePlayer)
	if ft.countItem(1, 3901) != 0 {
		t.Fatalf("0 coins should stay 0, got %d", ft.countItem(1, 3901))
	}

	ft.give(1, 3901, 1)
	_, l, _ = ft.svc.RunOf(1)
	wrong = ft.findZombie(l, false)
	ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, wrong.Slot), combatdomain.SidePlayer)
	if ft.countItem(1, 3901) != 0 {
		t.Fatalf("1 coin minus 1 should be 0, got %d", ft.countItem(1, 3901))
	}

	ft.give(1, 3901, 5)
	_, l, _ = ft.svc.RunOf(1)
	wrong = ft.findZombie(l, false)
	ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, wrong.Slot), combatdomain.SidePlayer)
	if ft.countItem(1, 3901) != 4 {
		t.Fatalf("5 coins minus 1 should be 4, got %d", ft.countItem(1, 3901))
	}

	_, l, _ = ft.svc.RunOf(1)
	right := ft.findZombie(l, true)
	ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, right.Slot), combatdomain.SideEnemy)
	_, l, _ = ft.svc.RunOf(1)
	if l.Found[1] != 0 || ft.countItem(1, 3901) != 4 {
		t.Fatalf("loss must not change found (%d) or coins (%d)", l.Found[1], ft.countItem(1, 3901))
	}
	if _, alive := l.FindZombie(right.Slot); !alive {
		t.Fatal("lost zombie must remain alive")
	}
}

func TestFix102_InvalidSpawnClicksRejected(t *testing.T) {
	ft := newZLFullTrip(t, 1, 2)
	run1 := ft.enter(1)
	l1 := ft.startFloor(1)
	run2 := ft.enter(2)
	l2 := ft.startFloor(2)

	for _, raw := range []int{1927, 1928, 1942} {
		_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(raw)})
		if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil {
			t.Fatalf("raw template %d must be rejected", raw)
		}
	}
	otherSpawn := appzombielair.ZombieSpawnID(run2.ID, l2.Wave, l2.Zombies[0].Slot)
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(otherSpawn)})
	if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil {
		t.Fatal("other run spawn must be rejected")
	}

	z := ft.findZombie(l1, true)
	spawnID := appzombielair.ZombieSpawnID(run1.ID, l1.Wave, z.Slot)
	ft.fightAndFinish(1, spawnID, combatdomain.SidePlayer)
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(spawnID)})
	if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil {
		t.Fatal("defeated zombie spawn must be rejected")
	}
}

func TestFix102_BossSummonRefightAndNoDoubleGift(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	for floor := 1; floor <= 3; floor++ {
		l := ft.startFloor(1)
		for range 5 {
			z := ft.findZombie(l, true)
			ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
			_, l, _ = ft.svc.RunOf(1)
		}
		if floor < 3 {
			_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_next"})
		}
	}
	coins := ft.countItem(1, 3901)
	if coins != 15 {
		t.Fatalf("expected 15 coins after 3 cleared floors, got %d", coins)
	}
	if _, err := ft.svc.TakeCoins(context.Background(), 1, 4); err != nil {
		t.Fatal(err)
	}
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_summon"})
	_, l, _ := ft.svc.RunOf(1)
	if l.BossSummoned || ft.countItem(1, 3901) != 11 {
		t.Fatalf("11 coins must not summon boss: summoned=%v coins=%d", l.BossSummoned, ft.countItem(1, 3901))
	}

	ft.give(1, 3901, 1)
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_summon"})
	_, l, _ = ft.svc.RunOf(1)
	if !l.BossSummoned || ft.countItem(1, 3901) != 0 {
		t.Fatalf("12 coins must summon boss once: summoned=%v coins=%d", l.BossSummoned, ft.countItem(1, 3901))
	}
	bossID := appzombielair.BossSpawnID(run.ID)
	ft.fightAndFinish(1, bossID, combatdomain.SideEnemy)
	_, l, _ = ft.svc.RunOf(1)
	if l.BossDefeated {
		t.Fatal("boss loss must not mark defeated")
	}

	beforeExp := ft.char(1).Experience
	beforeMoney := ft.char(1).MoneyBind
	ft.fightAndFinish(1, bossID, combatdomain.SidePlayer)
	ft.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{
		StageKey: appzombielair.StageKey, StageFloor: 3, BossNID: appzombielair.BossSpawnNPC,
		InstanceRunID: run.ID, SpawnSlot: appzombielair.BossSlot, PlayerIDs: []int64{1}, Won: true,
	})
	ft.h.AfterBattle(context.Background(), 1)
	want := appzombielair.BossReward(120)
	if ft.countItem(1, 6741) != 1 || ft.char(1).Experience-beforeExp != want.Exp || ft.char(1).MoneyBind-beforeMoney != want.MoneyBind {
		t.Fatalf("boss reward mismatch: gifts=%d exp=%d money=%d want=%+v", ft.countItem(1, 6741), ft.char(1).Experience-beforeExp, ft.char(1).MoneyBind-beforeMoney, want)
	}
	if curMap, _ := ft.conns[1].GetSceneInfo(); curMap != appzombielair.MapFloor3 {
		t.Fatalf("must stay on floor 3 after boss until Leave, got map %d", curMap)
	}
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_leave_yes"})
	if curMap, _ := ft.conns[1].GetSceneInfo(); curMap != 9 {
		t.Fatalf("after Leave must return to map 9, got map %d", curMap)
	}
}

func TestFix102_RewardRetryAndServiceRestart(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)

	beforeExp := ft.char(1).Experience
	ft.chars.failUpdate = true
	ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
	ft.chars.failUpdate = false

	_, l, _ = ft.svc.RunOf(1)
	if len(l.Pending) != 1 || ft.char(1).Experience != beforeExp {
		t.Fatalf("failed payout must keep debt intact: pending=%d exp=%d", len(l.Pending), ft.char(1).Experience)
	}

	reloadedRuns := dungeonrun.NewService(ft.runRepo)
	reloadedRuns.SetClock(func() time.Time { return ft.now })
	if _, err := reloadedRuns.LoadActiveRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	logger := zaptest.NewLogger(t)
	reloadedSvc := appzombielair.NewService(appzombielair.Deps{
		Runs: reloadedRuns, Chars: ft.charSvc, Items: ft.itemSvc, Daily: ft.daily, Data: ft.gd,
		Cfg: appzombielair.DefaultConfig(), NowFn: func() time.Time { return ft.now }, Roll: func(int) int { return 0 }, Logger: logger,
	})
	reloadedH := zombielairhandler.NewHandler(zombielairhandler.Deps{
		Lair: reloadedSvc, Runs: reloadedRuns, Chars: ft.charSvc, Items: ft.itemSvc,
		Battles: ft.combatH, Scenes: ft.sceneH, Places: places{ft.dtHarness}, Data: ft.gd, Server: ft.srv, Logger: logger,
	})
	_, rl, ok := reloadedSvc.RunOf(1)
	if !ok || len(rl.Pending) != 1 || len(rl.Zombies) != 10 {
		t.Fatalf("after restart: ok=%v pending=%d zombies=%d", ok, len(rl.Pending), len(rl.Zombies))
	}
	reloadedH.OnLogin(1)
	reloadedH.OnLogin(1)
	want := appzombielair.CorrectZombieReward(1, 120, false)
	if ft.char(1).Experience-beforeExp != want.Exp || ft.countItem(1, 3901) != 1 {
		t.Fatalf("retry after restart must pay exactly once: exp=%d coins=%d", ft.char(1).Experience-beforeExp, ft.countItem(1, 3901))
	}
}

func TestFix102_FloorTimeoutAndRunExpiryMidBattle(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	if _, err := ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot))}); err != nil {
		t.Fatal(err)
	}
	battle, _ := ft.combatSvc.GetPlayerBattle(1)
	ft.now = ft.now.Add(5 * time.Minute)
	ft.h.Tick(context.Background())
	ft.now = ft.now.Add(5 * time.Minute)
	ft.h.Tick(context.Background())
	_, l, _ = ft.svc.RunOf(1)
	if l.Phase != appzombielair.PhaseIdle || len(l.Zombies) != 0 {
		t.Fatalf("after 10m tick: phase=%q zombies=%d", l.Phase, len(l.Zombies))
	}
	ft.now = ft.now.Add(55 * time.Minute)
	beforeExp := ft.char(1).Experience
	ft.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	if _, err := ft.combatH.EndBattle(ft.ctx(1), []interface{}{battle.ID}); err != nil {
		t.Fatal(err)
	}
	want := appzombielair.CorrectZombieReward(1, 120, false)
	if ft.char(1).Experience-beforeExp != want.Exp || ft.countItem(1, 3901) != 1 {
		t.Fatalf("mid-battle expiry must still pay reward: exp=%d coins=%d", ft.char(1).Experience-beforeExp, ft.countItem(1, 3901))
	}
}

func TestFix102_MazeLeaveHookStillRuns(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	ft.conns[1].GetSession().Protocol = "ws"
	run, err := ft.runSvc.CreateRun(context.Background(), appmaze.Spec(), 1, 1, 1, []int64{1})
	if err != nil {
		t.Fatal(err)
	}
	ft.conns[1].SetInstanceRunID(run.ID)
	ft.life.OnSceneLeaveRun(run.ID, 1, appmaze.MapID, 9)
	if len(ft.all(1, "leaveMaze")) != 1 {
		t.Fatalf("expected leaveMaze callback to fire, got %v", ft.all(1, "leaveMaze"))
	}
}
