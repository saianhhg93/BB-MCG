// Paid actions of Flop Pass: the gold and the saved card state change together or not at all.
package floppass

import (
	"context"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

func (s *Service) spend(ctx context.Context, charID, cost int64, deliver func(char *domainchar.Character) error) (*domainchar.Character, bool) {
	var char *domainchar.Character
	var err error
	if s.charRepo == nil || charID <= 0 {
		err = deliver(nil)
	} else {
		if char, err = s.charRepo.FindByID(ctx, charID); err != nil || char == nil {
			return nil, false
		}
		err = rewards.Settle(ctx, s.charRepo, char, func(c *domainchar.Character) error {
			_, payErr := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost)
			return payErr
		}, func() error { return deliver(char) })
	}
	if err != nil && !errors.Is(err, rewards.ErrCannotPay) {
		s.logger.Error("flop pass action undone and refunded", zap.Int64("char_id", charID), zap.Error(err))
	}
	return char, err == nil
}

func (s *Service) buyState(ctx context.Context, charID, cost int64, before, after map[string]interface{}) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.spend(ctx, charID, cost, func(*domainchar.Character) error { return s.saveState(ctx, charID, after) })
	if !paid {
		return char, before
	}
	return char, after
}
