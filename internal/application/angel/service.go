// Angel Blessing (Thiên Sứ Hạ Phàm) in-memory offer state, encounter rolling, and daily-limit coordination.
package angel

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var (
	ErrNoOffer       = errors.New("Lời mời của Thiên Sứ Eva đã hết hạn hoặc không tồn tại.")
	ErrOfferMismatch = errors.New("Lời mời này đã cũ, hãy nhận lời mời mới nhất của Thiên Sứ Eva.")
	ErrAlreadyActive = errors.New("Bạn đang có một nhiệm vụ Thiên Sứ Hạ Phàm rồi.")
	ErrDailyLimit    = errors.New("Hôm nay bạn đã nhận đủ 3 nhiệm vụ Thiên Sứ Hạ Phàm.")
)

type DailyUseLimiter interface {
	ConsumeDailyUse(ctx context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error)
	RefundDailyUse(ctx context.Context, charID int64, itemID int, day time.Time, amount int) error
}

type DailyUseReader interface {
	GetDailyUse(ctx context.Context, charID int64, itemID int, day time.Time) (int, error)
}

type ActiveQuestChecker interface {
	FindActiveByCharacter(ctx context.Context, charID int64) ([]*domainquest.QuestProgress, error)
}

type Offer struct {
	CharID    int64
	QuestID   int
	ExpiresAt time.Time
}

type AcceptClaim struct {
	Offer    Offer
	Day      time.Time
	Consumed bool
}

type dailyUsageEntry struct {
	dayKey string
	used   int
}

type Deps struct {
	Data   QuestCatalog
	Quests ActiveQuestChecker
	Daily  DailyUseLimiter
	NowFn  func() time.Time
	Roll   func(int) int
	Logger *zap.Logger
}

type Service struct {
	data   QuestCatalog
	quests ActiveQuestChecker
	daily  DailyUseLimiter
	pool   *Pool
	nowFn  func() time.Time
	rollFn func(int) int
	logger *zap.Logger

	mu            sync.Mutex
	encounterRate int
	offers        map[int64]Offer
	pendingPopup  map[int64]int
	usedByChar    map[int64]dailyUsageEntry
}

func NewService(deps Deps) *Service {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.NowFn == nil {
		deps.NowFn = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = rand.Intn
	}
	return &Service{
		data:          deps.Data,
		quests:        deps.Quests,
		daily:         deps.Daily,
		pool:          NewPool(deps.Data),
		nowFn:         deps.NowFn,
		rollFn:        deps.Roll,
		logger:        deps.Logger,
		encounterRate: EncounterRatePct,
		offers:        make(map[int64]Offer),
		pendingPopup:  make(map[int64]int),
		usedByChar:    make(map[int64]dailyUsageEntry),
	}
}

func (s *Service) now() time.Time {
	return gametime.InICT(s.nowFn())
}

func (s *Service) roll(n int) int {
	if n <= 1 {
		return 0
	}
	v := s.rollFn(n)
	if v < 0 {
		return 0
	}
	if v >= n {
		return n - 1
	}
	return v
}

func (s *Service) SetEncounterRate(rate int) {
	if rate < 0 {
		rate = 0
	} else if rate > EncounterRateDenom {
		rate = EncounterRateDenom
	}
	s.mu.Lock()
	s.encounterRate = rate
	s.mu.Unlock()
}

func (s *Service) SetTestRate(raw string) error {
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 || v > EncounterRateDenom {
		return fmt.Errorf("ANGEL_TEST_RATE must be an integer between 1 and %d, got %q", EncounterRateDenom, raw)
	}
	s.SetEncounterRate(v)
	return nil
}

func (s *Service) HasActiveAngelQuest(ctx context.Context, charID int64) (bool, error) {
	if s.quests == nil || s.data == nil {
		return false, nil
	}
	active, err := s.quests.FindActiveByCharacter(ctx, charID)
	if err != nil {
		return false, err
	}
	for _, qp := range active {
		if qp == nil || qp.Status != domainquest.QuestStatusActive {
			continue
		}
		if tpl := s.data.GetQuest(qp.QuestID); tpl != nil && int(tpl.Type) == predef.QuestTypeAngel {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) isDailyExhausted(ctx context.Context, charID int64, now time.Time) bool {
	if s.daily != nil {
		if reader, ok := s.daily.(DailyUseReader); ok {
			used, err := reader.GetDailyUse(ctx, charID, DailyCounterKey, gametime.StartOfDay(now))
			if err != nil {
				s.logger.Warn("Failed to read angel daily use count", zap.Int64("char_id", charID), zap.Error(err))
				return false
			}
			return used >= DailyLimit
		}
	}
	dayKey := gametime.DayKey(now)
	s.mu.Lock()
	entry := s.usedByChar[charID]
	s.mu.Unlock()
	return entry.dayKey == dayKey && entry.used >= DailyLimit
}

func (s *Service) OnWildBattleVictory(ctx context.Context, charIDs []int64, levels []int) {
	now := s.now()
	for i, charID := range charIDs {
		level := 0
		if i < len(levels) {
			level = levels[i]
		}
		if charID <= 0 || level < MinLevel {
			continue
		}
		hasActive, err := s.HasActiveAngelQuest(ctx, charID)
		if err != nil || hasActive {
			continue
		}
		if s.isDailyExhausted(ctx, charID, now) {
			continue
		}
		s.rollOne(charID, level, now)
	}
}

func (s *Service) rollOne(charID int64, level int, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.offers[charID]; ok {
		if now.Before(existing.ExpiresAt) {
			s.pendingPopup[charID] = existing.QuestID
			return
		}
		delete(s.offers, charID)
		delete(s.pendingPopup, charID)
	}

	rate := s.encounterRate
	if rate <= 0 {
		return
	}
	if rate < EncounterRateDenom && s.roll(EncounterRateDenom) >= rate {
		return
	}

	qid, ok := s.pool.PickQuest(level, s.roll)
	if !ok {
		return
	}
	s.offers[charID] = Offer{
		CharID:    charID,
		QuestID:   qid,
		ExpiresAt: now.Add(OfferTTL),
	}
	s.pendingPopup[charID] = qid
}

func (s *Service) TakePendingOffer(ctx context.Context, charID int64) (Offer, bool) {
	hasActive, err := s.HasActiveAngelQuest(ctx, charID)
	if err != nil || hasActive {
		s.mu.Lock()
		delete(s.pendingPopup, charID)
		s.mu.Unlock()
		return Offer{}, false
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()

	qid, ok := s.pendingPopup[charID]
	if !ok {
		return Offer{}, false
	}
	delete(s.pendingPopup, charID)

	offer, exists := s.offers[charID]
	if !exists || offer.QuestID != qid {
		return Offer{}, false
	}
	if !now.Before(offer.ExpiresAt) {
		delete(s.offers, charID)
		return Offer{}, false
	}
	return offer, true
}

func (s *Service) PeekOffer(charID int64) (Offer, bool) {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	offer, ok := s.offers[charID]
	if !ok {
		return Offer{}, false
	}
	if !now.Before(offer.ExpiresAt) {
		delete(s.offers, charID)
		delete(s.pendingPopup, charID)
		return Offer{}, false
	}
	return offer, true
}

func (s *Service) ClaimOfferForAccept(ctx context.Context, charID int64, questID int) (*AcceptClaim, error) {
	now := s.now()
	day := gametime.StartOfDay(now)
	dayKey := gametime.DayKey(now)

	s.mu.Lock()
	offer, ok := s.offers[charID]
	if !ok {
		s.mu.Unlock()
		return nil, ErrNoOffer
	}
	if !now.Before(offer.ExpiresAt) {
		delete(s.offers, charID)
		delete(s.pendingPopup, charID)
		s.mu.Unlock()
		return nil, ErrNoOffer
	}
	if offer.QuestID != questID {
		s.mu.Unlock()
		return nil, ErrOfferMismatch
	}
	delete(s.offers, charID)
	delete(s.pendingPopup, charID)
	s.mu.Unlock()

	consumed := false
	if s.daily != nil {
		allowed, err := s.daily.ConsumeDailyUse(ctx, charID, DailyCounterKey, day, DailyLimit)
		if err != nil {
			s.restoreOfferIfAbsent(charID, offer, now)
			return nil, err
		}
		if !allowed {
			s.mu.Lock()
			s.usedByChar[charID] = dailyUsageEntry{dayKey: dayKey, used: DailyLimit}
			s.mu.Unlock()
			return nil, ErrDailyLimit
		}
		consumed = true
	}

	s.mu.Lock()
	entry := s.usedByChar[charID]
	if entry.dayKey != dayKey {
		entry = dailyUsageEntry{dayKey: dayKey, used: 0}
	}
	entry.used++
	s.usedByChar[charID] = entry
	s.mu.Unlock()

	return &AcceptClaim{
		Offer:    offer,
		Day:      day,
		Consumed: consumed,
	}, nil
}

func (s *Service) RollbackAccept(ctx context.Context, charID int64, claim *AcceptClaim) {
	if claim == nil {
		return
	}
	now := s.now()
	dayKey := gametime.DayKey(claim.Day)
	if claim.Consumed && s.daily != nil {
		if err := s.daily.RefundDailyUse(ctx, charID, DailyCounterKey, claim.Day, 1); err != nil {
			s.logger.Error("Failed to refund angel daily use", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	s.mu.Lock()
	if entry := s.usedByChar[charID]; entry.dayKey == dayKey && entry.used > 0 {
		entry.used--
		s.usedByChar[charID] = entry
	}
	s.mu.Unlock()
	s.restoreOfferIfAbsent(charID, claim.Offer, now)
}

func (s *Service) restoreOfferIfAbsent(charID int64, offer Offer, now time.Time) {
	if !now.Before(offer.ExpiresAt) {
		return
	}
	s.mu.Lock()
	if _, exists := s.offers[charID]; !exists {
		s.offers[charID] = offer
	}
	s.mu.Unlock()
}
