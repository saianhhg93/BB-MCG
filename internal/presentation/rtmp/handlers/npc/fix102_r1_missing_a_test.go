// FIX_102 R1 missing rule tests M1-M6.
package npc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appzombielair "mcgame-server/internal/application/zombielair"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"

	"go.uber.org/zap/zaptest"
	"strconv"
)

type r1NoPendingRepo struct {
	*dtMemRunRepo
}

func (r *r1NoPendingRepo) SetMemberPendingReward(context.Context, int64, int64, dungeonrun.PendingReward) (bool, error) {
	return false, nil
}

type r1FailBattle struct {
	fail  bool
	inner zombielairhandler.Battles
}

func (b *r1FailBattle) StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error) {
	if b.fail {
		return nil, errors.New("battle start failed")
	}
	return b.inner.StartStageBattle(ctx, roster, mapID, channelID, enemies, playerInFront, bossCtx)
}

func (b *r1FailBattle) IsCharacterInBattle(charID int64) bool {
	return b.inner.IsCharacterInBattle(charID)
}

type r1FailTransport struct {
	ok    bool
	inner zombielairhandler.Transporter
}

func (t *r1FailTransport) TransportPlayer(charID int64, mapID, x, y int) bool {
	if !t.ok {
		return false
	}
	return t.inner.TransportPlayer(charID, mapID, x, y)
}

type r1FailUpdateRunRepo struct {
	*dtMemRunRepo
	failUpdate bool
}

func (r *r1FailUpdateRunRepo) UpdateProgress(ctx context.Context, id int64, p dungeonrun.Progress) (bool, error) {
	if r.failUpdate {
		return false, errors.New("update progress failed")
	}
	return r.dtMemRunRepo.UpdateProgress(ctx, id, p)
}

func TestFix102R1_M1_LeaveWithOwedBagRoomVsFullAndSetPendingFalse(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	if _, err := ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot))}); err != nil {
		t.Fatal(err)
	}
	ft.chars.failUpdate = true
	rvEnd(t, ft)
	ft.chars.failUpdate = false
	beforeExp := ft.char(1).Experience
	beforeMoney := ft.char(1).MoneyBind
	ft.h.OnLeave(run, 1)
	want := appzombielair.CorrectZombieReward(1, 120, false)
	if ft.char(1).Experience-beforeExp != want.Exp || ft.char(1).MoneyBind-beforeMoney != want.MoneyBind || ft.countItem(1, 3901) != 1 || rvPending(ft) != 0 {
		t.Fatalf("OnLeave with room did not pay immediately: exp=%d money=%d coins=%d pending=%d", ft.char(1).Experience-beforeExp, ft.char(1).MoneyBind-beforeMoney, ft.countItem(1, 3901), rvPending(ft))
	}

	ft2, run2 := rvOwe(t)
	rvEnd(t, ft2)
	ft2.h.OnLeave(run2, 1)
	if rvPending(ft2) != 1 {
		t.Fatalf("OnLeave with full bag lost debt: pending=%d", rvPending(ft2))
	}
	_, l2, _ := ft2.svc.RunOf(1)
	if len(l2.Pending) != 0 {
		t.Fatalf("handed off debt must be cleared from Ext.Pending, got %d", len(l2.Pending))
	}

	ft3, run3 := rvOwe(t)
	rvEnd(t, ft3)
	repo3 := &r1NoPendingRepo{dtMemRunRepo: ft3.runRepo}
	runs3 := dungeonrun.NewService(repo3)
	runs3.SetClock(func() time.Time { return ft3.now })
	if _, err := runs3.LoadActiveRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	svc3 := appzombielair.NewService(appzombielair.Deps{Runs: runs3, Chars: ft3.charSvc, Items: ft3.itemSvc, Data: ft3.gd, NowFn: func() time.Time { return ft3.now }})
	h3 := zombielairhandler.NewHandler(zombielairhandler.Deps{Lair: svc3, Runs: runs3, Chars: ft3.charSvc, Items: ft3.itemSvc, Data: ft3.gd, Server: ft3.srv, Logger: zaptest.NewLogger(t)})
	h3.OnPreLoginClose(context.Background(), run3, 1)
	_, l3, _ := svc3.RunOf(1)
	if len(l3.Pending) != 1 {
		t.Fatalf("SetPendingReward ok=false must NOT clear Pending, got %d", len(l3.Pending))
	}
}

func TestFix102R1_M2_PreLoginPaysOnceAndUpdatesChar(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	ft.chars.failUpdate = true
	ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
	ft.chars.failUpdate = false
	ch := ft.char(1)
	beforeExp, beforeMoney := ch.Experience, ch.MoneyBind
	want := appzombielair.CorrectZombieReward(1, 120, false)
	ft.h.OnPreLogin(ft.ctx(1), ch)
	if ch.Experience-beforeExp != want.Exp || ch.MoneyBind-beforeMoney != want.MoneyBind || ft.countItem(1, 3901) != 1 {
		t.Fatalf("OnPreLogin did not update char in-place: exp=%d money=%d coins=%d", ch.Experience-beforeExp, ch.MoneyBind-beforeMoney, ft.countItem(1, 3901))
	}
	ft.h.OnPreLogin(ft.ctx(1), ch)
	if ch.Experience-beforeExp != want.Exp || ft.countItem(1, 3901) != 1 {
		t.Fatalf("second OnPreLogin double paid: exp=%d coins=%d", ch.Experience-beforeExp, ft.countItem(1, 3901))
	}
}

func TestFix102R1_M3_SixtyMinExpiryWithLifeTickMidBattle(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	if _, err := ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot))}); err != nil {
		t.Fatal(err)
	}
	beforeExp := ft.char(1).Experience
	ft.now = ft.now.Add(61 * time.Minute)
	ft.h.Tick(context.Background())
	ft.life.Tick(context.Background(), ft.now)
	if _, _, ok := ft.svc.RunOf(1); !ok {
		t.Fatal("life.Tick closed run during battle")
	}
	rvEnd(t, ft)
	if _, _, ok := ft.svc.RunOf(1); ok {
		t.Fatal("run should close after battle ends")
	}
	if curMap, _ := ft.conns[1].GetSceneInfo(); curMap != 9 {
		t.Fatalf("player should be evicted to map 9, got %d", curMap)
	}
	want := appzombielair.CorrectZombieReward(1, 120, false)
	if ft.char(1).Experience-beforeExp != want.Exp || ft.countItem(1, 3901) != 1 {
		t.Fatalf("reward lost on expiry with room: exp=%d coins=%d", ft.char(1).Experience-beforeExp, ft.countItem(1, 3901))
	}
}

func TestFix102R1_M4_FifthZombieWonAfterTenMinExpiryClearsFloor(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	for floor := 1; floor <= 2; floor++ {
		l := ft.startFloor(1)
		for range 5 {
			z := ft.findZombie(l, true)
			ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
			_, l, _ = ft.svc.RunOf(1)
		}
		_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_next"})
	}
	l := ft.startFloor(1)
	for range 4 {
		z := ft.findZombie(l, true)
		ft.fightAndFinish(1, appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot), combatdomain.SidePlayer)
		_, l, _ = ft.svc.RunOf(1)
	}
	fifth := ft.findZombie(l, true)
	if _, err := ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, fifth.Slot))}); err != nil {
		t.Fatal(err)
	}
	ft.now = ft.now.Add(11 * time.Minute)
	ft.h.Tick(context.Background())
	_, l, _ = ft.svc.RunOf(1)
	if l.Phase != appzombielair.PhaseIdle {
		t.Fatalf("expected idle after 11m tick, got %q", l.Phase)
	}
	rvEnd(t, ft)
	_, l, _ = ft.svc.RunOf(1)
	if l.Found[3] != 5 || l.Phase != appzombielair.PhaseCleared || ft.countItem(1, 291) != 1 {
		t.Fatalf("5th win after expiry must clear floor 3 and grant 291: found=%d phase=%q gift=%d", l.Found[3], l.Phase, ft.countItem(1, 291))
	}
}

func TestFix102R1_M5_FailureRollbacksBattleSummonTransport(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	repo := &r1FailUpdateRunRepo{dtMemRunRepo: ft.runRepo}
	runs := dungeonrun.NewService(repo)
	runs.SetClock(func() time.Time { return ft.now })
	fb := &r1FailBattle{fail: true, inner: ft.combatH}
	tr := &r1FailTransport{ok: false, inner: ft.sceneH}
	logger := zaptest.NewLogger(t)
	charSvc := appchar.NewService(ft.chars, logger)
	svc := appzombielair.NewService(appzombielair.Deps{
		Runs: runs, Chars: charSvc, Items: ft.itemSvc, Daily: ft.daily, Data: ft.gd,
		Cfg: appzombielair.DefaultConfig(), NowFn: func() time.Time { return ft.now }, Roll: func(int) int { return 0 }, Logger: logger,
	})
	h := zombielairhandler.NewHandler(zombielairhandler.Deps{
		Lair: svc, Runs: runs, Groups: appgroup.NewService(ft.groupRepo), Chars: charSvc, Items: ft.itemSvc,
		Battles: fb, Scenes: tr, Places: places{ft.dtHarness}, Data: ft.gd, Server: ft.srv, Logger: logger,
	})
	ft.npcH.SetZombieLair(h)
	ft.npcH.SetDungeonRunService(runs)
	ft.sceneH.SetDungeonSpawns(runs)
	ft.sceneMgr.SetInstanceHooks(runs.IsRunMap, nil)
	ft.npcH.AddSpawnRunner(appzombielair.DungeonKey, h)

	ticket := domainitem.NewItem(1, 3902, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	ticket.StackCount = 1
	ticket.Properties = map[string]interface{}{"t": strconv.FormatInt(ft.now.Add(24*time.Hour).UnixMilli(), 10)}
	if err := ft.itemRepo.Create(context.Background(), ticket); err != nil {
		t.Fatal(err)
	}
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_enter"})
	if _, _, ok := svc.RunOf(1); ok {
		t.Fatal("transport failure must end run")
	}
	if ft.countItem(1, 3902) != 1 {
		t.Fatalf("transport failure must refund ticket, got %d", ft.countItem(1, 3902))
	}

	tr.ok = true
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_enter"})
	run, _, ok := svc.RunOf(1)
	if !ok {
		t.Fatal("expected run to start")
	}
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_start"})
	_, l, _ := svc.RunOf(1)
	z := ft.findZombie(l, true)
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot))})
	_, l, _ = svc.RunOf(1)
	if l.ActiveFight != nil {
		t.Fatal("failed StartStageBattle must clear ActiveFight")
	}

	_, _ = runs.MutateProgress(context.Background(), run.ID, func(p *dungeonrun.Progress) bool {
		cur := appzombielair.LairOf(p)
		cur.Floor = 3
		cur.Phase = appzombielair.PhaseCleared
		cur.Found[3] = 5
		return cur.Save(p) == nil
	})
	ft.conns[1].SetSceneInfo(appzombielair.MapFloor3, 1)
	ft.give(1, 3901, 12)
	repo.failUpdate = true
	_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{"zl_in_summon"})
	repo.failUpdate = false
	if ft.countItem(1, 3901) != 12 {
		t.Fatalf("failed SummonBoss must refund 12 coins, got %d", ft.countItem(1, 3901))
	}
}

func TestFix102R1_M6_InBattleRejectsInsideAndZeroHPBlocked(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	spawnID := appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot)
	ft.conns[1].SetBattleID("b-active")
	for _, fn := range []string{"zl_in_guide", "zl_in_start", "zl_in_next", "zl_in_summon", "zl_in_leave_ask", "zl_in_leave_yes"} {
		_, _ = ft.npcH.NpcScript(ft.ctx(1), []interface{}{fn})
	}
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(1938)})
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(spawnID)})
	ft.conns[1].SetBattleID("")
	if len(ft.all(1, "onList")) != 0 {
		t.Fatalf("in-battle must not open guide menu, got %v", ft.all(1, "onList"))
	}
	if _, _, ok := ft.svc.RunOf(1); !ok {
		t.Fatal("in-battle zl_in_leave_yes must not leave run")
	}
	_, l, _ = ft.svc.RunOf(1)
	if l.ActiveFight != nil {
		t.Fatal("in-battle click must not set ActiveFight")
	}

	ft.charRepo.chars[1].CurrentHP = 0
	_, _ = ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(spawnID)})
	_, l, _ = ft.svc.RunOf(1)
	if b, _ := ft.combatSvc.GetPlayerBattle(1); b != nil || l.ActiveFight != nil {
		t.Fatal("0 HP player must not start battle or set ActiveFight")
	}
}
