// Exploit regression tests for Phase 6B mini-games.
package minigame

import (
	"context"
	"testing"
)

func TestMinigame_ExploitGuards(t *testing.T) {
	ctx := context.Background()
	svc, store := newTestMinigameService()
	startMoney := store.char.MoneyBind

	if _, awarded := svc.GetSmallGameAward(ctx, 1, "hideAndSeek"); awarded {
		t.Fatalf("GetSmallGameAward should fail before playing")
	}

	svc.SaveSmallGame(ctx, 1, "hideAndSeek", true)
	svc.SaveSmallGame(ctx, 1, "hideAndSeek", true)
	svc.SaveSmallGame(ctx, 1, "hideAndSeek", true)
	extra := svc.SaveSmallGame(ctx, 1, "hideAndSeek", true)
	if extra["state"] != false {
		t.Fatalf("SaveSmallGame should enforce daily playTotalTimes cap")
	}

	_, step1 := svc.GetSmallGameStepAward(ctx, 1, "money", 1, 0)
	_, step1Dup := svc.GetSmallGameStepAward(ctx, 1, "money", 1, 0)
	if step1["flag"] != true || step1Dup["flag"] != false {
		t.Fatalf("GetSmallGameStepAward allowed duplicate claim: %v %v", step1, step1Dup)
	}

	if cNoRoll, _ := svc.MonopolyBoxAward(ctx, 1); cNoRoll != nil {
		t.Fatalf("MonopolyBoxAward should reject call without MonopolyGo")
	}
	if cNoStart, _ := svc.MonopolyStartAward(ctx, 1); cNoStart != nil {
		t.Fatalf("MonopolyStartAward should reject call without passing start")
	}

	svc.GetDuiduipengGameInfo(ctx, 1)
	svc.CheckMatchDuiduipengGame(ctx, 1, 0, 1)
	_, _ = svc.GetDuiduipengGameAward(ctx, 1)
	beforeDup := store.char.MoneyBind
	cDup, _ := svc.GetDuiduipengGameAward(ctx, 1)
	if cDup != nil || store.char.MoneyBind != beforeDup {
		t.Fatalf("repeat GetDuiduipengGameAward without score increase should grant nothing")
	}
	_ = startMoney
}
