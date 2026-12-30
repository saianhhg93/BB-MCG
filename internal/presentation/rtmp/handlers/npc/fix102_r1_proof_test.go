// Proof tests for FIX_102 R1: quiet tick DB writes (B2), spawn ID leaks (B3), expiry mid-battle, and login close debt handoff (B1).
package npc_test

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appzombielair "mcgame-server/internal/application/zombielair"
	combatdomain "mcgame-server/internal/domain/combat"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"
)

type rvRepo struct {
	*dtMemRunRepo
	writes int
}

func (r *rvRepo) UpdateProgress(ctx context.Context, id int64, p dungeonrun.Progress) (bool, error) {
	r.writes++
	return r.dtMemRunRepo.UpdateProgress(ctx, id, p)
}

func TestFix102R1_TickQuietWritesZero(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	ft.enter(1)
	ft.startFloor(1)
	repo := &rvRepo{dtMemRunRepo: ft.runRepo}
	runs := dungeonrun.NewService(repo)
	runs.SetClock(func() time.Time { return ft.now })
	if _, err := runs.LoadActiveRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	svc := appzombielair.NewService(appzombielair.Deps{Runs: runs, Chars: ft.charSvc, Items: ft.itemSvc, Data: ft.gd, NowFn: func() time.Time { return ft.now }})
	h := zombielairhandler.NewHandler(zombielairhandler.Deps{Lair: svc, Runs: runs, Server: ft.srv})
	for range 30 {
		ft.now = ft.now.Add(2 * time.Second)
		h.Tick(context.Background())
	}
	if repo.writes != 0 {
		t.Fatalf("30 quiet ticks wrote %d times", repo.writes)
	}
}

func TestFix102R1_SpawnIDsDoNotLeakAnswer(t *testing.T) {
	leaks := 0
	for i := range 50 {
		l := appzombielair.NewLair(100)
		l.StartFloor(time.Now(), rand.New(rand.NewSource(int64(i))).Intn)
		ok := true
		for _, z := range l.Zombies {
			if z.Correct != (z.Slot < 5) {
				ok = false
			}
		}
		if ok {
			leaks++
		}
	}
	if leaks > 5 {
		t.Fatalf("lowest five ids are the right ones in %d of 50 rolls", leaks)
	}
}

func rvOwe(t *testing.T) (*zlFullTrip, *dungeonrun.Run) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	l := ft.startFloor(1)
	z := ft.findZombie(l, true)
	if _, err := ft.npcH.ClickNpc(ft.ctx(1), []interface{}{float64(appzombielair.ZombieSpawnID(run.ID, l.Wave, z.Slot))}); err != nil {
		t.Fatal(err)
	}
	for ft.bagHasRoom(1) {
		ft.give(1, 3902, 1)
	}
	return ft, run
}

func rvEnd(t *testing.T, ft *zlFullTrip) {
	b, _ := ft.combatSvc.GetPlayerBattle(1)
	if b == nil {
		t.Fatal("no battle")
	}
	ft.combatSvc.EndBattle(context.Background(), b, combatdomain.SidePlayer)
	if _, err := ft.combatH.EndBattle(ft.ctx(1), []interface{}{b.ID}); err != nil {
		t.Fatal(err)
	}
}

func rvPending(ft *zlFullTrip) int {
	recs, _ := ft.runSvc.ListPendingRewards(context.Background(), 1)
	return len(recs)
}

func TestFix102R1_ExpiryWithLifecycleTickMidBattle(t *testing.T) {
	ft, _ := rvOwe(t)
	ft.now = ft.now.Add(61 * time.Minute)
	ft.h.Tick(context.Background())
	ft.life.Tick(context.Background(), ft.now)
	if _, _, ok := ft.svc.RunOf(1); !ok {
		t.Fatal("run closed during the battle")
	}
	rvEnd(t, ft)
	if _, _, ok := ft.svc.RunOf(1); ok {
		t.Fatal("run still open")
	}
	if rvPending(ft) != 1 {
		t.Fatalf("debt with a full bag lost at timeout: %d", rvPending(ft))
	}
}

func TestFix102R1_OtherChannelOrExpiredLoginKeepsDebt(t *testing.T) {
	ft, _ := rvOwe(t)
	rvEnd(t, ft)
	_, l, _ := ft.svc.RunOf(1)
	if len(l.Pending) != 1 {
		t.Fatalf("setup pending=%d", len(l.Pending))
	}
	ft.now = ft.now.Add(61 * time.Minute)
	ch := ft.char(1)
	ch.MapID = 2010
	ft.h.OnPreLogin(ft.ctx(1), ch)
	ft.life.HandlePreLogin(ft.ctx(1), ch)
	if _, _, ok := ft.svc.RunOf(1); ok {
		t.Fatal("run still open")
	}
	if rvPending(ft) != 1 {
		t.Fatalf("debt lost at login: %d", rvPending(ft))
	}
}
