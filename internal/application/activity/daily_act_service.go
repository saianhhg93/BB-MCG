// Open-sourced by BaoLT

// DailyActService manages per-character daily activity state: diary task counters,
// vitality (activity) points, online-time tracking, and the one-per-day award claim.
// It implements events.LoginListener so the event bus fires OnLogin on first login of day.
package activity

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	domaindailyact "mcgame-server/internal/domain/dailyact"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type DailyActItemGranter interface {
	AddItemWithBind(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, stackCount int, isBound bool) (*domainitem.Item, error)
}

type DailyActBroadcaster interface {
	BroadcastToCharacter(characterID int64, method string, payload interface{}) error
}

type DailyActService struct {
	repo          domaindailyact.Repository
	awardRepo     domaindailyact.AwardRepository
	itemGranter   DailyActItemGranter
	broadcaster   DailyActBroadcaster
	gameData      *gamedata.Manager
	logger        *zap.Logger
	sessionMu     sync.Mutex
	sessionStarts map[int64]time.Time
	nowFn         func() time.Time

	awardsMu sync.RWMutex
	awards   []*domaindailyact.AwardTier
}

func NewDailyActService(
	repo domaindailyact.Repository,
	awardRepo domaindailyact.AwardRepository,
	itemGranter DailyActItemGranter,
	gameData *gamedata.Manager,
	logger *zap.Logger,
) *DailyActService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &DailyActService{
		repo:          repo,
		awardRepo:     awardRepo,
		itemGranter:   itemGranter,
		gameData:      gameData,
		logger:        logger,
		sessionStarts: make(map[int64]time.Time),
		nowFn:         gametime.Now,
	}
}

func (s *DailyActService) SetBroadcaster(b DailyActBroadcaster) {
	s.broadcaster = b
}

func (s *DailyActService) currentNow() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return gametime.Now()
}

func (s *DailyActService) today() time.Time {
	return gametime.StartOfDay(s.currentNow())
}

func (s *DailyActService) GetState(ctx context.Context, characterID int64) (map[string]interface{}, error) {
	rec, err := s.repo.Get(ctx, characterID, s.today())
	if err != nil {
		return nil, err
	}

	out := make(map[string]interface{}, len(rec.TaskCounts)+2)
	for taskID, count := range rec.TaskCounts {
		if _, err := strconv.Atoi(taskID); err != nil {
			continue
		}
		out[taskID] = int64(count)
	}
	out["act"] = int64(rec.VitalityPoints)
	out["ad"] = rec.AwardClaimed
	return out, nil
}

func (s *DailyActService) AddActivityPoints(ctx context.Context, charID int64, points int) (int, error) {
	if s == nil || s.repo == nil || charID <= 0 || points <= 0 {
		return 0, fmt.Errorf("invalid daily act points %d", points)
	}
	day := s.today()
	newCount, vitality, _, err := s.repo.IncrementTask(ctx, charID, day, "item", 1, points)
	if err != nil {
		return 0, err
	}
	s.broadcastUpdate(charID, "item", newCount, vitality, points)
	return vitality, nil
}

func (s *DailyActService) SpendVitality(ctx context.Context, charID int64, amount int) (bool, int, time.Time, error) {
	if s == nil || s.repo == nil || charID <= 0 || amount <= 0 {
		return false, 0, time.Time{}, fmt.Errorf("invalid spend amount %d", amount)
	}
	day := s.today()
	ok, remaining, err := s.repo.SpendActivity(ctx, charID, day, amount)
	if err != nil {
		return false, 0, day, err
	}
	return ok, remaining, day, nil
}

func (s *DailyActService) RefundVitality(ctx context.Context, charID int64, day time.Time, amount int) error {
	if s == nil || s.repo == nil || charID <= 0 || amount <= 0 {
		return nil
	}
	_, err := s.repo.RefundActivity(ctx, charID, day, amount)
	return err
}

func (s *DailyActService) GetTodayOnlineSeconds(ctx context.Context, characterID int64) (int64, error) {
	now := s.currentNow()
	dayStart := gametime.StartOfDay(now)
	rec, err := s.repo.Get(ctx, characterID, dayStart)
	if err != nil {
		return 0, err
	}

	var liveSeconds int64
	s.sessionMu.Lock()
	if started, ok := s.sessionStarts[characterID]; ok {
		effectiveStart := started
		if effectiveStart.Before(dayStart) {
			effectiveStart = dayStart
		}
		if secs := int64(now.Sub(effectiveStart).Seconds()); secs > 0 {
			liveSeconds = secs
		}
	}
	s.sessionMu.Unlock()

	total := int64(rec.OnlineSecondsOffline) + liveSeconds
	targetTicks := int(total / 1800)
	if targetTicks > 12 {
		targetTicks = 12
	}
	if delta := targetTicks - rec.TaskCounts["33"]; delta > 0 {
		_ = s.RecordTask(ctx, characterID, "33", delta)
	}
	return total, nil
}

func (s *DailyActService) OnLogin(ctx context.Context, charID int64) error {
	now := s.currentNow()
	day := gametime.StartOfDay(now)

	_ = s.flushSession(ctx, charID, now, true)

	firstToday, _, err := s.repo.TouchLogin(ctx, charID, day, now)
	if err != nil {
		return fmt.Errorf("daily_act touch_login: %w", err)
	}
	if !firstToday {
		return nil
	}

	const dailyLoginTaskID = "29"
	return s.RecordTask(ctx, charID, dailyLoginTaskID, 1)
}

func (s *DailyActService) lookupDiaryTemplate(taskID string) *models.DiaryTemplate {
	if s.gameData == nil {
		return nil
	}
	id, err := strconv.ParseInt(taskID, 10, 64)
	if err != nil {
		return nil
	}
	return s.gameData.GetDiary(int(id))
}

func (s *DailyActService) broadcastUpdate(charID int64, taskID string, newCount, vitality, delta int) {
	if s.broadcaster == nil {
		return
	}
	payload := map[string]interface{}{
		"id":  taskID,
		"val": int64(newCount),
		"act": int64(vitality),
		"num": int64(delta),
	}
	if err := s.broadcaster.BroadcastToCharacter(charID, "updateDiaryData", payload); err != nil {
		s.logger.Warn("daily_act updateDiaryData broadcast failed",
			zap.Int64("character_id", charID),
			zap.String("task_id", taskID),
			zap.Error(err))
	}
}

func (s *DailyActService) ClaimAward(ctx context.Context, characterID int64, tier int16) (bool, error) {
	if !domaindailyact.ValidTier(tier) {
		return false, fmt.Errorf("invalid tier %d", tier)
	}

	tiers, err := s.loadAwards(ctx)
	if err != nil {
		return false, err
	}

	var match *domaindailyact.AwardTier
	for _, t := range tiers {
		if t.Tier == tier {
			match = t
			break
		}
	}
	if match == nil {
		return false, fmt.Errorf("tier %d not configured", tier)
	}

	day := s.today()
	success, vitality, err := s.repo.ClaimAward(ctx, characterID, day, tier)
	if err != nil {
		return false, err
	}
	if !success {
		s.logger.Info("daily_act claim rejected",
			zap.Int64("character_id", characterID),
			zap.Int16("tier", tier),
			zap.Int("vitality", vitality))
		return false, nil
	}

	if s.itemGranter != nil {
		if _, grantErr := s.itemGranter.AddItemWithBind(ctx, characterID, int(match.ItemID), domainitem.ItemTypeConsumable, match.Quantity, match.Bound); grantErr != nil {
			reverted, revertErr := s.repo.RevertAward(ctx, characterID, day, tier)
			if revertErr != nil {
				s.logger.Error("daily_act award revert failed - manual fix required",
					zap.Int64("character_id", characterID),
					zap.Int16("tier", tier),
					zap.Int64("item_id", match.ItemID),
					zap.Int("quantity", match.Quantity),
					zap.NamedError("grant_error", grantErr),
					zap.NamedError("revert_error", revertErr))
			} else {
				s.logger.Error("daily_act award rolled back after item grant failure",
					zap.Int64("character_id", characterID),
					zap.Int16("tier", tier),
					zap.Int64("item_id", match.ItemID),
					zap.Bool("reverted", reverted),
					zap.NamedError("grant_error", grantErr))
			}
			return false, nil
		}
	}

	s.logger.Info("daily_act award claimed",
		zap.Int64("character_id", characterID),
		zap.Int16("tier", tier),
		zap.Int("vitality", vitality),
		zap.Int64("item_id", match.ItemID),
		zap.Int("quantity", match.Quantity))

	return true, nil
}

func (s *DailyActService) loadAwards(ctx context.Context) ([]*domaindailyact.AwardTier, error) {
	s.awardsMu.RLock()
	cached := s.awards
	s.awardsMu.RUnlock()
	if cached != nil {
		return cached, nil
	}

	s.awardsMu.Lock()
	defer s.awardsMu.Unlock()
	if s.awards != nil {
		return s.awards, nil
	}

	tiers, err := s.awardRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list daily_act award tiers: %w", err)
	}
	s.awards = tiers
	return tiers, nil
}
