// Endless Corridor (Hành Lang Vô Tận, floors 1..8, maps 79..86) state, victory hook, and rewards.
package stagerun

import (
	"context"
	"errors"
	"fmt"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type CorridorService struct {
	store   *StateStore
	itemSvc *appitem.Service
	logger  *zap.Logger
	nowFn   func() time.Time
}

type CorridorDailyResult struct {
	BagID   int
	Changes appitem.LedgerChanges
	Flush   *FlushResult
	Notice  string
}

func NewCorridorService(store *StateStore, itemSvc *appitem.Service) *CorridorService {
	return &CorridorService{
		store:   store,
		itemSvc: itemSvc,
		logger:  zap.NewNop(),
		nowFn:   gametime.Now,
	}
}

func (s *CorridorService) SetLogger(l *zap.Logger) {
	if l != nil {
		s.logger = l
	}
}

func (s *CorridorService) SetNowFunc(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *CorridorService) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return gametime.Now()
}

func (s *CorridorService) GetProgress(ctx context.Context, charID int64) (int, error) {
	st, err := s.store.Load(ctx, charID, domainfeature.FeatureCorridor)
	if err != nil {
		return 0, err
	}
	return clampCorridorTop(ReadInt(st, "top", 0)), nil
}

func (s *CorridorService) GroupAccessibleFloor(ctx context.Context, memberIDs []int64) (int, int, error) {
	if len(memberIDs) == 0 {
		return 0, 1, nil
	}
	minTop := CorridorMaxFloor
	for _, cid := range memberIDs {
		top, err := s.GetProgress(ctx, cid)
		if err != nil {
			return 0, 0, err
		}
		if top < minTop {
			minTop = top
		}
	}
	accessible := minTop + 1
	if accessible > CorridorMaxFloor {
		accessible = CorridorMaxFloor
	}
	return minTop, accessible, nil
}

func (s *CorridorService) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if !ev.Won || ev.StageKey != StageCorridor {
		return
	}
	floor := ev.StageFloor
	if floor < 1 || floor > CorridorMaxFloor {
		return
	}
	for _, charID := range ev.PlayerIDs {
		if charID <= 0 {
			continue
		}
		_, err := s.store.UpdateWithRetry(ctx, charID, domainfeature.FeatureCorridor, func(st map[string]interface{}) (bool, error) {
			curTop := clampCorridorTop(ReadInt(st, "top", 0))
			if floor <= curTop {
				return false, nil
			}
			st["top"] = floor
			boxID := CorridorFirstBox + floor
			QueuePending(st, fmt.Sprintf("corridor_first_%d", floor), []RewardGrant{{TemplateID: boxID, Qty: 1}})
			return true, nil
		})
		if err != nil && s.logger != nil {
			s.logger.Error("stage battle end save failed after retry",
				zap.Int64("char_id", charID),
				zap.String("stage", StageCorridor),
				zap.Int("floor", floor),
				zap.String("battle_id", ev.BattleID),
				zap.Error(err))
		}
	}
}

func (s *CorridorService) FlushPending(ctx context.Context, charID int64) (*FlushResult, error) {
	return FlushPending(ctx, s.store, s.itemSvc, charID, domainfeature.FeatureCorridor)
}

func (s *CorridorService) ClaimDailyReward(ctx context.Context, charID int64) (*CorridorDailyResult, error) {
	out := &CorridorDailyResult{}
	flush, err := s.FlushPending(ctx, charID)
	out.Flush = flush
	if err != nil {
		return out, err
	}

	today := gametime.DayKey(s.now())
	err = s.store.WithLock(charID, func() error {
		st, loadErr := s.store.Load(ctx, charID, domainfeature.FeatureCorridor)
		if loadErr != nil {
			return loadErr
		}
		top := clampCorridorTop(ReadInt(st, "top", 0))
		if top < 1 {
			out.Notice = "Bạn chưa vượt tầng nào trong Hành Lang Vô Tận."
			return nil
		}
		if ReadString(st, "day") == today {
			out.Notice = "Hôm nay bạn đã nhận thưởng hằng ngày."
			return nil
		}
		bagID := CorridorDailyBoxLow
		if top >= 5 {
			bagID = CorridorDailyBoxHigh
		}
		changes, grantErr := GrantAtomic(ctx, s.itemSvc, charID, []RewardGrant{{TemplateID: bagID, Qty: 1}}, func() error {
			st["day"] = today
			return s.store.Save(ctx, charID, domainfeature.FeatureCorridor, st)
		})
		if grantErr != nil {
			if errors.Is(grantErr, pkgerrors.ErrInventoryFull) {
				out.Notice = "Túi đồ đã đầy, không thể nhận túi thưởng hằng ngày."
				return nil
			}
			return grantErr
		}
		out.BagID = bagID
		out.Changes = changes
		out.Notice = fmt.Sprintf("Đã nhận thưởng hằng ngày Hành Lang Vô Tận (Tầng %d).", top)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func clampCorridorTop(top int) int {
	if top < 0 {
		return 0
	}
	if top > CorridorMaxFloor {
		return CorridorMaxFloor
	}
	return top
}
