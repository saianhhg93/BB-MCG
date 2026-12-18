// Application service for Sunken City (Activity 85, maps 621..645, port map 67): data, enter, leave, and top awards.
package sunken

import (
	"context"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	SunkenStartMapID  = 621
	SunkenEndMapID    = 645
	SunkenPortMapID   = 67
	SunkenMinLevel    = 50
	SunkenTeamMin     = 3
	SunkenTeamMax     = 5
	SunkenDefaultLife = 5
	SunkenMinutes     = 120
	SunkenBonusBeans  = 100
	SunkenTopAwardTID = 4753
)

type Repository interface {
	UpsertSunkenRun(ctx context.Context, run domainpk.SunkenRunRecord) (int64, error)
	ListSunkenRanks(ctx context.Context, weekKey string, limit int) ([]domainpk.SunkenRunRecord, error)
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Service struct {
	repo        Repository
	charRepo    CharacterStore
	featureRepo domainfeature.Repository
	items       ItemGranter
	logger      *zap.Logger
	mu          sync.RWMutex
	activeRuns  map[int64]*domainpk.SunkenRunRecord
	startedAt   map[int64]time.Time
	nowFn       func() time.Time
}

func NewService(repo Repository, charRepo CharacterStore, featureRepo domainfeature.Repository, items ItemGranter, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:        repo,
		charRepo:    charRepo,
		featureRepo: featureRepo,
		items:       items,
		logger:      logger,
		activeRuns:  make(map[int64]*domainpk.SunkenRunRecord),
		startedAt:   make(map[int64]time.Time),
		nowFn:       gametime.Now,
	}
}

func (s *Service) WeekKey() string {
	return gametime.ISOWeekKey(s.nowFn())
}

func (s *Service) NextResetMs() int64 {
	return gametime.NextWeekMonday(s.nowFn()).UnixMilli()
}

func (s *Service) GetData(ctx context.Context, charID int64, partyMemberIDs []int64) map[string]interface{} {
	st := s.loadFeature(ctx, charID)
	weekKey := s.WeekKey()
	used := readSunkenBool(st, "used_"+weekKey)
	cleared := readSunkenBool(st, "cleared_"+weekKey)
	taken := readSunkenBool(st, "top_taken_"+weekKey)

	s.mu.RLock()
	active := s.activeRuns[charID]
	s.mu.RUnlock()
	stage := 0
	rejoin := false
	if active != nil && !active.Cleared {
		stage = active.Stage
		rejoin = true
	}

	teamList := s.buildTeamRoster(ctx, charID, partyMemberIDs, weekKey)
	ranks := s.listRanks(ctx, weekKey, 20)
	myRank := 0
	wireRanks := make([]map[string]interface{}, 0, len(ranks))
	for i, r := range ranks {
		rankNum := i + 1
		if r.LeaderID == charID && myRank == 0 {
			myRank = rankNum
		} else {
			for _, m := range r.Members {
				if m.CID == charID && myRank == 0 {
					myRank = rankNum
				}
			}
		}
		wireMembers := make([]map[string]interface{}, 0, len(r.Members))
		for _, m := range r.Members {
			wireMembers = append(wireMembers, map[string]interface{}{
				"name":    m.Name,
				"level":   m.Level,
				"classId": m.ClassID,
				"gender":  m.Gender,
			})
		}
		wireRanks = append(wireRanks, map[string]interface{}{
			"rank":    rankNum,
			"lives":   r.Lives,
			"time":    r.DurationMs,
			"members": wireMembers,
		})
	}
	topItems := []map[string]interface{}{{"tid": SunkenTopAwardTID, "n": 1}}
	tops := []map[string]interface{}{
		{"from": 1, "to": 1, "items": []map[string]interface{}{{"tid": SunkenTopAwardTID, "n": 3}}},
		{"from": 2, "to": 5, "items": []map[string]interface{}{{"tid": SunkenTopAwardTID, "n": 2}}},
		{"from": 6, "to": 20, "items": []map[string]interface{}{{"tid": SunkenTopAwardTID, "n": 1}}},
	}

	return map[string]interface{}{
		"curse":   1,
		"resetAt": float64(s.NextResetMs()),
		"me": map[string]interface{}{
			"used":    used,
			"stage":   stage,
			"cleared": cleared,
			"rejoin":  rejoin,
		},
		"cfg": map[string]interface{}{
			"minLevel": SunkenMinLevel,
			"teamMin":  SunkenTeamMin,
			"teamMax":  SunkenTeamMax,
			"lives":    SunkenDefaultLife,
			"minutes":  SunkenMinutes,
			"beans":    []int{20, 30, 50, 100, 200},
			"bonus":    SunkenBonusBeans,
		},
		"team": teamList,
		"rank": wireRanks,
		"top": map[string]interface{}{
			"week":  weekKey,
			"rank":  myRank,
			"items": topItems,
			"taken": taken,
		},
		"tops": tops,
	}
}

func (s *Service) Enter(ctx context.Context, charID int64, partyMemberIDs []int64) (map[string]interface{}, map[string]interface{}) {
	if s.charRepo == nil || charID <= 0 {
		return map[string]interface{}{"f": false, "e": "SUNKEN_ERR_CLOSED"}, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"f": false, "e": "SUNKEN_ERR_AWAY"}, nil
	}
	if char.Level < SunkenMinLevel {
		return map[string]interface{}{"f": false, "e": "SUNKEN_ERR_LEVEL"}, nil
	}
	weekKey := s.WeekKey()
	st := s.loadFeature(ctx, charID)
	if readSunkenBool(st, "used_"+weekKey) {
		return map[string]interface{}{"f": false, "e": "SUNKEN_ERR_USED"}, nil
	}
	if len(partyMemberIDs) < SunkenTeamMin || len(partyMemberIDs) > SunkenTeamMax {
		return map[string]interface{}{"f": false, "e": "SUNKEN_ERR_AWAY"}, nil
	}

	members := []domainpk.SunkenMember{{
		CID:     char.ID,
		Name:    char.Name,
		Level:   char.Level,
		ClassID: char.ClassID,
		Gender:  char.Gender,
	}}
	for _, mid := range partyMemberIDs {
		if mid <= 0 || mid == charID {
			continue
		}
		if mc, mErr := s.charRepo.FindByID(ctx, mid); mErr == nil && mc != nil {
			members = append(members, domainpk.SunkenMember{
				CID:     mc.ID,
				Name:    mc.Name,
				Level:   mc.Level,
				ClassID: mc.ClassID,
				Gender:  mc.Gender,
			})
		}
	}

	run := domainpk.SunkenRunRecord{
		WeekKey:  weekKey,
		LeaderID: charID,
		Members:  members,
		Stage:    1,
		Floor:    1,
		Lives:    SunkenDefaultLife,
		Curse:    1,
	}
	if s.repo != nil {
		if rid, uErr := s.repo.UpsertSunkenRun(ctx, run); uErr == nil {
			run.RunID = rid
		}
	}
	now := s.nowFn()
	s.mu.Lock()
	s.activeRuns[charID] = &run
	s.startedAt[charID] = now
	s.mu.Unlock()

	st["used_"+weekKey] = true
	s.saveFeature(ctx, charID, st)
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: SunkenStartMapID, X: 600, Y: 600})

	endAt := now.Add(time.Duration(SunkenMinutes) * time.Minute).UnixMilli()
	stateDTO := map[string]interface{}{
		"stage":    1,
		"floor":    1,
		"route":    []int{1, 6, 13, 21, 25},
		"lives":    SunkenDefaultLife,
		"livesMax": SunkenDefaultLife,
		"endAt":    float64(endAt),
		"curse":    1,
		"cleared":  false,
		"goal":     map[string]interface{}{"cur": 0, "max": 5},
	}
	return map[string]interface{}{"f": true}, stateDTO
}

func (s *Service) Leave(ctx context.Context, charID int64) bool {
	s.mu.Lock()
	delete(s.activeRuns, charID)
	delete(s.startedAt, charID)
	s.mu.Unlock()
	if s.charRepo != nil && charID > 0 {
		_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: SunkenPortMapID, X: 800, Y: 600})
	}
	return true
}

func (s *Service) CompleteRun(ctx context.Context, charID int64) error {
	weekKey := s.WeekKey()
	s.mu.Lock()
	run := s.activeRuns[charID]
	var copyRun domainpk.SunkenRunRecord
	if run != nil {
		run.Cleared = true
		copyRun = *run
	}
	started := s.startedAt[charID]
	if !started.IsZero() && run != nil {
		copyRun.DurationMs = s.nowFn().Sub(started).Milliseconds()
	}
	delete(s.startedAt, charID)
	s.mu.Unlock()

	if copyRun.LeaderID > 0 && s.repo != nil {
		_, _ = s.repo.UpsertSunkenRun(ctx, copyRun)
	}
	clearedIDs := map[int64]bool{charID: true}
	for _, m := range copyRun.Members {
		if m.CID > 0 {
			clearedIDs[m.CID] = true
		}
	}
	for cid := range clearedIDs {
		if cid <= 0 {
			continue
		}
		st := s.loadFeature(ctx, cid)
		st["cleared_"+weekKey] = true
		s.saveFeature(ctx, cid, st)
	}
	return nil
}

func (s *Service) OnSunkenBattleEnd(ctx context.Context, mapID int, playerCharIDs []int64, playerWon bool) {
	if mapID < SunkenStartMapID || mapID > SunkenEndMapID || len(playerCharIDs) == 0 {
		return
	}
	inPlayers := make(map[int64]bool, len(playerCharIDs))
	for _, cid := range playerCharIDs {
		if cid > 0 {
			inPlayers[cid] = true
		}
	}
	if len(inPlayers) == 0 {
		return
	}

	s.mu.Lock()
	var matchedLeader int64
	var copyRun domainpk.SunkenRunRecord
	for leaderID, run := range s.activeRuns {
		if run == nil {
			continue
		}
		if inPlayers[leaderID] {
			matchedLeader = leaderID
			copyRun = *run
			break
		}
		for _, m := range run.Members {
			if inPlayers[m.CID] {
				matchedLeader = leaderID
				copyRun = *run
				break
			}
		}
		if matchedLeader > 0 {
			break
		}
	}
	if matchedLeader <= 0 {
		s.mu.Unlock()
		return
	}
	run := s.activeRuns[matchedLeader]
	if !playerWon {
		if run.Lives > 0 {
			run.Lives--
		}
		copyRun = *run
		if run.Lives <= 0 {
			delete(s.activeRuns, matchedLeader)
			delete(s.startedAt, matchedLeader)
		}
		s.mu.Unlock()
		if s.repo != nil {
			_, _ = s.repo.UpsertSunkenRun(ctx, copyRun)
		}
		return
	}
	floor := mapID - SunkenStartMapID + 1
	stage := 1 + (mapID-SunkenStartMapID)/5
	if stage > 5 {
		stage = 5
	}
	if floor > run.Floor {
		run.Floor = floor
	}
	if stage > run.Stage {
		run.Stage = stage
	}
	copyRun = *run
	s.mu.Unlock()

	if mapID == SunkenEndMapID {
		_ = s.CompleteRun(ctx, matchedLeader)
		return
	}
	if s.repo != nil {
		_, _ = s.repo.UpsertSunkenRun(ctx, copyRun)
	}
}

func (s *Service) ExpireTimedOutRuns(ctx context.Context, now time.Time) []int64 {
	cutoff := now.Add(-time.Duration(SunkenMinutes) * time.Minute)
	var expired []int64
	s.mu.Lock()
	for cid, start := range s.startedAt {
		if !start.After(cutoff) {
			expired = append(expired, cid)
			delete(s.startedAt, cid)
			delete(s.activeRuns, cid)
		}
	}
	s.mu.Unlock()
	for _, cid := range expired {
		if s.charRepo != nil && cid > 0 {
			_ = s.charRepo.UpdatePosition(ctx, cid, domainchar.Position{MapID: SunkenPortMapID, X: 800, Y: 600})
		}
	}
	return expired
}

func (s *Service) TakeTopAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	if s.charRepo == nil || charID <= 0 {
		return nil, false
	}
	weekKey := s.WeekKey()
	st := s.loadFeature(ctx, charID)
	if readSunkenBool(st, "top_taken_"+weekKey) {
		return nil, false
	}
	ranks := s.listRanks(ctx, weekKey, 20)
	ranked := false
	for _, r := range ranks {
		if !r.Cleared {
			continue
		}
		if r.LeaderID == charID {
			ranked = true
			break
		}
		for _, m := range r.Members {
			if m.CID == charID {
				ranked = true
				break
			}
		}
	}
	if !ranked {
		return nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, false
	}
	_ = char.AddCurrency(domainchar.CurrencyMCBeans, SunkenBonusBeans)
	_ = s.charRepo.Update(ctx, char)
	if s.items != nil {
		_ = s.items.GrantItem(ctx, charID, SunkenTopAwardTID, 1)
	}
	st["top_taken_"+weekKey] = true
	s.saveFeature(ctx, charID, st)
	return char, true
}

func (s *Service) buildTeamRoster(ctx context.Context, charID int64, partyMemberIDs []int64, weekKey string) []map[string]interface{} {
	ids := []int64{}
	seen := map[int64]bool{}
	for _, id := range partyMemberIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if !seen[charID] && charID > 0 {
		ids = append([]int64{charID}, ids...)
	}
	out := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		if s.charRepo == nil {
			continue
		}
		c, err := s.charRepo.FindByID(ctx, id)
		if err != nil || c == nil {
			continue
		}
		reason := ""
		ok := true
		if c.Level < SunkenMinLevel {
			ok = false
			reason = "SUNKEN_ERR_LEVEL"
		} else if readSunkenBool(s.loadFeature(ctx, id), "used_"+weekKey) {
			ok = false
			reason = "SUNKEN_ERR_USED"
		}
		out = append(out, map[string]interface{}{
			"cid":    c.ID,
			"name":   c.Name,
			"level":  c.Level,
			"ok":     ok,
			"reason": reason,
		})
	}
	return out
}

func (s *Service) listRanks(ctx context.Context, weekKey string, limit int) []domainpk.SunkenRunRecord {
	if s.repo == nil {
		return nil
	}
	rows, err := s.repo.ListSunkenRanks(ctx, weekKey, limit)
	if err != nil {
		return nil
	}
	return rows
}

func (s *Service) loadFeature(ctx context.Context, charID int64) map[string]interface{} {
	out := make(map[string]interface{})
	if s.featureRepo == nil || charID <= 0 {
		return out
	}
	if list, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID); err == nil {
		for _, st := range list {
			if st != nil && st.FeatureKey == domainfeature.FeatureSunken {
				for k, v := range st.State {
					out[k] = v
				}
				break
			}
		}
	}
	return out
}

func (s *Service) saveFeature(ctx context.Context, charID int64, st map[string]interface{}) {
	if s.featureRepo == nil || charID <= 0 {
		return
	}
	_ = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureSunken,
		State:       st,
	})
}

func readSunkenBool(m map[string]interface{}, key string) bool {
	if m == nil {
		return false
	}
	b, _ := m[key].(bool)
	return b
}
