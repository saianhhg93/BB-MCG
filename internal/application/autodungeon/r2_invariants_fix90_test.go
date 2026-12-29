// FIX_90 R2 tests: book refund, bound refund items, slot release for restart, cancel char-update rollback, and difficulty ratios.
package autodungeon

import (
	"errors"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domainitem "mcgame-server/internal/domain/item"
)

func TestFix90R2_WaitingCancelRefundsBook3630(t *testing.T) {
	env := newTestEnv(99)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.DiTichKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env.itemRepo.addItem(env.char.ID, 6104, domainitem.SlotTypeBag, 1, 1, false)
	env.itemRepo.addItem(env.char.ID, BookTemplateID, domainitem.SlotTypeBag, 2, 2, false)

	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("start active tid 1 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 16); !res.OK {
		t.Fatalf("start waiting tid 16 failed: %#v", res)
	}
	if got := env.itemRepo.countTemplate(env.char.ID, BookTemplateID); got != 0 {
		t.Fatalf("expected 0 books after 2 starts, got %d", got)
	}
	if res := env.svc.Cancel(env.ctx, env.char.ID, 16); !res.OK || !res.Refunded {
		t.Fatalf("cancel waiting tid 16 failed: %#v", res)
	}
	if got := env.itemRepo.countTemplate(env.char.ID, BookTemplateID); got != 1 {
		t.Fatalf("waiting cancel must refund book 3630: got=%d want=1", got)
	}
}

func TestFix90R2_WaitingCancelRefundItemsAreBound(t *testing.T) {
	env := newTestEnv(99)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.DiTichKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env.itemRepo.addItem(env.char.ID, 6104, domainitem.SlotTypeBag, 1, 1, false)
	env.itemRepo.addItem(env.char.ID, BookTemplateID, domainitem.SlotTypeBag, 2, 2, false)

	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("start active tid 1 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 16); !res.OK {
		t.Fatalf("start waiting tid 16 failed: %#v", res)
	}
	if res := env.svc.Cancel(env.ctx, env.char.ID, 16); !res.OK || !res.Refunded {
		t.Fatalf("cancel waiting tid 16 failed: %#v", res)
	}

	items, err := env.itemRepo.FindByCharacterAndSlotType(env.ctx, env.char.ID, domainitem.SlotTypeBag)
	if err != nil {
		t.Fatalf("list bag failed: %v", err)
	}
	foundTicket, foundBook := false, false
	for _, it := range items {
		if it.TemplateID == 6104 {
			foundTicket = true
			if !it.IsBound {
				t.Fatalf("refunded ticket 6104 must be bound: %#v", it)
			}
		}
		if it.TemplateID == BookTemplateID {
			foundBook = true
			if !it.IsBound {
				t.Fatalf("refunded book 3630 must be bound: %#v", it)
			}
		}
	}
	if !foundTicket || !foundBook {
		t.Fatalf("missing refunded items: ticket=%v book=%v", foundTicket, foundBook)
	}
}

func TestFix90R2_WaitingCancelReleasesSlotForRestartSameDay(t *testing.T) {
	env := newTestEnv(120)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.store.cleared[dungeonrun.DiTichKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env.itemRepo.addItem(env.char.ID, 6104, domainitem.SlotTypeBag, 1, 1, false)

	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("start tid 1 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 16); !res.OK {
		t.Fatalf("start tid 16 failed: %#v", res)
	}
	if res := env.svc.Cancel(env.ctx, env.char.ID, 16); !res.OK || !res.Refunded {
		t.Fatalf("cancel tid 16 failed: %#v", res)
	}
	if res := env.svc.Start(env.ctx, env.char.ID, 16); !res.OK {
		t.Fatalf("restart tid 16 same day after waiting cancel must succeed: %#v", res)
	}
}

func TestFix90R2_CancelCharUpdateErrorRestoresStateAndBag(t *testing.T) {
	t.Run("active", func(t *testing.T) {
		env := newTestEnv(120)
		env.store.cleared[dungeonrun.MeHuyenKey] = 1
		env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
		if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
			t.Fatalf("start tid 1 failed: %#v", res)
		}
		before, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
		env.now = env.now.Add(6 * time.Minute)
		env.charRepo.updateErr = errors.New("db fail")

		res := env.svc.Cancel(env.ctx, env.char.ID, 1)
		if res.OK {
			t.Fatalf("active cancel must fail on charRepo.Update error")
		}
		after, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
		if after.Active == nil || after.Active.TID != 1 || after.Active.StartMs != before.Active.StartMs {
			t.Fatalf("active cancel error must restore active task: got=%#v want=%#v", after.Active, before.Active)
		}
	})

	t.Run("waiting", func(t *testing.T) {
		env := newTestEnv(99)
		env.store.cleared[dungeonrun.MeHuyenKey] = 1
		env.store.cleared[dungeonrun.DiTichKey] = 1
		env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
		env.itemRepo.addItem(env.char.ID, 6104, domainitem.SlotTypeBag, 1, 1, false)
		env.itemRepo.addItem(env.char.ID, BookTemplateID, domainitem.SlotTypeBag, 2, 2, false)
		if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
			t.Fatalf("start tid 1 failed: %#v", res)
		}
		if res := env.svc.Start(env.ctx, env.char.ID, 16); !res.OK {
			t.Fatalf("start tid 16 failed: %#v", res)
		}
		env.charRepo.updateErr = errors.New("db fail")

		res := env.svc.Cancel(env.ctx, env.char.ID, 16)
		if res.OK {
			t.Fatalf("waiting cancel must fail on charRepo.Update error")
		}
		after, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
		if len(after.Queue) != 1 || after.Queue[0].TID != 16 {
			t.Fatalf("waiting cancel error must restore queue item 16: %#v", after.Queue)
		}
		if env.itemRepo.countTemplate(env.char.ID, 6104) != 0 || env.itemRepo.countTemplate(env.char.ID, BookTemplateID) != 0 {
			t.Fatalf("waiting cancel error must undo refunded items")
		}
	})
}

func TestFix90R2_DifficultyRewardRatios(t *testing.T) {
	roll := func() float64 { return 0.99 }
	getReward := func(tid int) dungeonrun.PendingReward {
		env := newTestEnv(120)
		env.store.cleared[dungeonrun.HutMauKey] = 3
		env.itemRepo.addItem(env.char.ID, 3444, domainitem.SlotTypeBag, 0, 1, false)
		env.svc.SetRollFunc(roll)
		if res := env.svc.Start(env.ctx, env.char.ID, tid); !res.OK {
			t.Fatalf("start tid %d failed: %#v", tid, res)
		}
		st, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
		return st.Active.Reward
	}

	r10 := getReward(10)
	r11 := getReward(11)
	r12 := getReward(12)

	if r10.Exp <= 0 || r10.MoneyBind <= 0 {
		t.Fatalf("tid 10 reward must be positive: %#v", r10)
	}
	if r11.Exp != r10.Exp*125/100 || r11.MoneyBind != r10.MoneyBind*125/100 {
		t.Fatalf("tid 11 must be 125%% of tid 10: r10=%#v r11=%#v", r10, r11)
	}
	if r12.Exp != r10.Exp*150/100 || r12.MoneyBind != r10.MoneyBind*150/100 {
		t.Fatalf("tid 12 must be 150%% of tid 10: r10=%#v r12=%#v", r10, r12)
	}
	if !(r10.Exp < r11.Exp && r11.Exp < r12.Exp) {
		t.Fatalf("expected strictly increasing exp across difficulties: %d %d %d", r10.Exp, r11.Exp, r12.Exp)
	}
}
