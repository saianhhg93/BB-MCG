// FIX_107: the finance plan panel. The client writes "sliver", a plan can be bought three times and pays per piece, and
// the total award needs all four plans.
package phase6events

import (
	"context"
	"testing"
)

func TestManagePlanTotalAward(t *testing.T) {
	ctx := context.Background()
	w := newWorldWithPlans(t, "gold")
	if info := w.svc.GetManagePlanTotal(ctx, 11); info["num"] != 1 || info["take0"] != false {
		t.Fatalf("start: %+v", info)
	}
	if _, info := w.svc.TakeManagePlanAward(ctx, 11, "all", 0); info["take0"] != false || w.bag.Items[managePlanAllGiftID] != 0 {
		t.Fatalf("award given with one plan: %+v", info)
	}
	for _, plan := range []string{"sliver", "crystal", "diamond"} {
		if _, info := w.svc.BuyManagePlan(ctx, 11, plan, 1); info["isBuy"] != true || info["type"] != plan {
			t.Fatalf("buy %s: %+v", plan, info)
		}
	}
	for i := 0; i < 2; i++ {
		if _, info := w.svc.TakeManagePlanAward(ctx, 11, "all", 0); info["num"] != 4 || info["take0"] != true {
			t.Fatalf("take %d: %+v", i, info)
		}
	}
	if got := w.bag.Items[managePlanAllGiftID]; got != managePlanAllGiftQty {
		t.Fatalf("total award: %d items", got)
	}
}

func TestManagePlanPiecesAndLimit(t *testing.T) {
	ctx := context.Background()
	w := newWorldWithPlans(t, "gold")
	before := w.chars.Now().Gold
	w.svc.BuyManagePlan(ctx, 11, "sliver", 3)
	if _, info := w.svc.BuyManagePlan(ctx, 11, "sliver", 3); info["num"] != 3 {
		t.Fatalf("limit: %+v", info)
	}
	if w.svc.BuyManagePlan(ctx, 11, "nonsense", 1); before-w.chars.Now().Gold != 300 {
		t.Fatalf("paid %d gold, want 300", before-w.chars.Now().Gold)
	}
	w.svc.TakeManagePlanAward(ctx, 11, "sliver", 1)
	if got := w.bag.Items[4725]; got != 6 {
		t.Fatalf("three pieces gave %d items, want 6", got)
	}
}

func TestWorldCupOldPointsMoveToTheCharacter(t *testing.T) {
	w := newWorldWithPlans(t, "gold")
	c, info := w.svc.GetWorldCupFreePoint(context.Background(), 11)
	if c.WorldCupPoint != 60 || info["points"] != 60 {
		t.Fatalf("points %d, answer %+v", c.WorldCupPoint, info)
	}
	if c, _ = w.svc.AddWorldCupPointByGold(context.Background(), 11, 40); c.GoldWorldCup != 40 || c.WorldCupPoint != 60 {
		t.Fatalf("tickets %d points %d", c.GoldWorldCup, c.WorldCupPoint)
	}
}
