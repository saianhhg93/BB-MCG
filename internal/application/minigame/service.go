// Application service and shared state helpers for Phase 6B mini-games (52 RPCs).
package minigame

import (
	"context"
	"math/rand"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type RankStore interface {
	UpsertRanking(ctx context.Context, gameKey, seasonKey string, charID int64, charName string, classID, score int) error
	ListRanks(ctx context.Context, gameKey, seasonKey string, limit int) ([]postgres.MinigameRankRow, error)
	ClaimRankAward(ctx context.Context, gameKey, seasonKey string, charID int64) (bool, int, int, error)
	UpsertQuizTicket(ctx context.Context, id, charID int64, title, contact, content, submitTime string) (int64, error)
	ListQuizTickets(ctx context.Context, charID int64, state int) ([]postgres.QuizTicketRow, error)
}

type GameDataProvider interface {
	GetAnswer(id int) *models.AnswerTemplate
	ListAnswers() []*models.AnswerTemplate
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Service struct {
	featureRepo domainfeature.Repository
	charRepo    CharacterStore
	rankRepo    RankStore
	gameData    GameDataProvider
	items       ItemGranter
	logger      *zap.Logger
	nowFn       func() time.Time
	rngMu       sync.Mutex
	rng         *rand.Rand
	memMu       sync.Mutex
	memStates   map[int64]map[string]interface{}
	cardLocks   sync.Map
}

func NewService(
	featureRepo domainfeature.Repository,
	charRepo CharacterStore,
	rankRepo RankStore,
	gameData GameDataProvider,
	items ItemGranter,
	logger *zap.Logger,
) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		rankRepo:    rankRepo,
		gameData:    gameData,
		items:       items,
		logger:      logger,
		nowFn:       gametime.Now,
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
		memStates:   make(map[int64]map[string]interface{}),
	}
}

func (s *Service) SetNowFunc(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *Service) randInt(n int) int {
	if n <= 1 {
		return 0
	}
	s.rngMu.Lock()
	defer s.rngMu.Unlock()
	return s.rng.Intn(n)
}

func (s *Service) todayKey() string {
	return gametime.DayKey(s.nowFn())
}

func (s *Service) seasonKey() string {
	return gametime.ISOWeekKey(s.nowFn())
}

func weekKey(y, w int) string {
	buf := []byte{
		byte('0' + (y/1000)%10),
		byte('0' + (y/100)%10),
		byte('0' + (y/10)%10),
		byte('0' + y%10),
		'-', 'W',
		byte('0' + (w/10)%10),
		byte('0' + w%10),
	}
	return string(buf)
}

func (s *Service) loadDayState(ctx context.Context, charID int64) map[string]interface{} {
	today := s.todayKey()
	var state map[string]interface{}
	if s.featureRepo != nil && charID > 0 {
		states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
		if err == nil {
			for _, fs := range states {
				if fs != nil && fs.FeatureKey == domainfeature.FeatureMinigame && fs.State != nil {
					state = fs.State
					break
				}
			}
		}
	}
	if state == nil {
		s.memMu.Lock()
		if existing := s.memStates[charID]; existing != nil {
			state = existing
		}
		s.memMu.Unlock()
	}
	if state == nil || stringFromMap(state, "dayKey") != today {
		state = map[string]interface{}{
			"dayKey": today,
		}
	}
	return state
}

func (s *Service) lockCard(charID int64) func() {
	val, _ := s.cardLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := val.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) saveStateErr(ctx context.Context, charID int64, state map[string]interface{}) error {
	if state == nil || charID <= 0 {
		return nil
	}
	if s.featureRepo != nil {
		return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureMinigame,
			State:       state,
		})
	}
	s.memMu.Lock()
	s.memStates[charID] = state
	s.memMu.Unlock()
	return nil
}

func (s *Service) saveState(ctx context.Context, charID int64, state map[string]interface{}) {
	_ = s.saveStateErr(ctx, charID, state)
}

func (s *Service) loadChar(ctx context.Context, charID int64) *domainchar.Character {
	if s.charRepo == nil || charID <= 0 {
		return nil
	}
	c, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil
	}
	return c
}

func (s *Service) deductGold(ctx context.Context, charID int64, cost int64) (*domainchar.Character, bool) {
	if cost <= 0 {
		return s.loadChar(ctx, charID), true
	}
	c := s.loadChar(ctx, charID)
	if c == nil {
		return nil, false
	}
	if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return c, false
	}
	if err := s.charRepo.Update(ctx, c); err != nil {
		return c, false
	}
	return c, true
}

func (s *Service) grantRewards(ctx context.Context, charID int64, moneyBind, exp int64, curType, curAmt int) *domainchar.Character {
	c := s.loadChar(ctx, charID)
	if c == nil {
		return nil
	}
	if moneyBind > 0 {
		_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, moneyBind)
	}
	if exp > 0 {
		c.GainExperience(exp)
	}
	if curType > 0 && curAmt > 0 {
		_ = c.AddCurrency(curType, curAmt)
	}
	_ = s.charRepo.Update(ctx, c)
	return c
}

func (s *Service) upsertRank(ctx context.Context, gameKey string, charID int64, score int) {
	if s.rankRepo == nil || charID <= 0 || score <= 0 {
		return
	}
	name := ""
	classID := 0
	if c := s.loadChar(ctx, charID); c != nil {
		name = c.Name
		classID = c.ClassID
	}
	_ = s.rankRepo.UpsertRanking(ctx, gameKey, s.seasonKey(), charID, name, classID, score)
}

func (s *Service) claimRankAward(ctx context.Context, gameKey string, charID int64, baseMoney int64, baseExp int64, curType int) (*domainchar.Character, bool) {
	if s.rankRepo == nil || charID <= 0 {
		return nil, false
	}
	claimed, rankPos, bestScore, err := s.rankRepo.ClaimRankAward(ctx, gameKey, s.seasonKey(), charID)
	if err != nil || !claimed || bestScore <= 0 {
		return nil, false
	}
	mult := int64(1)
	if rankPos == 1 {
		mult = 5
	} else if rankPos <= 3 {
		mult = 3
	} else if rankPos <= 10 {
		mult = 2
	}
	c := s.grantRewards(ctx, charID, baseMoney*mult, baseExp*mult, curType, int(mult)*50)
	return c, true
}

func mapFromState(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
		return sub
	}
	sub := map[string]interface{}{}
	m[key] = sub
	return sub
}

func stringFromMap(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func intFromAny(v interface{}, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case float32:
		return int(t)
	default:
		return def
	}
}

func intFromMap(m map[string]interface{}, key string, def int) int {
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		return intFromAny(v, def)
	}
	return def
}

func boolFromMap(m map[string]interface{}, key string, def bool) bool {
	if m == nil {
		return def
	}
	if v, ok := m[key].(bool); ok {
		return v
	}
	return def
}

func intSliceFromMap(m map[string]interface{}, key string) []int {
	if m == nil {
		return nil
	}
	switch arr := m[key].(type) {
	case []int:
		out := make([]int, len(arr))
		copy(out, arr)
		return out
	case []interface{}:
		out := make([]int, len(arr))
		for i, v := range arr {
			out[i] = intFromAny(v, 0)
		}
		return out
	default:
		return nil
	}
}
