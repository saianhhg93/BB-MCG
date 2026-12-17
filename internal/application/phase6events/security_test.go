// Exploit regression tests for Phase 6C events.
package phase6events

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
)

type spyItemGranter struct {
	granted map[int]int
}

func (g *spyItemGranter) GrantItem(_ context.Context, _ int64, tid, qty int) error {
	if g.granted == nil {
		g.granted = make(map[int]int)
	}
	g.granted[tid] += qty
	return nil
}

func TestPhase6Events_ExploitGuards(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "Exploiter", 1, 1)
	c.ID = 77
	c.Gold = 100
	items := &spyItemGranter{}
	svc := NewService(nil, &fakeCharRepo{char: c}, nil, &fakeGD{}, items, nil)

	svc.GetAnniTurnTableAward(ctx, 77, 999999)
	if len(items.granted) != 0 {
		t.Fatalf("GetAnniTurnTableAward granted forged item without pending spin: %#v", items.granted)
	}

	_, _, rec, _ := svc.ExchangeWaWaItem(ctx, 77, 999999, 0)
	if rec != nil {
		t.Fatalf("ExchangeWaWaItem allowed non-catalog item: %#v", rec)
	}

	_, _, code := svc.BuyMonthWelfareItem(ctx, 77, 999999)
	if code != 0 {
		t.Fatalf("BuyMonthWelfareItem allowed non-catalog item")
	}

	_, mjjLT, _ := svc.BuyManJiuJianItem(ctx, 77, "999999-1", "1-999")
	if len(mjjLT) != 0 {
		t.Fatalf("BuyManJiuJianItem allowed forged item: %#v", mjjLT)
	}

	_, bought := svc.AddDragonBallNum(ctx, 77, 5, 1)
	if bought != 0 || c.Gold != 100 {
		t.Fatalf("AddDragonBallNum should charge 250g and fail at 100g, got bought=%d gold=%d", bought, c.Gold)
	}

	_, tb := svc.FreshCharTreasureBowl(ctx, 77, 0)
	c.Gold = 0
	_, tbUnpaid := svc.FreshCharTreasureBowl(ctx, 77, 0)
	if tb["type"] != 1 || tbUnpaid["type"] != 0 {
		t.Fatalf("FreshCharTreasureBowl paid vs unpaid mismatch: %v vs %v", tb, tbUnpaid)
	}
}
