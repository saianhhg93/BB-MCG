// Thread-safe dungeon instance run service with DB-first writes and active-run memory cache.
package dungeonrun

import (
	"context"
	"sync"
	"time"

	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type Service struct {
	repo           Repository
	clock          func() time.Time
	logger         *zap.Logger
	mu             sync.RWMutex
	runs           map[int64]*Run
	runLocks       map[int64]*runLock
	charToRun      map[int64]int64
	entryInFlight  map[int64]bool
	pendingEvict   map[int64]bool
	onLeaderChange func(run *Run, oldLeaderID, newLeaderID int64)
	onVisibility   VisibilityCallback
	onSpawns       SpawnCallback
	spawnSources   map[string]SpawnSource
	homeSources    map[string]HomeSource
	roll           func(n int) int
	onDailyTask    DailyTaskRecorder
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:          repo,
		clock:         gametime.Now,
		logger:        zap.NewNop(),
		runs:          make(map[int64]*Run),
		runLocks:      make(map[int64]*runLock),
		charToRun:     make(map[int64]int64),
		entryInFlight: make(map[int64]bool),
		pendingEvict:  make(map[int64]bool),
	}
}

func (s *Service) SetLogger(logger *zap.Logger) {
	if logger == nil {
		logger = zap.NewNop()
	}
	s.mu.Lock()
	s.logger = logger
	s.mu.Unlock()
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

	progress := Progress{}
	if s.drawRandomGates(spec, &progress) {
		saved, uErr := s.repo.UpdateProgress(ctx, runID, progress)
		if uErr == nil && !saved {
			uErr = ErrRunNotFound
		}
		if uErr != nil {
			if _, endErr := s.repo.EndRun(ctx, runID); endErr != nil {
				s.log().Error("dungeon run without progress not closed", zap.Int64("run_id", runID), zap.Error(endErr))
			}
			return nil, uErr
		}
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
		Progress:   progress,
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
	run, before, err := s.mutateLocked(ctx, runID, fn)
	if err == nil {
		s.notifyVisibility(before, run)
	}
	return run, err
}

func (s *Service) mutateLocked(ctx context.Context, runID int64, fn func(p *Progress) bool) (*Run, *Progress, error) {
	unlockRun := s.lockRun(runID)
	defer unlockRun()

	s.mu.RLock()
	r, ok := s.runs[runID]
	if !ok || r == nil || r.Status != RunStatusActive {
		s.mu.RUnlock()
		return nil, nil, ErrRunNotFound
	}
	next := r.Progress.Clone()
	before := r.Progress.Clone()
	s.mu.RUnlock()

	if !fn(&next) {
		run, err := s.GetRunOrErr(runID)
		return run, nil, err
	}

	updated, err := s.repo.UpdateProgress(ctx, runID, next)
	if err != nil {
		return nil, nil, err
	}
	if !updated {
		return nil, nil, ErrRunNotFound
	}

	s.mu.Lock()
	if cur, exists := s.runs[runID]; exists && cur != nil {
		cur.Progress = next.Clone()
		r = cur.Clone()
	}
	s.mu.Unlock()
	return r, &before, nil
}

func (s *Service) GetRunOrErr(runID int64) (*Run, error) {
	r, ok := s.GetRun(runID)
	if !ok {
		return nil, ErrRunNotFound
	}
	return r, nil
}

func (s *Service) MarkLeft(ctx context.Context, runID, charID int64) (LeaveResult, error) {
	return s.markLeft(ctx, runID, charID, true)
}

func (s *Service) MarkLeftSilent(ctx context.Context, runID, charID int64) (LeaveResult, error) {
	return s.markLeft(ctx, runID, charID, false)
}

func (s *Service) markLeft(ctx context.Context, runID, charID int64, notify bool) (LeaveResult, error) {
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
			if notify {
				notifyRun = cur.Clone()
				notifyFn = s.onLeaderChange
			}
		}
	}
	s.mu.Unlock()

	if notifyRun != nil && s.abandonWithoutLeader(ctx, notifyRun) {
		notifyRun.Progress.Abandoned = true
	}
	if notifyFn != nil && notifyRun != nil {
		notifyFn(notifyRun, res.OldLeaderID, res.NewLeaderID)
	}
	if res.LeaderChanged && res.NewLeaderID > 0 {
		s.unlockGatesForNewLeader(ctx, runID, res.NewLeaderID)
	}
	s.SettleTimed(ctx, runID)
	return res, nil
}
