// FIX_90 R1 tests: concurrent wallet updates during Start, CompleteByGold rollback, and CancelActive locking.
package autodungeon

import (
	"errors"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"
)

func TestFix90R1_StartPreservesConcurrentGoldGain(t *testing.T) {
	env := newTestEnv(120)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env.store.onReserve = func() {
		env.charRepo.mutateGold(70)
	}

	res := env.svc.Start(env.ctx, env.char.ID, 1)
	if !res.OK {
		t.Fatalf("Start failed: %#v", res)
	}
	if got := env.charRepo.getGold(); got != 170 {
		t.Fatalf("Start overwrote concurrent +70 gold: got=%d want=170", got)
	}
}

func TestFix90R1_StartPreservesConcurrentGoldSpend(t *testing.T) {
	env := newTestEnv(120)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env.store.onReserve = func() {
		env.charRepo.mutateGold(-70)
	}

	res := env.svc.Start(env.ctx, env.char.ID, 1)
	if !res.OK {
		t.Fatalf("Start failed: %#v", res)
	}
	if got := env.charRepo.getGold(); got != 30 {
		t.Fatalf("Start overwrote concurrent -70 gold: got=%d want=30", got)
	}
}

func TestFix90R1_StartSaveErrorRollbackPreservesConcurrentGold(t *testing.T) {
	t.Run("during_reserve", func(t *testing.T) {
		env := newTestEnv(120)
		day := gametime.DayKey(env.now)
		env.store.cleared[dungeonrun.MeHuyenKey] = 1
		env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
		env.store.onReserve = func() {
			env.charRepo.mutateGold(70)
		}
		env.featRepo.upsertErr = errors.New("save fail")

		res := env.svc.Start(env.ctx, env.char.ID, 1)
		if res.OK {
			t.Fatalf("Start must fail on saveState error")
		}
		if got := env.charRepo.getGold(); got != 170 {
			t.Fatalf("Start rollback overwrote concurrent +70 gold: got=%d want=170", got)
		}
		if env.charRepo.c.MoneyBind != 1000000 || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
			t.Fatalf("Start rollback did not restore silver/ticket/slot")
		}
	})

	t.Run("during_save_error", func(t *testing.T) {
		env := newTestEnv(120)
		env.store.cleared[dungeonrun.MeHuyenKey] = 1
		env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
		env.featRepo.onUpsert = func() {
			env.charRepo.mutateGold(70)
		}
		env.featRepo.upsertErr = errors.New("save fail")

		res := env.svc.Start(env.ctx, env.char.ID, 1)
		if res.OK {
			t.Fatalf("Start must fail on saveState error")
		}
		if got := env.charRepo.getGold(); got != 170 {
			t.Fatalf("Start save-error delta refund lost +70 gold: got=%d want=170", got)
		}
		if env.charRepo.c.MoneyBind != 1000000 {
			t.Fatalf("Start save-error must refund silver: got=%d want=1000000", env.charRepo.c.MoneyBind)
		}
	})
}

func TestFix90R1_CompleteByGoldSaveErrorPreservesConcurrentGold(t *testing.T) {
	env := newTestEnv(120)
	day := gametime.DayKey(env.now)
	seedState(t, env.featRepo, env.char.ID, &State{
		Day:    day,
		Active: &TaskItem{TID: 1, ReserveDay: day, StartMs: env.now.UnixMilli()},
	})
	env.featRepo.onUpsert = func() {
		env.charRepo.mutateGold(70)
	}
	env.featRepo.upsertErr = errors.New("save fail")

	res := env.svc.CompleteByGold(env.ctx, env.char.ID, 1, false)
	if res.OK {
		t.Fatalf("CompleteByGold must fail on saveState error")
	}
	if got := env.charRepo.getGold(); got != 170 {
		t.Fatalf("CompleteByGold rollback overwrote concurrent +70 gold: got=%d want=170", got)
	}
}

func TestFix90R1_CancelActiveWaitsForItemCharLock(t *testing.T) {
	env := newTestEnv(120)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("Start failed: %#v", res)
	}
	env.now = env.now.Add(6 * time.Minute)

	unlock := env.itemSvc.LockCharacter(env.char.ID)
	done := make(chan CancelResult, 1)
	go func() {
		done <- env.svc.Cancel(env.ctx, env.char.ID, 1)
	}()

	select {
	case res := <-done:
		unlock()
		t.Fatalf("cancelActive returned while itemSvc.LockCharacter was held: %#v", res)
	case <-time.After(60 * time.Millisecond):
	}

	env.charRepo.mutateGold(70)
	unlock()

	select {
	case res := <-done:
		if !res.OK || res.ExpGained <= 0 {
			t.Fatalf("cancelActive failed after lock release: %#v", res)
		}
		if got := env.charRepo.getGold(); got != 170 {
			t.Fatalf("cancelActive overwrote concurrent +70 gold: got=%d want=170", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancelActive deadlocked after lock release")
	}
}
