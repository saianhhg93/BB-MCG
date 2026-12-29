// FIX_90 Part A real-DB test: reserve, release, daily reward collision, and clear-check SQL functions.
package postgres

import (
	"context"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
)

func TestFix90A_RealDB_AutoDungeonSQLFunctions(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()
	repo := NewDungeonRunRepositoryFromPool(pool)

	charID := int64(980900001)
	day1 := "2099-01-10"
	day2 := "2099-01-11"
	var runIDs []int64

	t.Cleanup(func() {
		cleanCtx := context.Background()
		_, _ = pool.Exec(cleanCtx, "delete from player.instance_daily_rewards where character_id = $1", charID)
		for _, id := range runIDs {
			_, _ = pool.Exec(cleanCtx, "delete from player.instance_runs where id = $1", id)
		}
	})

	ok, err := repo.ReserveAutoDungeon(ctx, charID, dungeonrun.MeHuyenKey, day1)
	if err != nil || !ok {
		t.Fatalf("first ReserveAutoDungeon failed: ok=%v err=%v", ok, err)
	}
	ok, err = repo.ReserveAutoDungeon(ctx, charID, dungeonrun.MeHuyenKey, day1)
	if err != nil || ok {
		t.Fatalf("second ReserveAutoDungeon same day must be false: ok=%v err=%v", ok, err)
	}
	ok, err = repo.ReserveAutoDungeon(ctx, charID, dungeonrun.MeHuyenKey, day2)
	if err != nil || !ok {
		t.Fatalf("ReserveAutoDungeon next day must be true: ok=%v err=%v", ok, err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	endAt := now.Add(60 * time.Minute)
	runID1, err := repo.CreateRun(ctx, dungeonrun.MeHuyenKey, charID, 1, 1, now, endAt, []int64{charID})
	if err != nil {
		t.Fatalf("CreateRun me_huyen failed: %v", err)
	}
	runIDs = append(runIDs, runID1)

	if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.MeHuyenKey, 0); err != nil || cleared {
		t.Fatalf("entered but not won must not count as cleared: cleared=%v err=%v", cleared, err)
	}

	dailyOK, err := repo.SetMemberDailyReward(ctx, runID1, charID, dungeonrun.PendingReward{Exp: 100}, day1)
	if err != nil || dailyOK {
		t.Fatalf("SetMemberDailyReward must be false when auto reservation exists: ok=%v err=%v", dailyOK, err)
	}

	released, err := repo.ReleaseAutoDungeon(ctx, charID, dungeonrun.MeHuyenKey, day1)
	if err != nil || !released {
		t.Fatalf("ReleaseAutoDungeon on run_id=0 row must return true: ok=%v err=%v", released, err)
	}
	released, err = repo.ReleaseAutoDungeon(ctx, charID, dungeonrun.MeHuyenKey, day1)
	if err != nil || released {
		t.Fatalf("second ReleaseAutoDungeon must return false: ok=%v err=%v", released, err)
	}

	dailyOK, err = repo.SetMemberDailyReward(ctx, runID1, charID, dungeonrun.PendingReward{Exp: 100}, day1)
	if err != nil || !dailyOK {
		t.Fatalf("SetMemberDailyReward after release must succeed: ok=%v err=%v", dailyOK, err)
	}
	released, err = repo.ReleaseAutoDungeon(ctx, charID, dungeonrun.MeHuyenKey, day1)
	if err != nil || released {
		t.Fatalf("ReleaseAutoDungeon must return false for real run row: ok=%v err=%v", released, err)
	}
	rewarded, err := repo.ListDailyRewarded(ctx, dungeonrun.MeHuyenKey, day1, []int64{charID})
	if err != nil || len(rewarded) != 1 || rewarded[0] != charID {
		t.Fatalf("real run daily reward row must remain intact: got=%v err=%v", rewarded, err)
	}
	if _, err := repo.EndRun(ctx, runID1); err != nil {
		t.Fatalf("EndRun runID1 failed: %v", err)
	}

	if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.HutMauKey, 0); err != nil || cleared {
		t.Fatalf("never entered quy_hut_mau must be false: cleared=%v err=%v", cleared, err)
	}

	runHM1, err := repo.CreateRun(ctx, dungeonrun.HutMauKey, charID, 1, 1, now, endAt, []int64{charID})
	if err != nil {
		t.Fatalf("CreateRun hut_mau diff 1 failed: %v", err)
	}
	runIDs = append(runIDs, runHM1)
	if ok, err := repo.SetMemberPendingReward(ctx, runHM1, charID, dungeonrun.PendingReward{Exp: 50}); err != nil || !ok {
		t.Fatalf("SetMemberPendingReward hut_mau diff 1 failed: ok=%v err=%v", ok, err)
	}
	if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.HutMauKey, 0); err != nil || !cleared {
		t.Fatalf("diff 1 pending reward with min=0 must be true: cleared=%v err=%v", cleared, err)
	}
	if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.HutMauKey, 1); err != nil || !cleared {
		t.Fatalf("diff 1 pending reward with min=1 must be true: cleared=%v err=%v", cleared, err)
	}
	if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.HutMauKey, 3); err != nil || cleared {
		t.Fatalf("diff 1 pending reward with min=3 must be false: cleared=%v err=%v", cleared, err)
	}
	if ok, err := repo.ClaimMemberReward(ctx, runHM1, charID); err != nil || !ok {
		t.Fatalf("ClaimMemberReward hut_mau diff 1 failed: ok=%v err=%v", ok, err)
	}
	if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.HutMauKey, 1); err != nil || !cleared {
		t.Fatalf("diff 1 claimed reward with min=1 must be true: cleared=%v err=%v", cleared, err)
	}
	if _, err := repo.EndRun(ctx, runHM1); err != nil {
		t.Fatalf("EndRun runHM1 failed: %v", err)
	}

	runHM3, err := repo.CreateRun(ctx, dungeonrun.HutMauKey, charID, 1, 3, now, endAt, []int64{charID})
	if err != nil {
		t.Fatalf("CreateRun hut_mau diff 3 failed: %v", err)
	}
	runIDs = append(runIDs, runHM3)
	if ok, err := repo.SetMemberPendingReward(ctx, runHM3, charID, dungeonrun.PendingReward{Exp: 50}); err != nil || !ok {
		t.Fatalf("SetMemberPendingReward hut_mau diff 3 failed: ok=%v err=%v", ok, err)
	}
	for _, minDiff := range []int{0, 1, 2, 3} {
		if cleared, err := repo.HasClearedDungeon(ctx, charID, dungeonrun.HutMauKey, minDiff); err != nil || !cleared {
			t.Fatalf("diff 3 won with min=%d must be true: cleared=%v err=%v", minDiff, cleared, err)
		}
	}
}
