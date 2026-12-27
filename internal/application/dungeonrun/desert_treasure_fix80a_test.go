// FIX_80A Part C tests: Desert Treasure locked gates, Q1 daily repeat re-kill, and M3 leader unlock.
package dungeonrun

import (
	"context"
	"testing"
)

func TestDesertTreasure_GateLocksQ1AndLeaderPromotion(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	svc := NewService(repo)
	spec, _ := SpecByKey(DesertTreasureKey)
	run, err := svc.CreateRun(ctx, spec, 1, 1, 1, []int64{1, 2})
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	noneDone := func(context.Context, int64) ([]int, error) { return nil, nil }
	if ok, _ := svc.CheckAndUnlockGate(ctx, 1, 500, 1418, noneDone); ok {
		t.Fatal("gate 1418 must be locked before quest 1457")
	}

	if err := svc.OnQuestFinished(ctx, 2, 1457); err != nil {
		t.Fatalf("OnQuestFinished(2, 1457): %v", err)
	}
	if ok, _ := svc.CheckAndUnlockGate(ctx, 1, 500, 1418, noneDone); ok {
		t.Fatal("non-leader turning in 1457 must not unlock gate 1418 yet")
	}

	if _, err := svc.MarkLeft(ctx, run.ID, 1); err != nil {
		t.Fatalf("MarkLeft(1): %v", err)
	}
	if ok, reason := svc.CheckAndUnlockGate(ctx, 2, 500, 1418, noneDone); !ok {
		t.Fatalf("M3: gate 1418 should unlock after member 2 becomes leader, reason=%s", reason)
	}

	run2, err := svc.CreateRun(ctx, spec, 10, 1, 1, []int64{10})
	if err != nil {
		t.Fatalf("CreateRun run2: %v", err)
	}
	doneToday := func(context.Context, int64) ([]int, error) { return []int{1457}, nil }
	if ok, _ := svc.CheckAndUnlockGate(ctx, 10, 500, 1418, doneToday); ok {
		t.Fatal("Q1: 2nd run of day must keep 1418 locked until 684 and 685 are defeated again")
	}
	_, _ = svc.MutateProgress(ctx, run2.ID, func(p *Progress) bool {
		p.KilledBosses = map[int]bool{684: true}
		return true
	})
	if ok, _ := svc.CheckAndUnlockGate(ctx, 10, 500, 1418, doneToday); ok {
		t.Fatal("Q1: killing only 684 must not unlock 1418")
	}
	_, _ = svc.MutateProgress(ctx, run2.ID, func(p *Progress) bool {
		p.KilledBosses[685] = true
		return true
	})
	if ok, reason := svc.CheckAndUnlockGate(ctx, 10, 500, 1418, doneToday); !ok {
		t.Fatalf("Q1: killing 684+685 should unlock 1418, reason=%s", reason)
	}
}
