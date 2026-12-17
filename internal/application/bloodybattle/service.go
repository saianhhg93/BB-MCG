// Application service for Bloody Battle (Activity 60, map 110): scoreboard, personal score, and safe relocation.
package bloodybattle

import (
	"context"
	"strconv"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

const (
	BloodyBattleMapID      = 110
	BloodyBattleSafeX      = 2724
	BloodyBattleSafeY      = 2222
	BloodyBattleReturnMap  = 9
	BloodyBattleReturnX    = 1200
	BloodyBattleReturnY    = 900
	BloodyBattleTotalCreep = 56
)

type Repository interface {
	UpsertBloodyBattleScore(ctx context.Context, sessionDate time.Time, entry domaincombat.BloodyBattleEntry) (int64, error)
	ListBloodyBattleRanks(ctx context.Context, sessionDate time.Time, limit int) ([]domaincombat.BloodyBattleEntry, error)
	GetBloodyBattleScore(ctx context.Context, sessionDate time.Time, charID int64) (int64, error)
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type Service struct {
	repo     Repository
	charRepo CharacterStore
	logger   *zap.Logger
	mu       sync.RWMutex
	scores   map[int64]*domaincombat.BloodyBattleEntry
	nowFn    func() time.Time
}

func NewService(repo Repository, charRepo CharacterStore, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:     repo,
		charRepo: charRepo,
		logger:   logger,
		scores:   make(map[int64]*domaincombat.BloodyBattleEntry),
		nowFn:    time.Now,
	}
}

func (s *Service) AddScore(ctx context.Context, charID int64, charName string, scoreDelta int64, kills, assists int, expDelta int64) int64 {
	today := s.todayDate()
	if s.repo != nil {
		if total, err := s.repo.UpsertBloodyBattleScore(ctx, today, domaincombat.BloodyBattleEntry{
			SessionDate: today,
			CharacterID: charID,
			CharName:    charName,
			Score:       scoreDelta,
			Kills:       kills,
			Assists:     assists,
			ExpEarned:   expDelta,
		}); err == nil {
			return total
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.scores[charID]
	if cur == nil {
		cur = &domaincombat.BloodyBattleEntry{SessionDate: today, CharacterID: charID, CharName: charName}
		s.scores[charID] = cur
	}
	cur.Score += scoreDelta
	cur.Kills += kills
	cur.Assists += assists
	cur.ExpEarned += expDelta
	return cur.Score
}

func (s *Service) GetInfo(ctx context.Context) map[string]interface{} {
	ranks := s.listRanks(ctx, 20)
	wireRanks := make([]map[string]interface{}, 0, len(ranks))
	for i, r := range ranks {
		wireRanks = append(wireRanks, map[string]interface{}{
			"cid":   strconv.FormatInt(r.CharacterID, 10),
			"name":  r.CharName,
			"score": r.Score,
			"rank":  i + 1,
			"exp":   r.ExpEarned,
		})
	}
	return map[string]interface{}{
		"state":      2,
		"rank":       wireRanks,
		"lastTime":   600,
		"curHp":      1000000,
		"lastCreNum": BloodyBattleTotalCreep,
	}
}

func (s *Service) GetPersonalScore(ctx context.Context, charID int64) int64 {
	if charID <= 0 {
		return 0
	}
	if s.repo != nil {
		if sc, err := s.repo.GetBloodyBattleScore(ctx, s.todayDate(), charID); err == nil {
			return sc
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if cur := s.scores[charID]; cur != nil {
		return cur.Score
	}
	return 0
}

func (s *Service) MoveToSafeSpot(ctx context.Context, charID int64) {
	if s.charRepo == nil || charID <= 0 {
		return
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{
		MapID:     BloodyBattleMapID,
		X:         BloodyBattleSafeX,
		Y:         BloodyBattleSafeY,
		Direction: 0,
	})
}

func (s *Service) LeaveToCity(ctx context.Context, charID int64) {
	if s.charRepo == nil || charID <= 0 {
		return
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{
		MapID:     BloodyBattleReturnMap,
		X:         BloodyBattleReturnX,
		Y:         BloodyBattleReturnY,
		Direction: 0,
	})
}

func (s *Service) listRanks(ctx context.Context, limit int) []domaincombat.BloodyBattleEntry {
	if s.repo != nil {
		if rows, err := s.repo.ListBloodyBattleRanks(ctx, s.todayDate(), limit); err == nil {
			return rows
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domaincombat.BloodyBattleEntry, 0, len(s.scores))
	for _, e := range s.scores {
		out = append(out, *e)
	}
	return out
}

func (s *Service) todayDate() time.Time {
	now := s.nowFn()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}
