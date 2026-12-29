// FIX_90 Part D tests: bag-full preservation, no re-roll, concurrency, rollback, reward parity, and cross-system daily lock.
package autodungeon

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"
)

type sharedDungeonMemRepo struct {
	mu      sync.Mutex
	nextID  int64
	runs    map[int64]*dungeonrun.Run
	daily   map[string]int64
	cleared map[string]int
}

func newSharedDungeonMemRepo() *sharedDungeonMemRepo {
	return &sharedDungeonMemRepo{
		nextID:  1,
		runs:    map[int64]*dungeonrun.Run{},
		daily:   map[string]int64{},
		cleared: map[string]int{},
	}
}

func (r *sharedDungeonMemRepo) dKey(cid int64, dungeon, day string) string {
	return dungeon + "|" + day
}

func (r *sharedDungeonMemRepo) ReserveAutoDungeon(_ context.Context, cid int64, dungeon, day string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := r.dKey(cid, dungeon, day)
	if _, exists := r.daily[k]; exists {
		return false, nil
	}
	r.daily[k] = 0
	return true, nil
}

func (r *sharedDungeonMemRepo) ReleaseAutoDungeon(_ context.Context, cid int64, dungeon, day string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := r.dKey(cid, dungeon, day)
	if v, exists := r.daily[k]; exists && v == 0 {
		delete(r.daily, k)
		return true, nil
	}
	return false, nil
}

func (r *sharedDungeonMemRepo) HasClearedDungeon(_ context.Context, _ int64, dungeon string, minDiff int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.cleared[dungeon]
	if !ok {
		return false, nil
	}
	return minDiff <= 0 || d >= minDiff, nil
}

func (r *sharedDungeonMemRepo) CreateRun(_ context.Context, dungeon string, leaderID int64, channelID, difficulty int, startedAt, endAt time.Time, memberIDs []int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.nextID
	r.nextID++
	run := &dungeonrun.Run{
		ID:         id,
		Dungeon:    dungeon,
		LeaderID:   leaderID,
		ChannelID:  channelID,
		Difficulty: difficulty,
		StartedAt:  startedAt,
		EndAt:      endAt,
		Status:     dungeonrun.RunStatusActive,
		Members:    map[int64]*dungeonrun.Member{},
	}
	for i, mid := range memberIDs {
		run.Members[mid] = &dungeonrun.Member{
			RunID:       id,
			CharacterID: mid,
			JoinOrder:   i + 1,
			Status:      dungeonrun.MemberStatusIn,
			RewardState: dungeonrun.RewardStateNone,
		}
	}
	r.runs[id] = run
	return id, nil
}

func (r *sharedDungeonMemRepo) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) {
	return nil, nil
}
func (r *sharedDungeonMemRepo) UpdateProgress(_ context.Context, runID int64, prog dungeonrun.Progress) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	run.Progress = prog.Clone()
	return true, nil
}
func (r *sharedDungeonMemRepo) MarkMemberLeft(context.Context, int64, int64) (bool, int64, bool, error) {
	return false, 0, false, nil
}
func (r *sharedDungeonMemRepo) SetLeader(context.Context, int64, int64) (bool, error) {
	return false, nil
}
func (r *sharedDungeonMemRepo) EndRun(_ context.Context, runID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.runs, runID)
	return true, nil
}
func (r *sharedDungeonMemRepo) SetMemberPendingReward(_ context.Context, runID, charID int64, reward dungeonrun.PendingReward) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, ok := run.Members[charID]
	if !ok || m.RewardState != dungeonrun.RewardStateNone {
		return false, nil
	}
	m.RewardState = dungeonrun.RewardStatePending
	m.Reward = reward
	return true, nil
}
func (r *sharedDungeonMemRepo) SetMemberDailyReward(_ context.Context, runID, charID int64, reward dungeonrun.PendingReward, day string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	k := r.dKey(charID, run.Dungeon, day)
	if _, exists := r.daily[k]; exists {
		return false, nil
	}
	m, ok := run.Members[charID]
	if !ok || m.RewardState != dungeonrun.RewardStateNone {
		return false, nil
	}
	r.daily[k] = runID
	m.RewardState = dungeonrun.RewardStatePending
	m.Reward = reward
	return true, nil
}
func (r *sharedDungeonMemRepo) ListDailyRewarded(_ context.Context, dungeon, day string, charIDs []int64) ([]int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int64
	for _, cid := range charIDs {
		if _, exists := r.daily[r.dKey(cid, dungeon, day)]; exists {
			out = append(out, cid)
		}
	}
	return out, nil
}
func (r *sharedDungeonMemRepo) ClaimMemberReward(context.Context, int64, int64) (bool, error) {
	return false, nil
}
func (r *sharedDungeonMemRepo) RevertMemberRewardPending(context.Context, int64, int64) (bool, error) {
	return false, nil
}
func (r *sharedDungeonMemRepo) ListPendingRewards(context.Context, int64) ([]dungeonrun.PendingRewardRecord, error) {
	return nil, nil
}

func TestFix90D_BagFullNoRerollRollbackAndConcurrency(t *testing.T) {
	env := newTestEnv(120)
	day := gametime.DayKey(env.now)
	env.store.cleared[dungeonrun.MeHuyenKey] = 1
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	env.svc.SetRollFunc(func() float64 { return 0.1 })

	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("start tid 1 failed: %#v", res)
	}
	env.svc.SetRollFunc(func() float64 { return 0.99 })
	env.now = env.now.Add(20 * time.Minute)
	env.svc.BuildWire(env.ctx, env.char.ID)

	stBefore, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
	if len(stBefore.Finished) != 1 || len(stBefore.Finished[0].Reward.Items) != 2 {
		t.Fatalf("expected pre-rolled 2 items (with rare box): %#v", stBefore.Finished)
	}
	wantExp := stBefore.Finished[0].Reward.Exp
	wantMoneyBind := stBefore.Finished[0].Reward.MoneyBind

	for s := 0; s < 36; s++ {
		env.itemRepo.addItem(env.char.ID, 9999, domainitem.SlotTypeBag, s, 1, true)
	}
	fullRes := env.svc.GetAward(env.ctx, env.char.ID, 1)
	if fullRes.OK || fullRes.Message != "Túi đồ đã đầy, phần thưởng được giữ lại." {
		t.Fatalf("bag full must keep reward: %#v", fullRes)
	}
	env.itemRepo.clearTemplate(env.char.ID, 9999)

	env.featRepo.upsertErr = errors.New("save down")
	if failSave := env.svc.GetAward(env.ctx, env.char.ID, 1); failSave.OK {
		t.Fatalf("saveState error must fail award claim: %#v", failSave)
	}
	if env.itemRepo.countTemplate(env.char.ID, 4673) != 0 || env.itemRepo.countTemplate(env.char.ID, 5121) != 0 {
		t.Fatalf("saveState error must undo given items")
	}
	env.featRepo.upsertErr = nil

	env.charRepo.updateErr = errors.New("char update down")
	if failChar := env.svc.GetAward(env.ctx, env.char.ID, 1); failChar.OK {
		t.Fatalf("charRepo.Update error must fail award claim: %#v", failChar)
	}
	if env.itemRepo.countTemplate(env.char.ID, 4673) != 0 || env.itemRepo.countTemplate(env.char.ID, 5121) != 0 {
		t.Fatalf("charRepo.Update error must undo given items")
	}
	stStill, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
	if len(stStill.Finished) != 1 || stStill.Finished[0].TID != 1 {
		t.Fatalf("charRepo.Update error must restore finished reward: %#v", stStill)
	}
	env.charRepo.updateErr = nil

	beforeMB := env.charRepo.c.MoneyBind
	beforeExp := env.charRepo.c.Experience
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if env.svc.GetAward(env.ctx, env.char.ID, 1).OK {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent GetAward must succeed once, got %d", wins)
	}
	if env.itemRepo.countTemplate(env.char.ID, 4673) != 1 || env.itemRepo.countTemplate(env.char.ID, 5121) != 1 {
		t.Fatalf("retry after bag clear must give exact pre-rolled items without re-roll")
	}
	if env.charRepo.c.MoneyBind != beforeMB+wantMoneyBind || env.charRepo.c.Experience != beforeExp+wantExp {
		t.Fatalf("award currency/exp mismatch: mb=%d/%d exp=%d/%d", env.charRepo.c.MoneyBind, beforeMB+wantMoneyBind, env.charRepo.c.Experience, beforeExp+wantExp)
	}
	if day == "" {
		t.Fatal("unreachable")
	}
}

func TestFix90D_RewardParityAndCrossSystemDailyLock(t *testing.T) {
	roll := func() float64 { return 0.99 }
	for _, tid := range []int{1, 4, 10, 11, 12} {
		entry, _, ok := Lookup(tid)
		if !ok {
			t.Fatalf("missing tid %d", tid)
		}
		spec, ok := entry.DungeonSpec()
		if !ok {
			t.Fatalf("missing spec for tid %d", tid)
		}
		want := dungeonrun.CalcFinalRewardForSpec(spec, entry.Difficulty, 120, roll)
		env := newTestEnv(120)
		env.store.cleared[entry.DungeonKey] = 3
		env.itemRepo.addItem(env.char.ID, spec.TicketID, domainitem.SlotTypeBag, 0, 1, false)
		env.svc.SetRollFunc(roll)
		if res := env.svc.Start(env.ctx, env.char.ID, tid); !res.OK {
			t.Fatalf("start tid %d failed: %#v", tid, res)
		}
		st, _, _ := env.svc.loadState(env.ctx, env.char.ID, env.now)
		got := st.Active.Reward
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("tid %d reward mismatch: got=%#v want=%#v", tid, got, want)
		}
	}

	env := newTestEnv(120)
	shared := newSharedDungeonMemRepo()
	shared.cleared[dungeonrun.MeHuyenKey] = 1
	shared.cleared[dungeonrun.DesertTreasureKey] = 1
	runSvc := dungeonrun.NewService(shared)
	runSvc.SetClock(func() time.Time { return env.now })
	env.svc = NewService(env.featRepo, env.charRepo, shared, runSvc, env.itemSvc, nil, nil)
	env.svc.SetClock(func() time.Time { return env.now })
	env.itemRepo.addItem(env.char.ID, 3018, domainitem.SlotTypeBag, 0, 2, false)
	env.itemRepo.addItem(env.char.ID, 293, domainitem.SlotTypeBag, 1, 2, false)

	if res := env.svc.Start(env.ctx, env.char.ID, 1); !res.OK {
		t.Fatalf("auto me_huyen failed: %#v", res)
	}
	specMH, _ := dungeonrun.SpecByKey(dungeonrun.MeHuyenKey)
	runMH, err := runSvc.CreateRun(env.ctx, specMH, env.char.ID, 1, 1, []int64{env.char.ID})
	if err != nil {
		t.Fatalf("CreateRun me_huyen failed: %v", err)
	}
	runSvc.OnStageBattleEnd(env.ctx, appcombat.StageBattleResult{
		Won:           true,
		StageKey:      specMH.StageKey,
		BossNID:       specMH.Final.BossNPCID,
		InstanceRunID: runMH.ID,
		PlayerIDs:     []int64{env.char.ID},
	}, func(context.Context, int64) int { return 120 }, roll)
	if runAfter, _ := runSvc.GetRun(runMH.ID); runAfter.Members[env.char.ID].RewardState != dungeonrun.RewardStateNone {
		t.Fatalf("manual boss after auto me_huyen must NOT grant second reward: %#v", runAfter.Members[env.char.ID])
	}
	_, _ = runSvc.EndRun(env.ctx, runMH.ID)

	env2 := newTestEnv(120)
	shared2 := newSharedDungeonMemRepo()
	shared2.cleared[dungeonrun.MeHuyenKey] = 1
	runSvc2 := dungeonrun.NewService(shared2)
	runSvc2.SetClock(func() time.Time { return env2.now })
	env2.svc = NewService(env2.featRepo, env2.charRepo, shared2, runSvc2, env2.itemSvc, nil, nil)
	env2.svc.SetClock(func() time.Time { return env2.now })
	env2.itemRepo.addItem(env2.char.ID, 3018, domainitem.SlotTypeBag, 0, 1, false)
	runMH2, _ := runSvc2.CreateRun(env2.ctx, specMH, env2.char.ID, 1, 1, []int64{env2.char.ID})
	runSvc2.OnStageBattleEnd(env2.ctx, appcombat.StageBattleResult{
		Won:           true,
		StageKey:      specMH.StageKey,
		BossNID:       specMH.Final.BossNPCID,
		InstanceRunID: runMH2.ID,
		PlayerIDs:     []int64{env2.char.ID},
	}, func(context.Context, int64) int { return 120 }, roll)
	_, _ = runSvc2.EndRun(env2.ctx, runMH2.ID)
	if res := env2.svc.Start(env2.ctx, env2.char.ID, 1); res.OK {
		t.Fatalf("auto me_huyen after manual boss same day must be rejected: %#v", res)
	}

	specDT, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	if res := env.svc.Start(env.ctx, env.char.ID, 2); !res.OK {
		t.Fatalf("auto desert treasure failed: %#v", res)
	}
	runDT, _ := runSvc.CreateRun(env.ctx, specDT, env.char.ID, 1, 1, []int64{env.char.ID})
	runSvc.OnStageBattleEnd(env.ctx, appcombat.StageBattleResult{
		Won:           true,
		StageKey:      specDT.StageKey,
		BossNID:       specDT.Final.BossNPCID,
		InstanceRunID: runDT.ID,
		PlayerIDs:     []int64{env.char.ID},
	}, func(context.Context, int64) int { return 120 }, roll)
	if runAfter, _ := runSvc.GetRun(runDT.ID); runAfter.Members[env.char.ID].RewardState != dungeonrun.RewardStatePending {
		t.Fatalf("manual desert treasure after auto must still grant reward: %#v", runAfter.Members[env.char.ID])
	}
}
