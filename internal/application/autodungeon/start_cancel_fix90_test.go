// FIX_90 Part C tests: all 8 Start checks, rollback on every failure step, concurrency, and active/waiting Cancel.
package autodungeon

import (
	"errors"
	"sync"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"
)

func TestFix90C_StartChecks1To8(t *testing.T) {
	env := newTestEnv(120)
	day := gametime.DayKey(env.now)
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 3, false)
	env.itemRepo.addItem(env.char.ID, 3444, domainitem.SlotTypeBag, 1, 2, false)
	env.itemRepo.addItem(env.char.ID, 293, domainitem.SlotTypeBag, 2, 2, false)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.HutMauKey] = 1
	env.store.cleared[dungeonrun.DesertTreasureKey] = 1

	for _, tid := range []int{13, 14, 15} {
		res := env.svc.Start(env.ctx, env.char.ID, tid)
		if res.OK || res.Message != "Phụ bản này chưa mở." {
			t.Fatalf("tid %d must reject unopened: %#v", tid, res)
		}
	}
	for _, tid := range []int{5, 6, 8, 9} {
		res := env.svc.Start(env.ctx, env.char.ID, tid)
		if res.OK || res.Message != "Phụ bản này hiện chỉ có độ Dễ." {
			t.Fatalf("tid %d must reject non-easy: %#v", tid, res)
		}
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 999); res.OK || res.Message == "" {
		t.Fatalf("unknown tid must reject: %#v", res)
	}

	env.charRepo.c.Level = 119
	if res := env.svc.Start(env.ctx, env.char.ID, 10); res.OK {
		t.Fatalf("level 119 must fail min level 120 for quy_hut_mau: %#v", res)
	}
	env.charRepo.c.Level = 120

	env.runs.active[env.char.ID] = &dungeonrun.Run{ID: 1, Dungeon: dungeonrun.MeHuyenKey}
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("active dungeon run must block auto start: %#v", res)
	}
	delete(env.runs.active, env.char.ID)

	if res := env.svc.Start(env.ctx, env.char.ID, 12); res.OK {
		t.Fatalf("cleared diff 1 must not allow diff 3: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 10); !res.OK {
		t.Fatalf("valid start tid 10 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 11); res.OK {
		t.Fatalf("duplicate dungeon key (quy_hut_mau diff 2 while diff 1 active) must fail: %#v", res)
	}
	if env.itemRepo.countTemplate(env.char.ID, 3444) != 1 {
		t.Fatalf("rejected duplicate must not take ticket 3444, left=%d", env.itemRepo.countTemplate(env.char.ID, 3444))
	}

	seedState(t, env.featRepo, env.char.ID, &State{Day: day, StartedToday: DailyStartLimit})
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("6th start in day must be rejected: %#v", res)
	}
	seedState(t, env.featRepo, env.char.ID, &State{Day: day})

	env.runs.rewarded[dungeonrun.MeHuyenKey] = true
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("already rewarded today must reject: %#v", res)
	}
	delete(env.runs.rewarded, dungeonrun.MeHuyenKey)

	if res := env.svc.Start(env.ctx, env.char.ID, 2); !res.OK {
		t.Fatalf("first desert treasure auto start failed: %#v", res)
	}
	seedState(t, env.featRepo, env.char.ID, &State{Day: day})
	if res := env.svc.Start(env.ctx, env.char.ID, 2); res.OK {
		t.Fatalf("second desert treasure auto start same day must be rejected by reservation: %#v", res)
	}

	env.charRepo.c.MoneyBind = 1000
	env.charRepo.c.Money = 1000
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("insufficient silver must fail: %#v", res)
	}
	env.charRepo.c.MoneyBind = 500000
	env.charRepo.c.Level = 99
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK {
		t.Fatalf("level 99 with no book 3630 must fail: %#v", res)
	}
	if env.itemRepo.countTemplate(env.char.ID, 3018) != 3 {
		t.Fatalf("failed starts must not consume ticket 3018")
	}
	if env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("failed starts must not leave reservation for me_huyen")
	}
}

func TestFix90C_StartRollbackAndConcurrency(t *testing.T) {
	env := newTestEnv(99)
	day := gametime.DayKey(env.now)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeQuestBag, 0, 1, false)
	env.itemRepo.addItem(env.char.ID, BookTemplateID, domainitem.SlotTypeBag, 0, 1, false)
	env.charRepo.c.MoneyBind = 60000
	env.charRepo.c.Money = 100000

	env.store.reserveErr = errors.New("reserve fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 1 {
		t.Fatalf("reserve fail must not mutate items: %#v", res)
	}
	env.store.reserveErr = nil

	env.itemRepo.deleteErr = errors.New("ticket take fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("item take fail must release reservation: %#v", res)
	}
	env.itemRepo.deleteErr = nil

	env.charRepo.updateErr = errors.New("silver fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 1 || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("silver update fail must restore ticket, book, and release reservation: %#v", res)
	}
	env.charRepo.updateErr = nil

	env.featRepo.upsertErr = errors.New("save fail")
	if res := env.svc.Start(env.ctx, env.char.ID, 1); res.OK || env.charRepo.c.MoneyBind != 60000 || env.charRepo.c.Money != 100000 || env.itemRepo.countTemplate(env.char.ID, 3018) != 1 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 1 || env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
		t.Fatalf("saveState fail must restore silver, ticket, book, and reservation: %#v mb=%d m=%d", res, env.charRepo.c.MoneyBind, env.charRepo.c.Money)
	}
	env.featRepo.upsertErr = nil

	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if env.svc.Start(env.ctx, env.char.ID, 1).OK {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent Start must succeed once, got %d", wins)
	}
	if env.charRepo.c.MoneyBind != 0 || env.charRepo.c.Money != 60000 {
		t.Fatalf("silver must deduct MoneyBind first once: mb=%d m=%d", env.charRepo.c.MoneyBind, env.charRepo.c.Money)
	}
}

func TestFix90C_CancelActiveBoundaries(t *testing.T) {
	cases := []struct {
		name    string
		elapsed time.Duration
		battles int64
	}{
		{"0s", 0, 0},
		{"2m59s", 179 * time.Second, 0},
		{"3m00s", 180 * time.Second, 1},
		{"9m00s", 9 * time.Minute, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestEnv(120)
			day := gametime.DayKey(env.now)
			env.store.cleared[dungeonrun.MeHuyenKey] = 1
			env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
			if !env.svc.Start(env.ctx, env.char.ID, 1).OK {
				t.Fatalf("start failed")
			}
			st, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
			wantExp := st.Active.Reward.Exp * tc.battles / 6
			env.now = env.now.Add(tc.elapsed)
			res := env.svc.Cancel(env.ctx, env.char.ID, 1)
			if !res.OK || res.ExpGained != wantExp || env.charRepo.c.Experience != wantExp {
				t.Fatalf("elapsed %v: got ok=%v exp=%d charExp=%d want=%d", tc.elapsed, res.OK, res.ExpGained, env.charRepo.c.Experience, wantExp)
			}
			if !env.store.reserved[env.store.key(env.char.ID, dungeonrun.MeHuyenKey, day)] {
				t.Fatalf("active cancel must NOT release daily reservation")
			}
			if dup := env.svc.Cancel(env.ctx, env.char.ID, 1); dup.OK || dup.ExpGained != 0 {
				t.Fatalf("double active cancel must not grant exp twice: %#v", dup)
			}
		})
	}
}

func TestFix90C_CancelWaitingFullBagAndRollover(t *testing.T) {
	env := newTestEnv(120)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.DiTichKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 2, false)
	env.itemRepo.addItem(env.char.ID, 6104, domainitem.SlotTypeBag, 1, 2, false)
	env.charRepo.c.MoneyBind = 60000
	env.charRepo.c.Money = 500000

	if !env.svc.Start(env.ctx, env.char.ID, 1).OK || !env.svc.Start(env.ctx, env.char.ID, 16).OK {
		t.Fatalf("start tid 1 and queued tid 16 failed")
	}

	env.featRepo.upsertErr = errors.New("save down")
	if res := env.svc.Cancel(env.ctx, env.char.ID, 1); res.OK || env.charRepo.c.Experience != 0 {
		t.Fatalf("cancel save failure must pay 0 exp: %#v", res)
	}
	env.featRepo.upsertErr = nil

	for s := 0; s < 36; s++ {
		env.itemRepo.addItem(env.char.ID, 9999, domainitem.SlotTypeBag, s, 1, true)
	}
	fullRes := env.svc.Cancel(env.ctx, env.char.ID, 16)
	if fullRes.OK || fullRes.Message != "Túi đồ đã đầy, không thể hủy phụ bản đang chờ." {
		t.Fatalf("cancel waiting with full bag must reject with message: %#v", fullRes)
	}
	env.itemRepo.clearTemplate(env.char.ID, 9999)

	env2 := newTestEnv(120)
	env2.store.cleared[dungeonrun.MeHuyenKey] = 1
	env2.store.cleared[dungeonrun.DiTichKey] = 1
	env2.itemRepo.addItem(env2.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env2.itemRepo.addItem(env2.char.ID, 6104, domainitem.SlotTypeBag, 1, 1, false)
	env2.charRepo.c.MoneyBind = 150000
	env2.charRepo.c.Money = 300000
	if !env2.svc.Start(env2.ctx, env2.char.ID, 1).OK || !env2.svc.Start(env2.ctx, env2.char.ID, 16).OK {
		t.Fatalf("env2 start failed")
	}
	wRes := env2.svc.Cancel(env2.ctx, env2.char.ID, 16)
	if !wRes.OK || !wRes.Refunded {
		t.Fatalf("waiting cancel failed: %#v", wRes)
	}
	if env2.charRepo.c.MoneyBind != 50000 || env2.charRepo.c.Money != 300000 {
		t.Fatalf("waiting cancel must refund exact split: mb=%d m=%d", env2.charRepo.c.MoneyBind, env2.charRepo.c.Money)
	}
	if env2.itemRepo.countTemplate(env2.char.ID, 6104) != 1 {
		t.Fatalf("waiting cancel must refund ticket 6104")
	}
	stAfter, _, _ := env2.svc.loadState(env2.ctx, env2.char.ID, env2.now)
	if stAfter.FreeUsed != 1 || stAfter.StartedToday != 1 {
		t.Fatalf("waiting cancel same day must refund free quota and startedToday: %#v", stAfter)
	}

	dayOld := gametime.DayKey(env.now)
	env.now = env.now.Add(24 * time.Hour)
	dayNew := gametime.DayKey(env.now)
	seedState(t, env.featRepo, env.char.ID, &State{
		Day:          dayNew,
		FreeUsed:     0,
		StartedToday: 0,
		Active:       &TaskItem{TID: 4, ReserveDay: dayNew, StartMs: env.now.UnixMilli()},
		Queue:        []TaskItem{{TID: 16, ReserveDay: dayOld, Paid: PaymentRecord{MoneyBind: 50000, Money: 150000, UsedFree: true, TicketTemplate: 6104}}},
	})
	env.store.reserved[env.store.key(env.char.ID, dungeonrun.DiTichKey, dayOld)] = true
	if res := env.svc.Cancel(env.ctx, env.char.ID, 16); !res.OK || !res.Refunded {
		t.Fatalf("post-midnight waiting cancel failed: %#v", res)
	}
	stRoll, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
	if stRoll.FreeUsed != 0 || stRoll.StartedToday != 0 {
		t.Fatalf("post-midnight cancel must not decrement new day counters: %#v", stRoll)
	}
	if env.store.reserved[env.store.key(env.char.ID, dungeonrun.DiTichKey, dayOld)] {
		t.Fatalf("post-midnight cancel must release old ReserveDay slot")
	}
}
