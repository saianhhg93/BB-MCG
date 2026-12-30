// Core application service for Phase 5 instanced modes (Trials, Nine Floor, HMT/Adv, DXD).
package instance

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/rewards"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	SafeReturnMapID = 9
	SafeReturnX     = 1200
	SafeReturnY     = 900
)

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type AwardPair struct {
	TemplateID int
	Qty        int
}

type Service struct {
	featureRepo      domainfeature.Repository
	charRepo         CharacterStore
	itemGranter      ItemGranter
	itemSvc          *appitem.Service
	stateStore       *stagerun.StateStore
	dailyActRecorder func(ctx context.Context, charID int64, taskID string, countDelta int) error
	safePointFn      func(mapID int) (int, int)
	logger           *zap.Logger
	mu               sync.RWMutex
	hmtSeats         map[int]hmtAdvSeat
	hmtPub           map[int64]hmtAdvSeat
	portraitFn       PortraitResolver
	tower            TowerRecords
	nowFn            func() time.Time
}

type hmtAdvSeat struct {
	CID      int64
	Name     string
	IconCode int64
	StartMs  int64
}

func NewService(featureRepo domainfeature.Repository, charRepo CharacterStore, itemGranter ItemGranter, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		itemGranter: itemGranter,
		stateStore:  stagerun.NewStateStore(featureRepo),
		logger:      logger,
		hmtSeats:    make(map[int]hmtAdvSeat),
		hmtPub:      make(map[int64]hmtAdvSeat),
		nowFn:       gametime.Now,
	}
}

func (s *Service) SetItemService(svc *appitem.Service) {
	s.itemSvc = svc
}

func (s *Service) SetDailyActRecorder(fn func(ctx context.Context, charID int64, taskID string, countDelta int) error) {
	s.dailyActRecorder = fn
}

func (s *Service) SetSafePointResolver(fn func(mapID int) (int, int)) {
	s.safePointFn = fn
}

func (s *Service) StateStore() *stagerun.StateStore {
	return s.stateStore
}

func (s *Service) safePoint(mapID int) (int, int) {
	if s.safePointFn != nil {
		return s.safePointFn(mapID)
	}
	return SafeReturnX, SafeReturnY
}

func (s *Service) loadFeatureMap(ctx context.Context, charID int64, featureKey string) map[string]interface{} {
	out := make(map[string]interface{})
	if s.featureRepo == nil || charID <= 0 {
		return out
	}
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return rewards.Unread(out)
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			return rewards.CloneState(st.State)
		}
	}
	return out
}

func (s *Service) saveFeatureMap(ctx context.Context, charID int64, featureKey string, state map[string]interface{}) error {
	if s.featureRepo == nil || charID <= 0 {
		return nil
	}
	if err := rewards.Savable(state); err != nil {
		return err
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state,
	})
}

func (s *Service) grantPairs(ctx context.Context, charID int64, pairs []AwardPair) error {
	gifts := make([]rewards.Gift, 0, len(pairs))
	for _, p := range pairs {
		gifts = append(gifts, rewards.Gift{TemplateID: p.TemplateID, Qty: p.Qty})
	}
	return rewards.Give(ctx, s.itemGranter, charID, gifts...)
}

func (s *Service) MoveCharacterMap(ctx context.Context, charID int64, mapID, x, y int) {
	if s.charRepo == nil || charID <= 0 {
		return
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: mapID, X: x, Y: y})
}

func deductSilverAuto(c *domainchar.Character, cost int64) bool {
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}

func readIntFromMap(m map[string]interface{}, key string, def int) int {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n)
		}
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func readBoolFromMap(m map[string]interface{}, key string) bool {
	if m == nil {
		return false
	}
	switch v := m[key].(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	}
	return false
}

func readStrMap(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
		return sub
	}
	return map[string]interface{}{}
}
