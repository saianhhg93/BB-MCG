// FIX_27 regression tests verifying Lotto full-bag pre-check prevents gold loss and GetFLottData matches DoubleEleven contract.
package lotto

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
)

func TestRollAndDepositFullBagDoesNotDeductGoldAndFLottData(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	c := domainchar.NewCharacter(uuid.New(), "LottoGuard", 1, 1)
	c.ID = 22
	c.Gold = 1000

	fullBag := make([]LottoEntry, lottoBagCap)
	state := &LottoState{
		Lotto:    []LottoEntry{},
		Lottery:  fullBag,
		LuckDraw: []LottoEntry{},
	}
	svc := NewService(repo, nil)
	svc.SetGameData(&fakePhase6CGD{})
	svc.SetCharRepository(&fakePhase6CCharRepo{c: c})
	if err := svc.saveState(ctx, 22, state); err != nil {
		t.Fatalf("seed state: %v", err)
	}

	res, _, _ := svc.FLotteryDraw(ctx, 22)
	if res != nil || c.Gold != 1000 {
		t.Fatalf("expected full lottery bag draw to fail without deducting gold, got res=%v gold=%d", res, c.Gold)
	}

	flott := svc.GetFLottData(ctx, 22)
	for _, k := range []string{"lp", "sp", "sk", "chanceCount", "lotteryAward", "hAwardLott"} {
		if _, ok := flott[k]; !ok {
			t.Fatalf("GetFLottData missing key %q: %#v", k, flott)
		}
	}
	awards := flott["lotteryAward"].([]any)
	if len(awards) == 0 || len(awards[0].([]any)) != 10 {
		t.Fatalf("expected 10 lotteryAward slots, got %#v", flott["lotteryAward"])
	}
}
