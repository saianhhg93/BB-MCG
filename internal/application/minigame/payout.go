// Paying for and paying out mini-games. The saved game state and the character change together: when one of them cannot
// be written, or a prize item can be neither bagged nor mailed, both go back to what they were and the player can try
// again.
package minigame

import (
	"context"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type prize struct {
	money    int64
	exp      int64
	currency int
	amount   int
}

func (s *Service) pay(ctx context.Context, charID int64, p prize, deliver func() error) (*domainchar.Character, error) {
	c := s.loadChar(ctx, charID)
	if c == nil {
		return nil, pkgerrors.ErrCharacterNotFound
	}
	err := rewards.Settle(ctx, s.charRepo, c, func(c *domainchar.Character) error {
		c.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, p.money)
		if p.exp > 0 {
			c.GainExperience(p.exp)
		}
		if p.currency > 0 && p.amount > 0 {
			return c.AddCurrency(p.currency, p.amount)
		}
		return nil
	}, deliver)
	return c, err
}

func (s *Service) payout(ctx context.Context, charID int64, claimed map[string]interface{}, p prize, gifts ...rewards.Gift) (*domainchar.Character, bool) {
	before := s.loadDayState(ctx, charID)
	c, err := s.pay(ctx, charID, p, func() error {
		return rewards.Claim(
			func() error { return s.saveStateErr(ctx, charID, claimed) },
			func() error { return rewards.Give(ctx, s.items, charID, gifts...) },
			func() error { return s.saveStateErr(ctx, charID, before) })
	})
	if err != nil {
		s.logger.Error("minigame reward kept for later", zap.Int64("char_id", charID), zap.Error(err))
		return nil, false
	}
	return c, true
}

func (s *Service) spend(ctx context.Context, charID, cost int64, bought map[string]interface{}) (*domainchar.Character, bool) {
	c := s.loadChar(ctx, charID)
	if c == nil {
		return nil, false
	}
	err := rewards.Settle(ctx, s.charRepo, c, func(c *domainchar.Character) error {
		_, payErr := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost)
		return payErr
	}, func() error { return s.saveStateErr(ctx, charID, bought) })
	if err != nil && !errors.Is(err, rewards.ErrCannotPay) {
		s.logger.Error("minigame purchase refunded", zap.Int64("char_id", charID), zap.Error(err))
	}
	return c, err == nil
}
