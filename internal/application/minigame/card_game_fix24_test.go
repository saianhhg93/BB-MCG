// Regression tests for FIX_24 CardGamePoker: 1..6 card values, hand evaluation, swap gold, SoulPoints rewards, and play-time cap.
package minigame

import (
	"context"
	"fmt"
	"testing"
)

func TestCardGame_EvaluateHandRanksAndAwardFormula(t *testing.T) {
	cases := []struct {
		cards    [5]int
		wantRank int
	}{
		{[5]int{6, 6, 6, 6, 6}, 1},
		{[5]int{2, 3, 4, 5, 6}, 2},
		{[5]int{5, 1, 2, 3, 4}, 2},
		{[5]int{4, 4, 2, 4, 4}, 3},
		{[5]int{3, 5, 3, 5, 3}, 4},
		{[5]int{1, 2, 3, 4, 6}, 5},
		{[5]int{1, 3, 4, 5, 6}, 5},
		{[5]int{2, 3, 4, 5, 3}, 5},
		{[5]int{2, 2, 2, 4, 6}, 6},
		{[5]int{1, 1, 3, 3, 6}, 7},
		{[5]int{1, 1, 3, 5, 6}, 8},
		{[5]int{1, 2, 4, 5, 6}, 9},
	}
	for _, tc := range cases {
		if got := EvaluateCardHandRank(tc.cards); got != tc.wantRank {
			t.Fatalf("EvaluateCardHandRank(%v) = %d, want %d", tc.cards, got, tc.wantRank)
		}
	}

	if got := ComputeCardCrystalAward(8, 101); got != 2723 {
		t.Fatalf("Lv101 rank 8 award = %d, want 2723", got)
	}
	if got := ComputeCardCrystalAward(9, 60); got != 300 {
		t.Fatalf("Lv60 rank 9 award = %d, want 300", got)
	}
}

func TestCardGame_FullRoundLifecycleAntiDupeAndPlayCap(t *testing.T) {
	ctx := context.Background()
	svc, store := newTestMinigameService()
	store.char.Level = 101
	store.char.Gold = 500
	store.char.SoulPoints = 630

	init0 := svc.InitCardPlayPanel(ctx, 1)
	if init0["flag"] != true || init0["now"] != 0 || init0["max"] != 5 {
		t.Fatalf("expected idle initCardPlayPanel {flag:true, now:0, max:5}, got %+v", init0)
	}

	for round := 1; round <= 5; round++ {
		deal := svc.StartGame(ctx, 1)
		if deal == nil || deal["useTime"] != round || deal["changeTime"] != 0 {
			t.Fatalf("round %d StartGame unexpected: %+v", round, deal)
		}
		for slot := 1; slot <= 5; slot++ {
			v, _ := deal[fmt.Sprintf("s%d", slot)].(int)
			if v < 1 || v > 6 {
				t.Fatalf("round %d slot s%d out of [1..6]: %d", round, slot, v)
			}
		}

		if dupDeal := svc.StartGame(ctx, 1); dupDeal != nil {
			t.Fatalf("expected StartGame rejected while round %d active", round)
		}

		initMid := svc.InitCardPlayPanel(ctx, 1)
		if initMid["flag"] != false || initMid["now"] != round {
			t.Fatalf("expected active initCardPlayPanel, got %+v", initMid)
		}

		if round == 1 {
			goldBefore := store.char.Gold
			_, swap1, err := svc.ChangeCard(ctx, 1, [5]bool{true, false, false, true, false})
			if err != nil || swap1["changeTime"] != 1 || store.char.Gold != goldBefore {
				t.Fatalf("1st swap should be free and changeTime=1, got %+v gold=%d err=%v", swap1, store.char.Gold, err)
			}
			for _, k := range []string{"s1", "s4"} {
				v, ok := swap1[k].(int)
				if !ok || v < 1 || v > 6 {
					t.Fatalf("1st swap %s invalid: %+v", k, swap1)
				}
			}
			if _, hasUnchanged := swap1["s2"]; hasUnchanged {
				t.Fatalf("1st swap should omit unchanged slot s2")
			}

			_, swap2, err := svc.ChangeCard(ctx, 1, [5]bool{false, true, false, false, false})
			if err != nil || swap2["changeTime"] != 2 || store.char.Gold != goldBefore-5 {
				t.Fatalf("2nd swap should cost 5 gold and set changeTime=2, got %+v gold=%d err=%v", swap2, store.char.Gold, err)
			}
		}

		soulBefore := store.char.SoulPoints
		ch, award, ok := svc.GetCardAward(ctx, 1)
		if !ok || ch == nil || award <= 0 || store.char.SoulPoints != soulBefore+award {
			t.Fatalf("round %d GetCardAward failed: ok=%v award=%d soul=%d", round, ok, award, store.char.SoulPoints)
		}

		if _, dupAward, okDup := svc.GetCardAward(ctx, 1); okDup || dupAward != 0 {
			t.Fatalf("round %d double claim should fail", round)
		}
	}

	if overDeal := svc.StartGame(ctx, 1); overDeal != nil {
		t.Fatalf("expected 6th deal blocked at max=5, got %+v", overDeal)
	}

	for nextMax := 6; nextMax <= 10; nextMax++ {
		_, gotMax := svc.AddCardPlayTime(ctx, 1)
		if gotMax != nextMax {
			t.Fatalf("AddCardPlayTime expected %d, got %d", nextMax, gotMax)
		}
	}
	if _, overMax := svc.AddCardPlayTime(ctx, 1); overMax != 0 {
		t.Fatalf("non-VIP should be capped at 10 plays, got %d", overMax)
	}
}
