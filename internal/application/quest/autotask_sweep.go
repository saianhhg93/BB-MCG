package quest

import (
	"context"
	"strconv"
	"sync"
	"time"

	"mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	AutoTaskGoldCompleteCost = 10
	AutoTaskItemTemplateID   = 3630
	AutoTaskDefaultDuration  = int64(180000)
	AutoTaskTimeToleranceMs  = int64(3000)
	CultivationSilverCost    = int64(200000)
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

func (s *AutoTaskSweepService) StartAutoTask(ctx context.Context, charID int64, tid int) (map[string]interface{}, *character.Character, bool) {
	spec, ok := LookupAutoTaskSpecStrict(tid)
	if !ok || spec.Type != 1 || s.charRepo == nil || charID <= 0 {
		return s.BuildAutoTaskWire(ctx, charID), nil, false
	}
	unlock := s.lockChar(charID)
	defer unlock()

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return s.buildAutoTaskWireUnlocked(ctx, charID), nil, false
	}
	st := s.loadDayState(ctx, charID, char.Level)
	tidKey := strconv.Itoa(tid)
	if atInt(st, "activeId", 0) == tid {
		return s.wireFromState(st), char, false
	}
	if atBoolMap(st, "queue")[tidKey] != nil {
		return s.wireFromState(st), char, false
	}
	if atBoolMap(st, "finish")[tidKey] != nil {
		return s.wireFromState(st), char, false
	}
	if spec.SilverCost > 0 && char.MoneyBind+char.Money < spec.SilverCost {
		return s.wireFromState(st), char, false
	}

	todayNum := atInt(st, "todayNum", 2)
	useNum := atInt(st, "useNum", 0)
	if useNum >= todayNum {
		if s.itemConsumer == nil || !s.itemConsumer.ConsumeBagTemplate(ctx, charID, AutoTaskItemTemplateID, 1) {
			return s.wireFromState(st), char, false
		}
	}
	if !deductAutoSilver(char, spec.SilverCost) {
		return s.wireFromState(st), char, false
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return s.wireFromState(st), char, false
	}
	if useNum < todayNum {
		st["useNum"] = useNum + 1
	}

	activeID := atInt(st, "activeId", 0)
	if activeID <= 0 {
		st["activeId"] = tid
		st["activeSt"] = s.nowFn().UnixMilli()
	} else {
		q := atBoolMap(st, "queue")
		q[tidKey] = 1
		st["queue"] = q
	}
	s.saveState(ctx, charID, st)
	return s.wireFromState(st), char, true
}

func (s *AutoTaskSweepService) CancelAutoTask(ctx context.Context, charID int64, tid int) map[string]interface{} {
	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	if atInt(st, "activeId", 0) == tid {
		st["activeId"] = 0
		st["activeSt"] = int64(0)
		s.promoteQueue(st)
	} else {
		q := atBoolMap(st, "queue")
		delete(q, strconv.Itoa(tid))
		st["queue"] = q
	}
	s.saveState(ctx, charID, st)
	return s.wireFromState(st)
}

func (s *AutoTaskSweepService) CompleteAutoTask(ctx context.Context, charID int64, tid int) map[string]interface{} {
	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	spec, ok := LookupAutoTaskSpecStrict(tid)
	if !ok || atInt(st, "activeId", 0) != tid {
		return s.wireFromState(st)
	}
	activeSt := atInt64(st, "activeSt", 0)
	if activeSt <= 0 || s.nowFn().UnixMilli()-activeSt < spec.DurationMs-AutoTaskTimeToleranceMs {
		return s.wireFromState(st)
	}
	fin := atBoolMap(st, "finish")
	fin[strconv.Itoa(tid)] = 1
	st["finish"] = fin
	st["activeId"] = 0
	st["activeSt"] = int64(0)
	s.promoteQueue(st)
	s.saveState(ctx, charID, st)
	return s.wireFromState(st)
}

func (s *AutoTaskSweepService) CompleteByGold(ctx context.Context, charID int64, tid int, preview bool) (int, map[string]interface{}, *character.Character, bool) {
	if s.charRepo == nil || charID <= 0 {
		return 0, s.BuildAutoTaskWire(ctx, charID), nil, false
	}
	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	if atInt(st, "activeId", 0) != tid {
		return 0, s.wireFromState(st), nil, false
	}
	if preview {
		return AutoTaskGoldCompleteCost, nil, nil, true
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 0, s.wireFromState(st), nil, false
	}
	if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, AutoTaskGoldCompleteCost); err != nil {
		return 0, s.wireFromState(st), char, false
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return 0, s.wireFromState(st), char, false
	}
	fin := atBoolMap(st, "finish")
	fin[strconv.Itoa(tid)] = 1
	st["finish"] = fin
	st["activeId"] = 0
	st["activeSt"] = int64(0)
	s.promoteQueue(st)
	s.saveState(ctx, charID, st)
	return AutoTaskGoldCompleteCost, s.wireFromState(st), char, true
}

func (s *AutoTaskSweepService) GetAutoTaskAward(ctx context.Context, charID int64, tid int) (map[string]interface{}, *character.Character, bool) {
	unlock := s.lockChar(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID, 120)
	fin := atBoolMap(st, "finish")
	key := strconv.Itoa(tid)
	if fin[key] == nil {
		return s.wireFromState(st), nil, false
	}
	spec, ok := LookupAutoTaskSpecStrict(tid)
	if !ok {
		delete(fin, key)
		st["finish"] = fin
		s.saveState(ctx, charID, st)
		return s.wireFromState(st), nil, false
	}
	delete(fin, key)
	st["finish"] = fin
	s.saveState(ctx, charID, st)
	var char *character.Character
	if s.charRepo != nil && charID > 0 {
		if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil {
			c.GainExperience(spec.ExpReward)
			_, _ = c.AddBasicCurrency(character.BasicCurrencyMoneyBind, spec.MoneyReward)
			_ = s.charRepo.Update(ctx, c)
			char = c
		}
	}
	return s.wireFromState(st), char, true
}

func (s *AutoTaskSweepService) BuildAutoTaskWire(ctx context.Context, charID int64) map[string]interface{} {
	unlock := s.lockChar(charID)
	defer unlock()
	return s.buildAutoTaskWireUnlocked(ctx, charID)
}

func (s *AutoTaskSweepService) buildAutoTaskWireUnlocked(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID, 120)
	return s.wireFromState(st)
}

func (s *AutoTaskSweepService) wireFromState(st map[string]interface{}) map[string]interface{} {
	activeID := atInt(st, "activeId", 0)
	activeSt := atInt64(st, "activeSt", 0)
	var activeObj interface{}
	if activeID > 0 {
		activeObj = map[string]interface{}{"id": activeID, "st": float64(activeSt)}
	}
	return map[string]interface{}{
		"todayNum": atInt(st, "todayNum", 2),
		"useNum":   atInt(st, "useNum", 0),
		"ct":       float64(s.nowFn().UnixMilli()),
		"data": map[string]interface{}{
			"data":   activeObj,
			"queue":  atBoolMap(st, "queue"),
			"finish": atBoolMap(st, "finish"),
		},
	}
}

func (s *AutoTaskSweepService) promoteQueue(st map[string]interface{}) {
	q := atBoolMap(st, "queue")
	for k := range q {
		if nextID, err := strconv.Atoi(k); err == nil && nextID > 0 {
			delete(q, k)
			st["activeId"] = nextID
			st["activeSt"] = s.nowFn().UnixMilli()
			st["queue"] = q
			return
		}
	}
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

func atBoolMap(m map[string]interface{}, key string) map[string]interface{} {
	if m != nil {
		if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
			return sub
		}
	}
	return map[string]interface{}{}
}
