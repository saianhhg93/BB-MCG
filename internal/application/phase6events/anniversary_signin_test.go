// Unit tests for Anniversary Sign-In (ASI) application flows.
package phase6events

import (
	"context"
	"testing"
	"time"
)

type fakeASIItemGranter struct {
	granted [][2]int
}

func (f *fakeASIItemGranter) GrantItem(_ context.Context, _ int64, templateID, qty int) error {
	f.granted = append(f.granted, [2]int{templateID, qty})
	return nil
}

func TestAnniversarySignInFlows(t *testing.T) {
	ctx := context.Background()
	svc, repo := newTestPhase6EventsService()
	items := &fakeASIItemGranter{}
	svc.items = items
	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	svc.SetNowFunc(func() time.Time {
		return now
	})

	info := svc.GetASIInfo(ctx, 11)
	if info["today"] != "0920" {
		t.Fatalf("expected today=0920, got %v", info["today"])
	}
	dates, ok := info["date"].([]int)
	if !ok || len(dates) != asiDayCount {
		t.Fatalf("expected 6-element date slice, got %#v", info["date"])
	}
	if info["isGetBigAward"] != 0 {
		t.Fatalf("expected isGetBigAward=0, got %v", info["isGetBigAward"])
	}

	s0 := svc.ASISignIn(ctx, 11, 1)
	d0 := s0["date"].([]int)
	if d0[1] != 1 {
		t.Fatalf("expected day 1 signed, got %#v", d0)
	}
	_ = svc.ASISignIn(ctx, 11, 1)
	if len(items.granted) != 1 || items.granted[0] != [2]int{asiDailyItemID, 1} {
		t.Fatalf("expected idempotent daily grant of %d, got %#v", asiDailyItemID, items.granted)
	}

	charResign, r0 := svc.ASIReSignIn(ctx, 11, 0)
	if charResign == nil || repo.char.Gold != 4900 {
		t.Fatalf("expected 100 gold deducted -> 4900, got %d", repo.char.Gold)
	}
	if r0["date"].([]int)[0] != 1 {
		t.Fatalf("expected day 0 resigned, got %#v", r0["date"])
	}

	repo.char.Gold = 50
	_, rFail := svc.ASIReSignIn(ctx, 11, 2)
	if rFail["date"].([]int)[2] != 0 || repo.char.Gold != 50 {
		t.Fatalf("expected insufficient gold resign to fail cleanly, got %#v gold=%d", rFail["date"], repo.char.Gold)
	}

	bEarly := svc.GetASIBigAward(ctx, 11)
	if bEarly["isGetBigAward"] != 0 {
		t.Fatalf("expected big award blocked before all 6 days signed")
	}

	sInvalid := svc.ASISignIn(ctx, 11, 2)
	if sInvalid["date"].([]int)[2] != 0 {
		t.Fatalf("expected future day 2 ASISignIn on 0920 to be rejected, got %#v", sInvalid["date"])
	}

	for idx := 2; idx < asiDayCount; idx++ {
		now = time.Date(2026, 9, 19+idx, 12, 0, 0, 0, time.UTC)
		_ = svc.ASISignIn(ctx, 11, idx)
	}
	bDone := svc.GetASIBigAward(ctx, 11)
	if bDone["isGetBigAward"] != 1 {
		t.Fatalf("expected big award claimed, got %v", bDone["isGetBigAward"])
	}
	_ = svc.GetASIBigAward(ctx, 11)
	lastItem := items.granted[len(items.granted)-1]
	if lastItem != [2]int{asiBigItemID, 1} || len(items.granted) != 7 {
		t.Fatalf("expected 6 daily items + 1 big item (%d), got %#v", asiBigItemID, items.granted)
	}
}
