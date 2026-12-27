// FIX_80A_R1 test: concurrent progress writes on the same run must not lose updates.
package dungeonrun

import (
	"context"
	"sync"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
)

type slowMemRepo struct {
	*memRepo
	delay time.Duration
}

func (r *slowMemRepo) UpdateProgress(ctx context.Context, runID int64, p Progress) (bool, error) {
	time.Sleep(r.delay)
	return r.memRepo.UpdateProgress(ctx, runID, p)
}

func TestMutateProgress_ConcurrentQuestFinishesAndBossWithWarn(t *testing.T) {
	ctx := context.Background()
	spec, _ := SpecByKey(DesertTreasureKey)

	for round := 1; round <= 20; round++ {
		repo := &slowMemRepo{memRepo: newMemRepo(), delay: 3 * time.Millisecond}
		svc := NewService(repo)
		run, err := svc.CreateRun(ctx, spec, 1, 1, 1, []int64{1, 2, 3, 4, 5})
		if err != nil {
			t.Fatalf("round %d CreateRun: %v", round, err)
		}

		var wg sync.WaitGroup
		for _, pid := range []int64{1, 2, 3, 4, 5} {
			wg.Add(1)
			go func(charID int64) {
				defer wg.Done()
				if err := svc.OnQuestFinished(ctx, charID, 1457); err != nil {
					t.Errorf("round %d OnQuestFinished(%d): %v", round, charID, err)
				}
			}(pid)
		}
		wg.Wait()

		got, ok := svc.GetRun(run.ID)
		if !ok {
			t.Fatalf("round %d run missing", round)
		}
		if len(got.Progress.QuestFinishes[1457]) != 5 {
			t.Fatalf("round %d lost quest finishes: got %v (len=%d), want 5", round, got.Progress.QuestFinishes[1457], len(got.Progress.QuestFinishes[1457]))
		}
		if !got.Progress.OpenedGates[1418] {
			t.Fatalf("round %d gate 1418 did not open despite leader finishing 1457", round)
		}

		wg.Add(2)
		go func() {
			defer wg.Done()
			svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{
				StageKey:      StageKeyDesertTreasure,
				InstanceRunID: run.ID,
				BossNID:       684,
				PlayerIDs:     []int64{1, 2, 3, 4, 5},
				Won:           true,
			}, nil, func() float64 { return 0.9 })
		}()
		go func() {
			defer wg.Done()
			_, _ = svc.MutateProgress(ctx, run.ID, func(p *Progress) bool {
				if p.WarnedMinutes == nil {
					p.WarnedMinutes = make(map[int]bool)
				}
				p.WarnedMinutes[10] = true
				return true
			})
		}()
		wg.Wait()

		got, _ = svc.GetRun(run.ID)
		if !got.Progress.KilledBosses[684] || !got.Progress.WarnedMinutes[10] {
			t.Fatalf("round %d lost boss/warn update: killed=%v warned=%v", round, got.Progress.KilledBosses, got.Progress.WarnedMinutes)
		}
	}
}
