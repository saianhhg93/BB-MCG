// FIX_80B part A: once-a-day final reward, required wins, member debts, random gates, and visibility notices.
package dungeonrun

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
)

func frameSpec(t *testing.T) DungeonSpec {
	t.Helper()
	spec := DungeonSpec{
		Key: "test_fix80b", Name: "Phó Bản Thử", StageKey: "dungeon_test_fix80b",
		Maps: []int{990001, 990002}, EntryMap: 990001, ExitMap: 9, MinLevel: 50, MinPlayers: 1, Duration: time.Hour,
		QuestIDs: []int{990100},
		Gates: map[int]GateRule{
			990010: {GateID: 990010, MapID: 990001, ToMap: 990002, Needs: []int{990020}, Hint: "chưa đủ"},
			990011: {GateID: 990011, MapID: 990001, ToMap: 990002, QuestID: 990100, QuestToday: true, RandomGroup: "g"},
			990012: {GateID: 990012, MapID: 990001, ToMap: 990002, QuestID: 990100, QuestToday: true, RandomGroup: "g"},
		},
		Battles: map[int]BattleRule{
			990020: {NPCID: 990020, MapID: 990001, RequiredWins: 2, HideWhenDone: true},
			990021: {NPCID: 990021, MapID: 990001, GrantItemID: 6099, HideWhenDone: true},
			990022: {NPCID: 990022, MapID: 990002},
		},
		HiddenUntil: map[int]RevealRule{990030: {MapID: 990001, Needs: []int{990020}}},
		Final:       &FinalReward{BossNPCID: 990022, Rounds: 1, Percent: 100, OncePerDay: true},
	}
	RegisterSpec(spec)
	return spec
}

func frameRun(t *testing.T, svc *Service, spec DungeonSpec, ids ...int64) *Run {
	t.Helper()
	run, err := svc.CreateRun(context.Background(), spec, ids[0], 1, 1, ids)
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	return run
}

func frameWin(svc *Service, spec DungeonSpec, runID int64, npcID int, ids ...int64) {
	svc.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{
		StageKey: spec.StageKey, BossNID: npcID, InstanceRunID: runID, Won: true, PlayerIDs: ids,
	}, nil, func() float64 { return 0 })
}

func TestFix80B_FinalRewardOncePerDay(t *testing.T) {
	spec := frameSpec(t)
	repo := newMemRepo()
	svc := NewService(repo)
	now := time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	ctx := context.Background()

	rewards := func(run *Run) string { return repo.runs[run.ID].Members[1].RewardState }
	finish := func(run *Run) {
		if _, err := svc.MarkLeft(ctx, run.ID, 1); err != nil {
			t.Fatal(err)
		}
	}
	first := frameRun(t, svc, spec, 1)
	frameWin(svc, spec, first.ID, 990022, 1)
	if rewards(first) != RewardStatePending {
		t.Fatalf("first run reward state %q", rewards(first))
	}
	if got, _ := svc.RewardedToday(ctx, spec, []int64{1, 2}); len(got) != 1 || got[0] != 1 {
		t.Fatalf("rewarded today %v", got)
	}
	finish(first)
	second := frameRun(t, svc, spec, 1)
	frameWin(svc, spec, second.ID, 990022, 1)
	if rewards(second) != RewardStateNone {
		t.Fatalf("second run of the day paid again: %q", rewards(second))
	}
	finish(second)
	now = now.Add(24 * time.Hour)
	third := frameRun(t, svc, spec, 1)
	frameWin(svc, spec, third.ID, 990022, 1)
	if rewards(third) != RewardStatePending {
		t.Fatalf("next day reward state %q", rewards(third))
	}
}

func TestFix80B_ConcurrentBattleEndsPayOnce(t *testing.T) {
	spec := frameSpec(t)
	svc := NewService(newMemRepo())
	run := frameRun(t, svc, spec, 1)
	var paid atomic.Int32
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := svc.setFinalReward(context.Background(), spec, run.ID, 1, PendingReward{Exp: 1}); ok {
				paid.Add(1)
			}
		}()
	}
	wg.Wait()
	if paid.Load() != 1 {
		t.Fatalf("paid %d times", paid.Load())
	}
}

func TestFix80B_RequiredWinsGateAndVisibility(t *testing.T) {
	spec := frameSpec(t)
	svc := NewService(newMemRepo())
	var notices []map[int]struct{}
	svc.SetVisibilityCallback(func(run *Run, mapID int, revealed map[int]struct{}) {
		if mapID != 990001 {
			t.Errorf("notice for map %d", mapID)
		}
		if _, err := svc.MutateProgress(context.Background(), run.ID, func(*Progress) bool { return false }); err != nil {
			t.Errorf("run lock still held: %v", err)
		}
		notices = append(notices, revealed)
	})
	run := frameRun(t, svc, spec, 1)
	ctx := context.Background()
	if res := svc.TryGate(ctx, 1, 990001, 990010, nil); res.Open || res.Message != "chưa đủ" {
		t.Fatalf("gate before any win: %+v", res)
	}
	frameWin(svc, spec, run.ID, 990020, 1)
	if res := svc.TryGate(ctx, 1, 990001, 990010, nil); res.Open {
		t.Fatal("gate opened after one of two wins")
	}
	if _, hidden := svc.HiddenNPCs(1, 990001)[990030]; !hidden || len(notices) != 0 {
		t.Fatalf("portal shown early, notices %v", notices)
	}
	frameWin(svc, spec, run.ID, 990020, 1)
	if res := svc.TryGate(ctx, 1, 990001, 990010, nil); !res.Open {
		t.Fatalf("gate closed after two wins: %+v", res)
	}
	if len(notices) != 1 {
		t.Fatalf("notices %v", notices)
	}
	if _, ok := notices[0][990030]; !ok {
		t.Fatal("portal not announced")
	}
	if _, hidden := svc.HiddenNPCs(1, 990001)[990020]; !hidden {
		t.Fatal("beaten guard still visible")
	}
}

func TestFix80B_OwedItemKeepsTargetUntilSettled(t *testing.T) {
	spec := frameSpec(t)
	svc := NewService(newMemRepo())
	run := frameRun(t, svc, spec, 1, 2)
	ctx := context.Background()
	frameWin(svc, spec, run.ID, 990021, 1, 2)
	if ok, err := svc.TakeOwed(ctx, run.ID, 990021, 1); !ok || err != nil {
		t.Fatalf("take: %v %v", ok, err)
	}
	if ok, _ := svc.TakeOwed(ctx, run.ID, 990021, 1); ok {
		t.Fatal("debt taken twice")
	}
	if _, hidden := svc.HiddenNPCs(1, 990001)[990021]; hidden {
		t.Fatal("target hidden while member 2 is owed")
	}
	if ok, _ := svc.TakeOwed(ctx, run.ID, 990021, 2); !ok {
		t.Fatal("member 2 could not take")
	}
	if err := svc.RestoreOwed(ctx, run.ID, 990021, 2); err != nil {
		t.Fatal(err)
	}
	frameWin(svc, spec, run.ID, 990021, 1, 2)
	cur, _ := svc.GetRun(run.ID)
	if cur.Progress.Owes(990021, 1) || !cur.Progress.Owes(990021, 2) {
		t.Fatalf("owed after rematch %v", cur.Progress.Owed)
	}
}

func TestFix80B_RandomGateIsStableAndSurvivesReload(t *testing.T) {
	spec := frameSpec(t)
	repo := newMemRepo()
	svc := NewService(repo)
	ctx := context.Background()
	seen := map[int]bool{}
	done := func(context.Context, int64) ([]int, error) { return []int{990100}, nil }
	for charID := int64(1); charID <= 40; charID++ {
		run := frameRun(t, svc, spec, charID)
		correct := run.Progress.CorrectGates["g"]
		seen[correct] = true
		reloaded := NewService(repo)
		if _, err := reloaded.LoadActiveRuns(ctx); err != nil {
			t.Fatal(err)
		}
		open := 0
		for _, gate := range []int{990011, 990012} {
			res := reloaded.TryGate(ctx, charID, 990001, gate, done)
			if res.Open != (gate == correct) || res.Wrong == res.Open {
				t.Fatalf("gate %d correct %d: %+v", gate, correct, res)
			}
			if res.Open {
				open++
			}
		}
		if open != 1 {
			t.Fatalf("%d gates open", open)
		}
	}
	if len(seen) != 2 {
		t.Fatalf("same gate for every run: %v", seen)
	}
}
