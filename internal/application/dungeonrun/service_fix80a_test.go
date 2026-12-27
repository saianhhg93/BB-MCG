// FIX_80A Part B unit tests for dungeonrun.Service leadership, entry guard, and progress mutation.
package dungeonrun

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"
)

type memRepo struct {
	mu      sync.Mutex
	nextID  int64
	runs    map[int64]*Run
	failAdd bool
	daily   map[string]bool
}

func dailyKey(dungeon, day string, charID int64) string {
	return fmt.Sprintf("%s|%s|%d", dungeon, day, charID)
}

func (r *memRepo) SetMemberDailyReward(_ context.Context, runID, charID int64, reward PendingReward, day string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run := r.runs[runID]
	if run == nil || run.Members[charID] == nil || run.Members[charID].RewardState != RewardStateNone || r.daily[dailyKey(run.Dungeon, day, charID)] {
		return false, nil
	}
	if r.daily == nil {
		r.daily = map[string]bool{}
	}
	r.daily[dailyKey(run.Dungeon, day, charID)] = true
	run.Members[charID].RewardState = RewardStatePending
	run.Members[charID].Reward = reward
	return true, nil
}

func (r *memRepo) ListDailyRewarded(_ context.Context, dungeon, day string, charIDs []int64) ([]int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int64
	for _, id := range charIDs {
		if r.daily[dailyKey(dungeon, day, id)] {
			out = append(out, id)
		}
	}
	return out, nil
}

func newMemRepo() *memRepo {
	return &memRepo{nextID: 1, runs: make(map[int64]*Run)}
}

func (r *memRepo) CreateRun(_ context.Context, dungeon string, leaderID int64, channelID, difficulty int, startedAt, endAt time.Time, memberIDs []int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failAdd {
		return 0, errors.New("db error")
	}
	for _, run := range r.runs {
		if run.Status != RunStatusActive {
			continue
		}
		for _, mid := range memberIDs {
			if m, ok := run.Members[mid]; ok && m.Status == MemberStatusIn {
				return 0, ErrAlreadyInRun
			}
		}
	}
	id := r.nextID
	r.nextID++
	run := &Run{
		ID:         id,
		Dungeon:    dungeon,
		LeaderID:   leaderID,
		ChannelID:  channelID,
		Difficulty: difficulty,
		StartedAt:  startedAt,
		EndAt:      endAt,
		Status:     RunStatusActive,
		Members:    make(map[int64]*Member),
	}
	for i, mid := range memberIDs {
		run.Members[mid] = &Member{RunID: id, CharacterID: mid, JoinOrder: i + 1, Status: MemberStatusIn, RewardState: RewardStateNone}
	}
	r.runs[id] = run
	return id, nil
}

func (r *memRepo) ListActiveRuns(_ context.Context) ([]*Run, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*Run
	for _, run := range r.runs {
		if run.Status == RunStatusActive {
			out = append(out, run.Clone())
		}
	}
	return out, nil
}

func (r *memRepo) UpdateProgress(_ context.Context, runID int64, progress Progress) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok || run.Status != RunStatusActive {
		return false, nil
	}
	run.Progress = progress.Clone()
	return true, nil
}

func (r *memRepo) MarkMemberLeft(_ context.Context, runID, charID int64) (bool, int64, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, 0, false, nil
	}
	m, exists := run.Members[charID]
	if !exists || m.Status != MemberStatusIn {
		return false, run.LeaderID, run.Status == RunStatusEnded, nil
	}
	m.Status = MemberStatusLeft
	var active []*Member
	for _, mm := range run.Members {
		if mm.Status == MemberStatusIn {
			active = append(active, mm)
		}
	}
	if len(active) == 0 {
		run.Status = RunStatusEnded
		return true, 0, true, nil
	}
	sort.Slice(active, func(i, j int) bool { return active[i].JoinOrder < active[j].JoinOrder })
	if run.LeaderID == charID {
		run.LeaderID = active[0].CharacterID
	}
	return true, run.LeaderID, false, nil
}

func (r *memRepo) SetLeader(_ context.Context, runID, newLeaderID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok || run.Status != RunStatusActive {
		return false, nil
	}
	m, exists := run.Members[newLeaderID]
	if !exists || m.Status != MemberStatusIn {
		return false, nil
	}
	run.LeaderID = newLeaderID
	return true, nil
}

func (r *memRepo) EndRun(_ context.Context, runID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok || run.Status != RunStatusActive {
		return false, nil
	}
	run.Status = RunStatusEnded
	for _, m := range run.Members {
		m.Status = MemberStatusLeft
	}
	return true, nil
}

func (r *memRepo) SetMemberPendingReward(_ context.Context, runID, charID int64, reward PendingReward) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, exists := run.Members[charID]
	if !exists || m.RewardState != RewardStateNone {
		return false, nil
	}
	m.RewardState = RewardStatePending
	m.Reward = reward
	return true, nil
}

func (r *memRepo) ClaimMemberReward(_ context.Context, runID, charID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, exists := run.Members[charID]
	if !exists || m.RewardState != RewardStatePending {
		return false, nil
	}
	m.RewardState = RewardStateClaimed
	return true, nil
}

func (r *memRepo) RevertMemberRewardPending(_ context.Context, runID, charID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, exists := run.Members[charID]
	if !exists || m.RewardState != RewardStateClaimed {
		return false, nil
	}
	m.RewardState = RewardStatePending
	return true, nil
}

func (r *memRepo) ListPendingRewards(_ context.Context, charID int64) ([]PendingRewardRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []PendingRewardRecord
	for _, run := range r.runs {
		if m, ok := run.Members[charID]; ok && m.RewardState == RewardStatePending {
			out = append(out, PendingRewardRecord{RunID: run.ID, Dungeon: run.Dungeon, Reward: m.Reward})
		}
	}
	return out, nil
}

func TestService_LeaderTransferAndEntryGuard(t *testing.T) {
	repo := newMemRepo()
	svc := NewService(repo)
	spec, _ := SpecByKey(DesertTreasureKey)

	if !svc.TryBeginEntry([]int64{1, 2}) {
		t.Fatal("first TryBeginEntry should succeed")
	}
	if svc.TryBeginEntry([]int64{2, 3}) {
		t.Fatal("overlapping TryBeginEntry should fail")
	}
	svc.EndEntry([]int64{1, 2})

	var notifiedLeader int64
	svc.SetLeaderChangeCallback(func(_ *Run, _, newLeaderID int64) {
		notifiedLeader = newLeaderID
	})

	run, err := svc.CreateRun(context.Background(), spec, 10, 1, 1, []int64{10, 20, 30})
	if err != nil {
		t.Fatalf("CreateRun failed: %v", err)
	}
	res, err := svc.MarkLeft(context.Background(), run.ID, 10)
	if err != nil || !res.Marked || !res.LeaderChanged || res.NewLeaderID != 20 || res.RunEnded {
		t.Fatalf("expected leader transfer to earliest member 20, got %+v err=%v", res, err)
	}
	if notifiedLeader != 20 {
		t.Fatalf("expected leader change callback with 20, got %d", notifiedLeader)
	}
	if _, ok := svc.ActiveRunForChar(20); !ok {
		t.Fatal("member 20 must remain in run")
	}
	res2, err := svc.MarkLeft(context.Background(), run.ID, 20)
	if err != nil || !res2.LeaderChanged || res2.NewLeaderID != 30 {
		t.Fatalf("expected leader transfer to 30, got %+v err=%v", res2, err)
	}
	res3, err := svc.MarkLeft(context.Background(), run.ID, 30)
	if err != nil || !res3.RunEnded {
		t.Fatalf("expected run to end when last member leaves, got %+v err=%v", res3, err)
	}
}
