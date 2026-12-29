// Core service for multi-dungeon auto completion: persistence, wire state, natural completion, and gold finish.
package autodungeon

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type DungeonStore interface {
	ReserveAutoDungeon(ctx context.Context, charID int64, dungeon, day string) (bool, error)
	ReleaseAutoDungeon(ctx context.Context, charID int64, dungeon, day string) (bool, error)
	HasClearedDungeon(ctx context.Context, charID int64, dungeon string, minDifficulty int) (bool, error)
}

type RunChecker interface {
	ActiveRunForChar(charID int64) (*dungeonrun.Run, bool)
	RewardedToday(ctx context.Context, spec dungeonrun.DungeonSpec, charIDs []int64) ([]int64, error)
}

type ItemTemplates interface {
	GetItem(id int) *models.ItemTemplateTemplate
}

type GoldCompleteResult struct {
	OK       bool
	Message  string
	GoldCost int
	Char     *domainchar.Character
	Wire     map[string]interface{}
}

type Service struct {
	featureRepo   domainfeature.Repository
	charRepo      domainchar.Repository
	store         DungeonStore
	runs          RunChecker
	itemSvc       *appitem.Service
	itemTemplates ItemTemplates
	logger        *zap.Logger
	nowFn         func() time.Time
	rollFn        func() float64
	charLocks     sync.Map
}

func NewService(
	featureRepo domainfeature.Repository,
	charRepo domainchar.Repository,
	store DungeonStore,
	runs RunChecker,
	itemSvc *appitem.Service,
	itemTemplates ItemTemplates,
	logger *zap.Logger,
) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo:   featureRepo,
		charRepo:      charRepo,
		store:         store,
		runs:          runs,
		itemSvc:       itemSvc,
		itemTemplates: itemTemplates,
		logger:        logger,
		nowFn:         gametime.Now,
		rollFn:        rand.Float64,
	}
}

func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *Service) SetRollFunc(fn func() float64) {
	if fn != nil {
		s.rollFn = fn
	}
}

func (s *Service) lockChar(charID int64) func() {
	v, _ := s.charLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) lockItemChar(charID int64) func() {
	if s.itemSvc == nil {
		return func() {}
	}
	return s.itemSvc.LockCharacter(charID)
}

func (s *Service) refundCurrencyDelta(ctx context.Context, charID, moneyBind, money, gold int64) error {
	if s.charRepo == nil || (moneyBind == 0 && money == 0 && gold == 0) {
		return nil
	}
	cur, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || cur == nil {
		return err
	}
	updated := cur.Clone()
	if moneyBind > 0 {
		_, _ = updated.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, moneyBind)
	}
	if money > 0 {
		_, _ = updated.AddBasicCurrency(domainchar.BasicCurrencyMoney, money)
	}
	if gold > 0 {
		_, _ = updated.AddBasicCurrency(domainchar.BasicCurrencyGold, gold)
	}
	return s.charRepo.Update(ctx, updated)
}

func (s *Service) loadState(ctx context.Context, charID int64, now time.Time) (*State, bool, error) {
	if s.featureRepo == nil || charID <= 0 {
		return &State{Day: gametime.DayKey(now)}, false, nil
	}
	list, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	for _, st := range list {
		if st != nil && st.FeatureKey == domainfeature.FeatureAutoDungeon {
			return unmarshalState(st.State, now), true, nil
		}
	}
	return &State{Day: gametime.DayKey(now)}, false, nil
}

func (s *Service) saveState(ctx context.Context, charID int64, st *State) error {
	if s.featureRepo == nil || charID <= 0 {
		return nil
	}
	raw, err := marshalState(st)
	if err != nil {
		return err
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureAutoDungeon,
		State:       raw,
	})
}

func (s *Service) charLevel(ctx context.Context, charID int64) int {
	if s.charRepo == nil || charID <= 0 {
		return 0
	}
	ch, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || ch == nil {
		return 0
	}
	return ch.Level
}

func (s *Service) BuildWire(ctx context.Context, charID int64) map[string]interface{} {
	unlock := s.lockChar(charID)
	defer unlock()
	now := s.nowFn()
	level := s.charLevel(ctx, charID)
	st, loaded, err := s.loadState(ctx, charID, now)
	if err != nil {
		s.logger.Error("autodungeon loadState failed", zap.Int64("char_id", charID), zap.Error(err))
		return wireFromState(&State{Day: gametime.DayKey(now)}, level, now)
	}
	if advanceState(st, now) && loaded {
		if saveErr := s.saveState(ctx, charID, st); saveErr != nil {
			s.logger.Error("autodungeon advance saveState failed", zap.Int64("char_id", charID), zap.Error(saveErr))
		}
	}
	return wireFromState(st, level, now)
}

func (s *Service) Complete(ctx context.Context, charID int64, tid int) map[string]interface{} {
	unlock := s.lockChar(charID)
	defer unlock()
	now := s.nowFn()
	level := s.charLevel(ctx, charID)
	st, loaded, err := s.loadState(ctx, charID, now)
	if err != nil {
		s.logger.Error("autodungeon complete loadState failed", zap.Int64("char_id", charID), zap.Error(err))
		return wireFromState(&State{Day: gametime.DayKey(now)}, level, now)
	}
	changed := advanceState(st, now)
	if st.Active != nil && st.Active.TID == tid {
		if entry, _, ok := Lookup(tid); ok {
			nowMs := now.UnixMilli()
			if st.Active.StartMs > 0 && nowMs-st.Active.StartMs >= entry.TotalDurationMs()-TimeToleranceMs {
				st.Finished = append(st.Finished, cloneTaskItem(*st.Active))
				st.Active = nil
				promoteQueueAt(st, nowMs)
				changed = true
			}
		}
	}
	if changed && (loaded || st.Active != nil || len(st.Queue) > 0 || len(st.Finished) > 0) {
		if saveErr := s.saveState(ctx, charID, st); saveErr != nil {
			s.logger.Error("autodungeon complete saveState failed", zap.Int64("char_id", charID), zap.Error(saveErr))
		}
	}
	return wireFromState(st, level, now)
}

func (s *Service) CompleteByGold(ctx context.Context, charID int64, tid int, preview bool) GoldCompleteResult {
	unlock := s.lockChar(charID)
	defer unlock()
	now := s.nowFn()
	level := s.charLevel(ctx, charID)
	st, loaded, err := s.loadState(ctx, charID, now)
	if err != nil {
		return GoldCompleteResult{Message: "Không thể đọc trạng thái tự động hoàn thành."}
	}
	prevSt := cloneState(st)
	advanced := advanceState(st, now)
	if advanced && loaded {
		if saveErr := s.saveState(ctx, charID, st); saveErr != nil {
			s.logger.Error("autodungeon completeByGold advance saveState failed", zap.Int64("char_id", charID), zap.Error(saveErr))
			return GoldCompleteResult{Message: "Không thể cập nhật trạng thái tự động hoàn thành."}
		}
		prevSt = cloneState(st)
	}

	entry, msg, ok := Lookup(tid)
	if !ok {
		return GoldCompleteResult{Message: msg, Wire: wireFromState(st, level, now)}
	}

	isActive := st.Active != nil && st.Active.TID == tid
	queueIdx := -1
	if !isActive {
		for i, item := range st.Queue {
			if item.TID == tid {
				queueIdx = i
				break
			}
		}
	}
	if !isActive && queueIdx < 0 {
		for _, item := range st.Finished {
			if item.TID == tid {
				return GoldCompleteResult{Message: "Phụ bản này đã hoàn thành.", Wire: wireFromState(st, level, now)}
			}
		}
		return GoldCompleteResult{Message: "Phụ bản này không nằm trong danh sách tự động.", Wire: wireFromState(st, level, now)}
	}

	goldCost := entry.GoldCost
	if isActive {
		elapsedMs := now.UnixMilli() - st.Active.StartMs
		goldCost = CalcRemainingGold(entry.GoldCost, entry.TotalDurationMs(), elapsedMs)
	}
	if preview {
		return GoldCompleteResult{OK: true, GoldCost: goldCost, Wire: wireFromState(st, level, now)}
	}
	if s.charRepo == nil || charID <= 0 {
		return GoldCompleteResult{Message: "Không thể truy cập dữ liệu nhân vật.", Wire: wireFromState(st, level, now)}
	}
	unlockItems := s.lockItemChar(charID)
	defer unlockItems()
	ch, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || ch == nil {
		return GoldCompleteResult{Message: "Không thể đọc thông tin nhân vật.", Wire: wireFromState(st, level, now)}
	}
	if ch.Gold < int64(goldCost) {
		return GoldCompleteResult{Message: "Vàng không đủ để hoàn thành nhanh.", Wire: wireFromState(st, ch.Level, now)}
	}
	chCopy := ch.Clone()
	if _, err := chCopy.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(goldCost)); err != nil {
		return GoldCompleteResult{Message: "Vàng không đủ để hoàn thành nhanh.", Wire: wireFromState(st, ch.Level, now)}
	}
	if err := s.charRepo.Update(ctx, chCopy); err != nil {
		return GoldCompleteResult{Message: "Không thể trừ vàng, vui lòng thử lại.", Wire: wireFromState(st, ch.Level, now)}
	}

	if isActive {
		st.Finished = append(st.Finished, cloneTaskItem(*st.Active))
		st.Active = nil
		promoteQueueAt(st, now.UnixMilli())
	} else {
		done := cloneTaskItem(st.Queue[queueIdx])
		st.Queue = append(st.Queue[:queueIdx], st.Queue[queueIdx+1:]...)
		st.Finished = append(st.Finished, done)
	}

	if err := s.saveState(ctx, charID, st); err != nil {
		if rErr := s.refundCurrencyDelta(ctx, charID, 0, 0, int64(goldCost)); rErr != nil {
			s.logger.Error("autodungeon completeByGold gold rollback failed", zap.Int64("char_id", charID), zap.Int("gold", goldCost), zap.Error(rErr))
		}
		return GoldCompleteResult{Message: "Không thể lưu trạng thái, đã hoàn vàng.", Wire: wireFromState(prevSt, ch.Level, now)}
	}
	return GoldCompleteResult{
		OK:       true,
		GoldCost: goldCost,
		Char:     chCopy,
		Wire:     wireFromState(st, chCopy.Level, now),
	}
}
