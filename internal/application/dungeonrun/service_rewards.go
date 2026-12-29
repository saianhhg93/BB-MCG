// Pending reward state transitions, per-run progress mutex, and deferred eviction helpers for dungeonrun.Service.
package dungeonrun

import (
	"context"
	"sync"

	"go.uber.org/zap"
)

func (s *Service) log() *zap.Logger {
	s.mu.RLock()
	l := s.logger
	s.mu.RUnlock()
	if l == nil {
		return zap.NewNop()
	}
	return l
}

type runLock struct {
	mu   sync.Mutex
	refs int
}

func (s *Service) lockRun(runID int64) func() {
	s.mu.Lock()
	lock, ok := s.runLocks[runID]
	if !ok {
		lock = &runLock{}
		s.runLocks[runID] = lock
	}
	lock.refs++
	s.mu.Unlock()
	lock.mu.Lock()
	return func() {
		lock.mu.Unlock()
		s.mu.Lock()
		lock.refs--
		if lock.refs == 0 {
			delete(s.runLocks, runID)
		}
		s.mu.Unlock()
	}
}

func (s *Service) runLeaderID(runID int64) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if cur, ok := s.runs[runID]; ok && cur != nil {
		return cur.LeaderID
	}
	return 0
}

func (s *Service) SetPendingReward(ctx context.Context, runID, charID int64, reward PendingReward) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	ok, err := s.repo.SetMemberPendingReward(ctx, runID, charID, reward)
	if err != nil || !ok {
		return ok, err
	}
	s.cachePendingReward(runID, charID, reward)
	return true, nil
}

func (s *Service) cachePendingReward(runID, charID int64, reward PendingReward) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		if m, mExists := cur.Members[charID]; mExists && m != nil {
			m.RewardState = RewardStatePending
			m.Reward = reward
		}
	}
}

func (s *Service) ClaimPendingReward(ctx context.Context, runID, charID int64) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	ok, err := s.repo.ClaimMemberReward(ctx, runID, charID)
	if err != nil || !ok {
		return ok, err
	}
	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		if m, mExists := cur.Members[charID]; mExists && m != nil {
			m.RewardState = RewardStateClaimed
		}
	}
	s.mu.Unlock()
	return true, nil
}

func (s *Service) RevertPendingReward(ctx context.Context, runID, charID int64) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	ok, err := s.repo.RevertMemberRewardPending(ctx, runID, charID)
	if err != nil || !ok {
		return ok, err
	}
	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		if m, mExists := cur.Members[charID]; mExists && m != nil {
			m.RewardState = RewardStatePending
		}
	}
	s.mu.Unlock()
	return true, nil
}

func (s *Service) ListPendingRewards(ctx context.Context, charID int64) ([]PendingRewardRecord, error) {
	if s.repo == nil {
		return nil, nil
	}
	return s.repo.ListPendingRewards(ctx, charID)
}

func (s *Service) MarkPendingEvict(charID int64) {
	if charID <= 0 {
		return
	}
	s.mu.Lock()
	s.pendingEvict[charID] = true
	s.mu.Unlock()
}

func (s *Service) HasPendingEvict(charID int64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pendingEvict[charID]
}

func (s *Service) ConsumePendingEvict(charID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pendingEvict[charID] {
		return false
	}
	delete(s.pendingEvict, charID)
	return true
}

func (s *Service) PendingEvictCharIDs() []int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]int64, 0, len(s.pendingEvict))
	for cid := range s.pendingEvict {
		out = append(out, cid)
	}
	return out
}

func (s *Service) TransferLeader(ctx context.Context, runID, newLeaderID int64) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	if run, ok := s.GetRun(runID); ok && run.FixedLeader() {
		return false, nil
	}
	ok, err := s.repo.SetLeader(ctx, runID, newLeaderID)
	if err != nil || !ok {
		return ok, err
	}
	var oldLeaderID int64
	var notifyRun *Run
	var notifyFn func(run *Run, oldLeaderID, newLeaderID int64)
	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		oldLeaderID = cur.LeaderID
		cur.LeaderID = newLeaderID
		if oldLeaderID != newLeaderID {
			notifyRun = cur.Clone()
			notifyFn = s.onLeaderChange
		}
	}
	s.mu.Unlock()
	if notifyFn != nil && notifyRun != nil {
		notifyFn(notifyRun, oldLeaderID, newLeaderID)
	}
	if oldLeaderID != newLeaderID {
		s.unlockGatesForNewLeader(ctx, runID, newLeaderID)
	}
	return true, nil
}

func (s *Service) EndRun(ctx context.Context, runID int64) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	ok, err := s.repo.EndRun(ctx, runID)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		cur.Status = RunStatusEnded
		for cid, m := range cur.Members {
			if m != nil {
				m.Status = MemberStatusLeft
			}
			delete(s.pendingEvict, cid)
			if s.charToRun[cid] == runID {
				delete(s.charToRun, cid)
			}
		}
		delete(s.runs, runID)
	}
	s.mu.Unlock()
	return ok, nil
}
