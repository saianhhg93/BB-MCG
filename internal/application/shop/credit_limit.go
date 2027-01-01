// Limits of the credit shops: every purchase counts against the limit of its row (1 a day, 2 a week, 3 a month, 4 ever). A shop that
// belongs to an event also trades only while the event is open, and refuses everything when purchases cannot be counted.
//
// The count is taken before the trade and given back when the trade fails, so two requests at once cannot pass the limit together.
package shop

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	limitDay = iota + 1
	limitWeek
	limitMonth
	limitTotal
)

var (
	errCreditClosed = errors.New("cửa hàng này hiện chưa mở")
	errCreditLimit  = errors.New("đã vượt số lượng được đổi")
)

type CreditUse struct {
	CreditID int
	Period   string
	Used     int
}

type CreditUseStore interface {
	Take(ctx context.Context, charID int64, creditID int, period string, amount, limit int) (bool, error)
	Return(ctx context.Context, charID int64, creditID int, period string, amount int) error
	Counts(ctx context.Context, charID int64, periods []string) ([]CreditUse, error)
}

func (s *shopService) SetCreditUseStore(store CreditUseStore) {
	s.creditUses = store
}

func (s *shopService) AddEventCreditShop(shopID int, isOpen func() bool) {
	if shopID <= 0 || isOpen == nil {
		return
	}
	if s.creditGates == nil {
		s.creditGates = make(map[int]func() bool)
	}
	s.creditGates[shopID] = isOpen
}

func limitPeriod(limitType int, now time.Time) string {
	switch limitType {
	case limitDay:
		return gametime.DayKey(now)
	case limitWeek:
		return gametime.DayKey(gametime.StartOfWeekMonday(now))
	case limitMonth:
		return gametime.MonthKey(now) + "-01"
	case limitTotal:
		return "2000-01-01"
	}
	return ""
}

func (s *shopService) creditRow(creditID string) (*models.CreditTemplate, func() bool) {
	if s.gameDataRec == nil {
		return nil, nil
	}
	id, err := strconv.Atoi(strings.TrimSpace(creditID))
	if err != nil {
		return nil, nil
	}
	tpl := s.gameDataRec.GetCredit(id)
	if tpl == nil {
		return nil, nil
	}
	return tpl, s.creditGates[int(tpl.ShopID)]
}

func (s *shopService) ExchangeItem(ctx context.Context, characterID int64, creditID string, amount int) (*ExchangeResult, error) {
	tpl, isOpen := s.creditRow(creditID)
	if tpl == nil || (isOpen == nil && s.creditUses == nil) {
		return s.exchangeItem(ctx, characterID, creditID, amount)
	}
	if isOpen != nil && !isOpen() {
		return nil, errCreditClosed
	}
	limitType, limit := int(tpl.LimitType), int(tpl.LimitNum)
	period := limitPeriod(limitType, gametime.Now())
	if period == "" || limit <= 0 {
		return s.exchangeItem(ctx, characterID, creditID, amount)
	}
	if s.creditUses == nil {
		return nil, errCreditClosed
	}
	if amount <= 0 || amount > maxShopPurchaseAmount {
		return nil, errCreditLimit
	}
	taken, err := s.creditUses.Take(ctx, characterID, int(tpl.ID), period, amount, limit)
	if err != nil {
		return nil, err
	}
	if !taken {
		return nil, errCreditLimit
	}
	res, err := s.exchangeItem(ctx, characterID, creditID, amount)
	if err != nil {
		return nil, errors.Join(err, s.creditUses.Return(ctx, characterID, int(tpl.ID), period, amount))
	}
	if used, countErr := s.GetUpdateLimit(ctx, characterID); countErr == nil {
		res.Used = used.of(limitType)
	}
	return res, nil
}

func (r *UpdateLimitResult) of(limitType int) map[string]int {
	switch limitType {
	case limitDay:
		return r.DayDict
	case limitWeek:
		return r.WeekDict
	case limitMonth:
		return r.MonthDict
	case limitTotal:
		return r.TotalDict
	}
	return nil
}

func (s *shopService) GetUpdateLimit(ctx context.Context, characterID int64) (*UpdateLimitResult, error) {
	out := &UpdateLimitResult{DayDict: map[string]int{}, WeekDict: map[string]int{}, MonthDict: map[string]int{}, TotalDict: map[string]int{}}
	if s.creditUses == nil || s.gameDataRec == nil {
		return out, nil
	}
	now := gametime.Now()
	periods := make([]string, 0, limitTotal)
	for limitType := limitDay; limitType <= limitTotal; limitType++ {
		periods = append(periods, limitPeriod(limitType, now))
	}
	uses, err := s.creditUses.Counts(ctx, characterID, periods)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("credit purchases not counted", zap.Int64("char_id", characterID), zap.Error(err))
		}
		return out, nil
	}
	for _, use := range uses {
		tpl := s.gameDataRec.GetCredit(use.CreditID)
		if tpl == nil || limitPeriod(int(tpl.LimitType), now) != use.Period {
			continue
		}
		out.of(int(tpl.LimitType))[strconv.Itoa(use.CreditID)] = use.Used
	}
	return out, nil
}
