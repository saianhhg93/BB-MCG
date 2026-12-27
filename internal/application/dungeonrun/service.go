// Thread-safe dungeon instance run service with DB-first writes and active-run memory cache.
package dungeonrun

import (
	"context"
	"sync"
	"time"

	"mcgame-server/pkg/gametime"
)

type Service struct {
	repo           Repository
	clock          func() time.Time
	mu             sync.RWMutex
	runs           map[int64]*Run
	charToRun      map[int64]int64
	entryInFlight  map[int64]bool
	pendingEvict   map[int64]bool
	onLeaderChange func(run *Run, oldLeaderID, newLeaderID int64)
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:          repo,
		clock:         gametime.Now,
		runs:          make(map[int64]*Run),
		charToRun:     make(map[int64]int64),
		entryInFlight: make(map[int64]bool),
		pendingEvict:  make(map[int64]bool),
	}
}

func (s *Service) SetClock(fn func() time.Time) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	s.clock = fn
	s.mu.Unlock()
}

func (s *Service) SetLeaderChangeCallback(fn func(run *Run, oldLeaderID, newLeaderID int64)) {
	s.mu.Lock()
	s.onLeaderChange = fn
	s.mu.Unlock()
}

func (s *Service) Now() time.Time {
	s.mu.RLock()
	fn := s.clock
	s.mu.RUnlock()
	if fn == nil {
		return gametime.Now()
	}
	return fn()
}

func (s *Service) TryBeginEntry(charIDs []int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range charIDs {
		if id > 0 && s.entryInFlight[id] {
			return false
		}
	}
	for _, id := range charIDs {
		if id > 0 {
			s.entryInFlight[id] = true
		}
	}
	return true
}

func (s *Service) EndEntry(charIDs []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range charIDs {
		delete(s.entryInFlight, id)
	}
}

func (s *Service) LoadActiveRuns(ctx context.Context) (int, error) {
	if s.repo == nil {
		return 0, nil
	}
	active, err := s.repo.ListActiveRuns(ctx)
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs = make(map[int64]*Run, len(active))
	s.charToRun = make(map[int64]int64)
	for _, r := range active {
		if r == nil || r.Status != RunStatusActive {
			continue
		}
		cp := r.Clone()
		s.runs[cp.ID] = cp
		for cid, m := range cp.Members {
			if m != nil && m.Status == MemberStatusIn {
				s.charToRun[cid] = cp.ID
			}
		}
	}
	return len(s.runs), nil
}

func (s *Service) CreateRun(ctx context.Context, spec DungeonSpec, leaderID int64, channelID, difficulty int, memberIDs []int64) (*Run, error) {
	if s.repo == nil {
		return nil, ErrRunNotFound
	}
	if difficulty <= 0 {
		difficulty = 1
	}
	now := s.Now()
	endAt := now.Add(spec.Duration)
	dedup := make([]int64, 0, len(memberIDs))
	seen := make(map[int64]bool, len(memberIDs))
	for _, id := range memberIDs {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		dedup = append(dedup, id)
	}
	if len(dedup) < spec.MinPlayers {
		return nil, ErrInvalidMember
	}

	s.mu.RLock()
	for _, id := range dedup {
		if _, exists := s.charToRun[id]; exists {
			s.mu.RUnlock()
			return nil, ErrAlreadyInRun
		}
	}
	s.mu.RUnlock()

	runID, err := s.repo.CreateRun(ctx, spec.Key, leaderID, channelID, difficulty, now, endAt, dedup)
	if err != nil {
		return nil, err
	}

	run := &Run{
		ID:         runID,
		Dungeon:    spec.Key,
		LeaderID:   leaderID,
		ChannelID:  channelID,
		Difficulty: difficulty,
		StartedAt:  now,
		EndAt:      endAt,
		Status:     RunStatusActive,
		Progress:   Progress{},
		Members:    make(map[int64]*Member, len(dedup)),
	}
	for i, id := range dedup {
		run.Members[id] = &Member{
			RunID:       runID,
			CharacterID: id,
			JoinOrder:   i + 1,
			Status:      MemberStatusIn,
			RewardState: RewardStateNone,
		}
	}

	s.mu.Lock()
	s.runs[runID] = run
	for _, id := range dedup {
		s.charToRun[id] = runID
	}
	s.mu.Unlock()

	return run.Clone(), nil
}

func (s *Service) GetRun(runID int64) (*Run, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.runs[runID]
	if !ok || r == nil {
		return nil, false
	}
	return r.Clone(), true
}

func (s *Service) ActiveRunForChar(charID int64) (*Run, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runID, ok := s.charToRun[charID]
	if !ok || runID <= 0 {
		return nil, false
	}
	r, exists := s.runs[runID]
	if !exists || r == nil || r.Status != RunStatusActive {
		return nil, false
	}
	return r.Clone(), true
}

func (s *Service) ActiveRunIDForChar(charID int64) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.charToRun[charID]
}

func (s *Service) ListCachedActiveRuns() []*Run {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Run, 0, len(s.runs))
	for _, r := range s.runs {
		if r != nil && r.Status == RunStatusActive {
			out = append(out, r.Clone())
		}
	}
	return out
}

func (s *Service) IsRunMap(runID int64, mapID int) bool {
	if runID <= 0 || mapID <= 0 {
		return false
	}
	s.mu.RLock()
	r, ok := s.runs[runID]
	var dungeonKey string
	if ok && r != nil && r.Status == RunStatusActive {
		dungeonKey = r.Dungeon
	}
	s.mu.RUnlock()
	if dungeonKey == "" {
		return false
	}
	spec, ok := SpecByKey(dungeonKey)
	if !ok {
		return false
	}
	return spec.HasMap(mapID)
}

func (s *Service) MutateProgress(ctx context.Context, runID int64, fn func(p *Progress) bool) (*Run, error) {
	s.mu.RLock()
	r, ok := s.runs[runID]
	if !ok || r == nil || r.Status != RunStatusActive {
		s.mu.RUnlock()
		return nil, ErrRunNotFound
	}
	next := r.Progress.Clone()
	s.mu.RUnlock()

	if !fn(&next) {
		return s.GetRunOrErr(runID)
	}

	updated, err := s.repo.UpdateProgress(ctx, runID, next)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrRunNotFound
	}

	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		cur.Progress = next.Clone()
		r = cur.Clone()
	}
	s.mu.Unlock()
	return r, nil
}

func (s *Service) GetRunOrErr(runID int64) (*Run, error) {
	r, ok := s.GetRun(runID)
	if !ok {
		return nil, ErrRunNotFound
	}
	return r, nil
}

func (s *Service) MarkLeft(ctx context.Context, runID, charID int64) (LeaveResult, error) {
	var res LeaveResult
	if s.repo == nil {
		return res, ErrRunNotFound
	}
	s.mu.RLock()
	if cur, ok := s.runs[runID]; ok && cur != nil {
		res.OldLeaderID = cur.LeaderID
	}
	s.mu.RUnlock()

	marked, newLeaderID, runEnded, err := s.repo.MarkMemberLeft(ctx, runID, charID)
	if err != nil {
		return res, err
	}
	res.Marked = marked
	res.NewLeaderID = newLeaderID
	res.RunEnded = runEnded

	var notifyRun *Run
	var notifyFn func(run *Run, oldLeaderID, newLeaderID int64)

	s.mu.Lock()
	delete(s.pendingEvict, charID)
	if s.charToRun[charID] == runID {
		delete(s.charToRun, charID)
	}
	if cur, ok := s.runs[runID]; ok && cur != nil {
		if m, exists := cur.Members[charID]; exists && m != nil {
			m.Status = MemberStatusLeft
		}
		if runEnded {
			cur.Status = RunStatusEnded
			for cid := range cur.Members {
				if s.charToRun[cid] == runID {
					delete(s.charToRun, cid)
				}
			}
			delete(s.runs, runID)
		} else if marked && newLeaderID > 0 && cur.LeaderID != newLeaderID {
			res.LeaderChanged = true
			cur.LeaderID = newLeaderID
			notifyRun = cur.Clone()
			notifyFn = s.onLeaderChange
		}
	}
	s.mu.Unlock()

	if notifyFn != nil && notifyRun != nil {
		notifyFn(notifyRun, res.OldLeaderID, res.NewLeaderID)
	}
	if res.LeaderChanged && res.NewLeaderID > 0 {
		s.unlockGatesForNewLeader(ctx, runID, res.NewLeaderID)
	}
	return res, nil
}

func (s *Service) TransferLeader(ctx context.Context, runID, newLeaderID int64) (bool, error) {
	if s.repo == nil {
		return false, ErrRunNotFound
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
