package quest

import (
	"context"
	"sync"
	"time"

	"mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	AutoTaskItemTemplateID  = 3630
	AutoTaskDefaultDuration = int64(180000)
	AutoTaskTimeToleranceMs = int64(3000)
	CultivationSilverCost   = int64(200000)
)

type AutoTaskSpec struct {
	ID          int
	Name        string
	Type        int
	BattleCount int
	DurationMs  int64
	SilverCost  int64
	GoldCost    int64
	ExpReward   int64
	MoneyReward int64
}

type AutoTaskSweepService struct {
	featureRepo  domainfeature.Repository
	charRepo     character.Repository
	itemConsumer AutoTaskItemConsumer
	nowFn        func() time.Time
	charLocks    sync.Map
}

type AutoTaskItemConsumer interface {
	ConsumeBagTemplate(ctx context.Context, charID int64, templateID, qty int) bool
}

func NewAutoTaskSweepService(featureRepo domainfeature.Repository, charRepo character.Repository, itemConsumer AutoTaskItemConsumer) *AutoTaskSweepService {
	return &AutoTaskSweepService{
		featureRepo:  featureRepo,
		charRepo:     charRepo,
		itemConsumer: itemConsumer,
		nowFn:        gametime.Now,
	}
}

func (s *AutoTaskSweepService) lockChar(charID int64) func() {
	v, _ := s.charLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *AutoTaskSweepService) loadDayState(ctx context.Context, charID int64, level int) map[string]interface{} {
	today := gametime.DayKey(s.nowFn())
	quota := 1
	if level >= 120 {
		quota = 2
	}
	out := map[string]interface{}{
		"day":            today,
		"todayNum":       quota,
		"useNum":         0,
		"queue":          map[string]interface{}{},
		"finish":         map[string]interface{}{},
		"sweepDate":      today,
		"sweepUsedToday": 0,
	}
	if s.featureRepo == nil || charID <= 0 {
		return out
	}
	if list, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID); err == nil {
		for _, st := range list {
			if st != nil && st.FeatureKey == domainfeature.FeatureAutoTask {
				savedDay, _ := st.State["day"].(string)
				for k, v := range st.State {
					if savedDay != today && (k == "useNum" || k == "todayNum") {
						continue
					}
					out[k] = v
				}
				if savedSweepDay, _ := st.State["sweepDate"].(string); savedSweepDay != today {
					out["sweepDate"] = today
					out["sweepUsedToday"] = 0
				}
				out["day"] = today
				break
			}
		}
	}
	return out
}

func (s *AutoTaskSweepService) saveState(ctx context.Context, charID int64, st map[string]interface{}) {
	if s.featureRepo == nil || charID <= 0 {
		return
	}
	_ = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureAutoTask,
		State:       st,
	})
}

func deductAutoSilver(c *character.Character, cost int64) bool {
	if cost <= 0 {
		return true
	}
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(character.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(character.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}

func atInt(m map[string]interface{}, key string, def int) int {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	return def
}

func atInt64(m map[string]interface{}, key string, def int64) int64 {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	}
	return def
}
