// Open-sourced by BaoLT

// PPVEService manages Pet PVE tower (Không Gian Điêu Khắc) state for a character: ranking, loading and wiring.
// Challenges live in ppve_challenge.go, the panel mutations in ppve_panel.go and carving in ppve_icon.go.
// Every mutation holds the character's lock, so a double click cannot spend or grant twice.
package pet

import (
	"context"
	"fmt"
	"sync"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/petarena"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

const (
	PPVEMaxFloor       = 150
	PPVEFreeChallenges = 3
	PPVEFreeExchanges  = 1
	PPVERankLimit      = 50
)

var ErrNoFreeChallenges = domainfeature.ErrPPVENoFreeChallenges
var ErrAlreadyMaxFloor = domainfeature.ErrPPVEMaxFloor

type PPVEState struct {
	PPVEFloor           int                    `json:"ppvefloor"`
	TodayFloor          int                    `json:"todayFloor"`
	KP                  int                    `json:"kp"`
	FreeTime            int                    `json:"freeTime"`
	GoldTime            int                    `json:"goldTime"`
	GoldClgTime         int                    `json:"goldClgTime"`
	AwardTime           int                    `json:"awardTime"`
	Gold4AwardTimeDaily int                    `json:"gold4awardTimeDaily"`
	MasterLevel         int                    `json:"mlv"`
	LastResetDay        string                 `json:"lastResetDay"`
	LastDailyDay        string                 `json:"lastDailyDay"`
	P                   map[string]interface{} `json:"p"`
	PPVEConfig          map[string]interface{} `json:"ppveConfig"`
}

type PPVERankEntry struct {
	CID      string `json:"cid"`
	ClassID  string `json:"classId"`
	FloorNum int    `json:"floorNum"`
	Level    int    `json:"level"`
	Name     string `json:"name"`
}

type PPVEChallengeResult struct {
	State      *PPVEState
	FloorNum   int
	ReplayID   string
	Won        bool
	Unfinished bool
	AwardItem  int
	RankList   []PPVERankEntry
	MyRank     int
}

type PPVERankProvider interface {
	PPVEGetRank(ctx context.Context, charID int64, limit int) (*domainfeature.PPVERankResult, error)
}

type PPVETeamProvider interface {
	CheckDuelFormation(ctx context.Context, charID int64, conf map[string]interface{}, rules DuelRules) error
	DuelTeam(ctx context.Context, charID int64, conf map[string]interface{}) ([]petarena.DuelUnit, error)
}

type PPVEService struct {
	repo        domainfeature.Repository
	chars       domainchar.Repository
	teams       PPVETeamProvider
	duels       petarena.DuelSimulator
	locks       sync.Map
	gameData    PPVEGameData
	rank        PPVERankProvider
	replayMu    sync.RWMutex
	replays     map[string]*petarena.DuelReplay
	replayOrder []string
	logger      *zap.Logger
}

func NewPPVEService(repo domainfeature.Repository, chars domainchar.Repository, logger *zap.Logger) *PPVEService {
	return &PPVEService{repo: repo, chars: chars, logger: logger}
}

func (s *PPVEService) SetDuelDependencies(teams PPVETeamProvider, duels petarena.DuelSimulator) {
	s.teams = teams
	s.duels = duels
}

func (s *PPVEService) lockCharacter(charID int64) func() {
	v, _ := s.locks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *PPVEService) SetRankProvider(p PPVERankProvider) {
	if s == nil || p == nil {
		return
	}
	s.rank = p
}

func (s *PPVEService) GetRank(ctx context.Context, charID int64, limit int) ([]PPVERankEntry, int, error) {
	if s == nil || s.rank == nil {
		return []PPVERankEntry{}, -1, nil
	}
	res, err := s.rank.PPVEGetRank(ctx, charID, limit)
	if err != nil {
		return nil, -1, err
	}
	if res == nil {
		return []PPVERankEntry{}, -1, nil
	}
	entries := make([]PPVERankEntry, 0, len(res.Entries))
	for _, e := range res.Entries {
		entries = append(entries, PPVERankEntry{
			CID:      e.CID,
			ClassID:  e.ClassID,
			FloorNum: e.FloorNum,
			Level:    e.Level,
			Name:     e.Name,
		})
	}
	return entries, res.MyRank, nil
}

func (s *PPVEService) LoadState(ctx context.Context, charID int64) (*PPVEState, error) {
	if s == nil || s.repo == nil {
		return defaultPPVEState(), nil
	}
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("ppve: load feature state: %w", err)
	}
	for _, st := range states {
		if st == nil || st.FeatureKey != domainfeature.FeaturePetPVE {
			continue
		}
		return decodePPVEState(st.State), nil
	}
	return defaultPPVEState(), nil
}
