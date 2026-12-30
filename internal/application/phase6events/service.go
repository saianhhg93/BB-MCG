// Application service and shared state helpers for Phase 6C events, welfare, and stub-replacement RPCs (81 RPCs).
package phase6events

import (
	"context"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"mcgame-server/internal/application/rewards"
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
}

type EventRepo interface {
	AddEventWish(ctx context.Context, kind string, charID int64, sname, rname, words string, color int64) (int64, error)
	ListEventWishes(ctx context.Context, kind string, limit int) ([]postgres.EventWishRow, error)
	AddEventBroadcast(ctx context.Context, kind string, charID int64, charName string, ti, ii, n, q, p, cl int) (int64, error)
	ListEventBroadcasts(ctx context.Context, kind string, limit int) ([]postgres.EventBroadcastRow, error)
	IncrementWaWaLimit(ctx context.Context, itemID int) (int, error)
	ListWaWaLimits(ctx context.Context) (map[int]int, error)
}

type GameDataProvider interface {
	ListFeasts() []*models.FeastTemplate
	ListMytcSuits() []*models.MytcSuitTemplate
	ListMytcDetails() []*models.MytcDetailTemplate
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type ItemConsumer interface {
	HasPermanentEquip(ctx context.Context, charID int64, templateID int) bool
	ConsumeItemByTemplate(ctx context.Context, charID int64, templateID, qty int) bool
}

type ActivityLister interface {
	BuildStartedActList(ctx context.Context) ([]interface{}, error)
}

type RankEntry struct {
	Rank        int
	CharacterID int64
	Name        string
	GuildName   string
	Score       int64
}

type RankingProvider interface {
	ListCharacterRankings(ctx context.Context, category string, limit int) ([]RankEntry, error)
}

type DailyActivityProvider interface {
	GetState(ctx context.Context, characterID int64) (map[string]interface{}, error)
}

type ConfigProvider interface {
	ServerOpenDate() string
}

type ReturnInviterProvider interface {
	GetSocialInviterCount(ctx context.Context, charID int64) (int, error)
}

type Service struct {
	featureRepo   domainfeature.Repository
	charRepo      CharacterStore
	eventRepo     EventRepo
	gameData      GameDataProvider
	items         ItemGranter
	itemConsumer  ItemConsumer
	activityList  ActivityLister
	rankingRepo   RankingProvider
	dailyActRepo  DailyActivityProvider
	configStore   ConfigProvider
	inviterRepo   ReturnInviterProvider
	logger        *zap.Logger
	nowFn         func() time.Time
	rngMu         sync.Mutex
	rng           *rand.Rand
	memMu         sync.Mutex
	memStates     map[int64]map[string]interface{}
	grouponCounts map[int]int
}

func NewService(
	featureRepo domainfeature.Repository,
	charRepo CharacterStore,
	eventRepo EventRepo,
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
		eventRepo:   eventRepo,
		gameData:    gameData,
		items:       items,
		logger:      logger,
		nowFn:       gametime.Now,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
		memStates:     make(map[int64]map[string]interface{}),
		grouponCounts: make(map[int]int),
	}
}

func (s *Service) SetActivityLister(l ActivityLister) {
	s.activityList = l
}

func (s *Service) SetItemConsumer(c ItemConsumer) {
	s.itemConsumer = c
}

func (s *Service) SetRankingProvider(p RankingProvider) {
	s.rankingRepo = p
}

func (s *Service) SetDailyActivityProvider(p DailyActivityProvider) {
	s.dailyActRepo = p
}

func (s *Service) SetConfigProvider(p ConfigProvider) {
	s.configStore = p
}

func (s *Service) SetInviterProvider(p ReturnInviterProvider) {
	s.inviterRepo = p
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

func (s *Service) monthKey() string {
	return gametime.MonthKey(s.nowFn())
}

func (s *Service) loadState(ctx context.Context, charID int64) map[string]interface{} {
	var state map[string]interface{}
	var readErr error
	if s.featureRepo != nil && charID > 0 {
		var states []*domainfeature.CharacterFeatureState
		states, readErr = s.featureRepo.ListCharacterFeatureStates(ctx, charID)
		for _, fs := range states {
			if fs != nil && fs.FeatureKey == domainfeature.FeatureEventsPhase6C && fs.State != nil {
				state = rewards.CloneState(fs.State)
				break
			}
		}
	}
	if state == nil {
		s.memMu.Lock()
		state = s.memStates[charID]
		s.memMu.Unlock()
	}
	if readErr != nil {
		return rewards.Unread(state)
	}
	if state == nil {
		state = map[string]interface{}{}
	}
	return state
}

func (s *Service) saveState(ctx context.Context, charID int64, state map[string]interface{}) {
	if state == nil || charID <= 0 {
		return
	}
	if s.featureRepo != nil {
		err := rewards.Savable(state)
		if err == nil {
			err = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
				CharacterID: charID,
				FeatureKey:  domainfeature.FeatureEventsPhase6C,
				State:       state,
			})
		}
		if err != nil {
			s.logger.Error("event state not saved", zap.Int64("char_id", charID), zap.Error(err))
		}
		return
	}
	s.memMu.Lock()
	s.memStates[charID] = state
	s.memMu.Unlock()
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
	s.RecordGoldSpend(ctx, charID, cost)
	return c, true
}

func (s *Service) deductMoney(ctx context.Context, charID int64, cost int64) (*domainchar.Character, bool) {
	if cost <= 0 {
		return s.loadChar(ctx, charID), true
	}
	c := s.loadChar(ctx, charID)
	if c == nil {
		return nil, false
	}
	if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, cost); err != nil {
		if _, err2 := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, cost); err2 != nil {
			return c, false
		}
	}
	if err := s.charRepo.Update(ctx, c); err != nil {
		return c, false
	}
	s.RecordGoldSpend(ctx, charID, cost)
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
	if err := s.charRepo.Update(ctx, c); err != nil {
		s.logger.Error("event reward not paid", zap.Int64("char_id", charID), zap.Int64("silver", moneyBind), zap.Int64("exp", exp), zap.Int("currency", curType), zap.Int("amount", curAmt), zap.Error(err))
	}
	return c
}

func (s *Service) grantGold(ctx context.Context, charID int64, gold int64) *domainchar.Character {
	c := s.loadChar(ctx, charID)
	if c == nil || gold <= 0 {
		return c
	}
	_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyGold, gold)
	if err := s.charRepo.Update(ctx, c); err != nil {
		s.logger.Error("event gold not paid", zap.Int64("char_id", charID), zap.Int64("gold", gold), zap.Error(err))
	}
	return c
}

func (s *Service) RecordGoldSpend(ctx context.Context, charID int64, goldSpent int64) {
	if s == nil || charID <= 0 || goldSpent <= 0 {
		return
	}
	st := s.loadState(ctx, charID)
	monthKey := gametime.InICT(s.nowFn()).Format("2006-01")
	mw := mapFromState(st, "monthWelfare")
	if stringFromMap(mw, "monthKey") != monthKey {
		mw["monthKey"] = monthKey
		mw["totalCost"] = 0
	}
	mw["totalCost"] = intFromMap(mw, "totalCost", 0) + int(goldSpent)

	cons := mapFromState(st, "consume")
	today := s.todayKey()
	if stringFromMap(cons, "dayKey") != today {
		cons["dayKey"] = today
		cons["total"] = 0
	}
	cons["total"] = intFromMap(cons, "total", 0) + int(goldSpent)
	cons["stage0"] = intFromMap(cons, "stage0", 0) + int(goldSpent)
	cons["stage1"] = intFromMap(cons, "stage1", 0) + int(goldSpent)
	cons["stage2"] = intFromMap(cons, "stage2", 0) + int(goldSpent)

	if pts := int(goldSpent / 10); pts > 0 {
		mj := s.ensureMoJin(st)
		mj["interNum"] = intFromMap(mj, "interNum", 0) + pts
	}
	s.saveState(ctx, charID, st)
}

func (s *Service) GetConsumeTotals(ctx context.Context, charID int64) (int, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	cons := mapFromState(st, "consume")
	total := intFromMap(cons, "total", 0)
	now := s.nowFn().Unix()
	stages := map[string]interface{}{
		"0": map[string]interface{}{"total": intFromMap(cons, "stage0", total), "start": now - 86400, "end": now + 86400},
		"1": map[string]interface{}{"total": intFromMap(cons, "stage1", total), "start": now - 86400, "end": now + 86400},
		"2": map[string]interface{}{"total": intFromMap(cons, "stage2", total), "start": now - 86400, "end": now + 86400},
	}
	return total, stages
}

func (s *Service) grantItem(ctx context.Context, charID int64, tid, qty int) {
	if s.items != nil && charID > 0 && tid > 0 && qty > 0 {
		if err := s.items.GrantItem(ctx, charID, tid, qty); err != nil {
			s.logger.Error("event item not given", zap.Int64("char_id", charID), zap.Int("item_id", tid), zap.Int("qty", qty), zap.Error(err))
		}
	}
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
	v, _ := m[key].(string)
	return v
}

func intFromAny(v interface{}, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil {
			return n
		}
		return def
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

func itoa(v int) string {
	return strconv.Itoa(v)
}
