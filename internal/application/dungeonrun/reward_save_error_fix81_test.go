// FIX_81: a final boss win whose progress could not be saved still pays the reward of the difficulty being played.
package dungeonrun

import (
	"context"
	"errors"
	"testing"
)

type brokenProgressRepo struct {
	*memRepo
	broken bool
	paid   PendingReward
}

func (r *brokenProgressRepo) UpdateProgress(ctx context.Context, runID int64, p Progress) (bool, error) {
	if r.broken {
		return false, errors.New("database is away")
	}
	return r.memRepo.UpdateProgress(ctx, runID, p)
}

func (r *brokenProgressRepo) SetMemberDailyReward(ctx context.Context, runID, charID int64, reward PendingReward, day string) (bool, error) {
	r.paid = reward
	return r.memRepo.SetMemberDailyReward(ctx, runID, charID, reward, day)
}

func TestFix81_SaveErrorKeepsTheDifficultyReward(t *testing.T) {
	spec, ok := SpecByKey(HutMauKey)
	if !ok {
		t.Fatal("no spec")
	}
	repo := &brokenProgressRepo{memRepo: newMemRepo()}
	svc := NewService(repo)
	run, err := svc.CreateRun(context.Background(), spec, 1, 1, 3, []int64{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MutateProgress(context.Background(), run.ID, func(p *Progress) bool {
		return setFlag(&p.KilledBosses, HutMauKingNPCID)
	}); err != nil {
		t.Fatal(err)
	}
	repo.broken = true
	slotWin(svc, spec, run.ID, HutMauFinalNPCID, 0, 1)
	want := calcFinalReward(spec.Final, spec.MinLevel, 150, func() float64 { return 0 })
	if repo.paid.Exp != want.Exp || repo.paid.MoneyBind != want.MoneyBind {
		t.Fatalf("paid %+v, want %+v", repo.paid, want)
	}
}
