// Pending reward state transitions and deferred post-battle eviction helpers for dungeonrun.Service.
package dungeonrun

import "context"

func (s *Service) SetPendingReward(ctx context.Context, runID, charID int64, reward PendingReward) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	ok, err := s.repo.SetMemberPendingReward(ctx, runID, charID, reward)
	if err != nil || !ok {
		return ok, err
	}
	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		if m, mExists := cur.Members[charID]; mExists && m != nil {
			m.RewardState = RewardStatePending
			m.Reward = reward
		}
	}
	s.mu.Unlock()
	return true, nil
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
