// Part B tests for Endless Corridor service: first-clear pending queue, group floor, daily bag K4, and ICT reset.
package stagerun

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

type failOnceSaveRepo struct {
	*memFeatureRepo
	failLeft atomic.Int32
}

func (r *failOnceSaveRepo) UpsertCharacterFeatureState(ctx context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.failLeft.Add(-1) >= 0 {
		return errors.New("transient db write error")
	}
	return r.memFeatureRepo.UpsertCharacterFeatureState(ctx, st)
}

func TestCorridorService_ProgressRewardsAndDailyReset(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	itemRepo := newMemItemRepo(10)
	itemSvc := makeItemSvc(itemRepo)
	store := NewStateStore(repo)
	svc := NewCorridorService(store, itemSvc)

	ict := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, ict)
	svc.SetNowFunc(func() time.Time { return now })

	if top, acc, err := svc.GroupAccessibleFloor(ctx, []int64{1}); err != nil || top != 0 || acc != 1 {
		t.Fatalf("fresh player got top=%d acc=%d err=%v", top, acc, err)
	}

	if res, err := svc.ClaimDailyReward(ctx, 1); err != nil || res.BagID != 0 {
		t.Fatalf("player with 0 clears must not get daily bag: res=%+v err=%v", res, err)
	}

	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "c1", StageKey: StageCorridor, StageFloor: 1, PlayerIDs: []int64{1}, Won: false, EndedAt: now})
	if top, _ := svc.GetProgress(ctx, 1); top != 0 {
		t.Fatalf("loss must not advance top, got %d", top)
	}

	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "c2", StageKey: StageCorridor, StageFloor: 1, PlayerIDs: []int64{1}, Won: true, EndedAt: now})
	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "c3", StageKey: StageCorridor, StageFloor: 1, PlayerIDs: []int64{1}, Won: true, EndedAt: now})

	st, _ := store.Load(ctx, 1, domainfeature.FeatureCorridor)
	if ReadInt(st, "top", 0) != 1 || len(ReadPending(st)) != 1 {
		t.Fatalf("expected top=1 and exactly 1 pending first-clear bag, got %+v", st)
	}

	daily1, err := svc.ClaimDailyReward(ctx, 1)
	if err != nil || daily1.BagID != CorridorDailyBoxLow {
		t.Fatalf("expected daily bag 4934 for top 1..4, got %+v err=%v", daily1, err)
	}
	dailyDup, err := svc.ClaimDailyReward(ctx, 1)
	if err != nil || dailyDup.BagID != 0 {
		t.Fatalf("expected second daily claim rejected same day, got %+v err=%v", dailyDup, err)
	}

	now = now.AddDate(0, 0, 1)
	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "c4", StageKey: StageCorridor, StageFloor: 5, PlayerIDs: []int64{1}, Won: true, EndedAt: now})
	daily2, err := svc.ClaimDailyReward(ctx, 1)
	if err != nil || daily2.BagID != CorridorDailyBoxHigh {
		t.Fatalf("expected daily bag 4935 for top 5..8 next ICT day, got %+v err=%v", daily2, err)
	}

	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "c5", StageKey: StageCorridor, StageFloor: 2, PlayerIDs: []int64{2}, Won: true, EndedAt: now})
	minTop, acc, err := svc.GroupAccessibleFloor(ctx, []int64{1, 2})
	if err != nil || minTop != 2 || acc != 3 {
		t.Fatalf("party (5,2) expected minTop=2 acc=3, got minTop=%d acc=%d err=%v", minTop, acc, err)
	}
}

func TestCorridorService_OnStageBattleEndRetriesOnce(t *testing.T) {
	ctx := context.Background()
	baseRepo := newMemFeatureRepo()
	repo := &failOnceSaveRepo{memFeatureRepo: baseRepo}
	repo.failLeft.Store(1)
	svc := NewCorridorService(NewStateStore(repo), makeItemSvc(newMemItemRepo(10)))
	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "retry1", StageKey: StageCorridor, StageFloor: 1, PlayerIDs: []int64{9}, Won: true})
	if top, err := svc.GetProgress(ctx, 9); err != nil || top != 1 {
		t.Fatalf("expected retry to persist top=1, got top=%d err=%v", top, err)
	}
}

func TestCorridorService_Concurrent20DailyClaimsOnlyOneSucceeds(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	itemRepo := newMemItemRepo(10)
	store := NewStateStore(repo)
	_ = store.Save(ctx, 1, domainfeature.FeatureCorridor, map[string]interface{}{"top": 3})
	svc := NewCorridorService(store, makeItemSvc(itemRepo))

	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := svc.ClaimDailyReward(ctx, 1)
			if err == nil && res != nil && res.BagID == CorridorDailyBoxLow {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 || itemRepo.countAll() != 1 {
		t.Fatalf("expected exactly 1 daily bag granted across 20 concurrent claims, wins=%d items=%d", wins.Load(), itemRepo.countAll())
	}
}
