// Paying on the treasure board: dice, trap releases and stop rewards change the character and the board together.
package sth

import (
	"context"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) spend(ctx context.Context, charID, gold int64, char *domainchar.Character, bought map[string]interface{}) error {
	err := rewards.Settle(ctx, s.charRepo, char, func(c *domainchar.Character) error {
		_, payErr := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, gold)
		return payErr
	}, func() error { return s.saveStateErr(ctx, charID, bought) })
	if err != nil && !errors.Is(err, rewards.ErrCannotPay) {
		s.logger.Error("treasure board purchase refunded", zap.Int64("char_id", charID), zap.Error(err))
	}
	return err
}

func (s *Service) payStop(ctx context.Context, charID int64, char *domainchar.Character, before, after map[string]interface{}, silver, exp int64, gift rewards.Gift) error {
	deliver := func() error {
		return rewards.Claim(
			func() error { return s.saveStateErr(ctx, charID, after) },
			func() error { return rewards.Give(ctx, s.items, charID, gift) },
			func() error { return s.saveStateErr(ctx, charID, before) })
	}
	if silver == 0 && exp == 0 {
		return deliver()
	}
	if char == nil {
		return pkgerrors.ErrCharacterNotFound
	}
	return rewards.Settle(ctx, s.charRepo, char, func(c *domainchar.Character) error {
		c.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, silver)
		c.GainExperience(exp)
		return nil
	}, deliver)
}
