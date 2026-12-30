// Worship of the Magic King: the player pays silver or gold, gets an item, and the king's worship count goes up.
package magicking

import (
	"context"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) Mobai(ctx context.Context, charID int64, index int) (int, *domainchar.Character) {
	if index < 0 || index > 2 || s.charRepo == nil || charID <= 0 {
		return 39, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 39, nil
	}
	poor := 41
	if index == 0 {
		poor = 40
	}
	err = rewards.Settle(ctx, s.charRepo, char, func(c *domainchar.Character) error { return payWorship(c, index) }, func() error {
		return rewards.Give(ctx, s.items, charID, rewards.Gift{TemplateID: MKWorshipAwardTIDs[index], Qty: 1})
	})
	switch {
	case errors.Is(err, rewards.ErrCannotPay):
		return poor, char
	case err != nil:
		s.logger.Error("magic king worship refunded", zap.Int64("char_id", charID), zap.Error(err))
		return 39, char
	}
	if err := s.countWorship(ctx, char); err != nil {
		s.logger.Error("magic king worship not counted", zap.Int64("char_id", charID), zap.Error(err))
	}
	return MKPracticeFreeMsg, char
}

func payWorship(c *domainchar.Character, index int) error {
	if index == 0 {
		if !deductSilverAuto(c, MKWorshipSilver) {
			return pkgerrors.ErrInsufficientFunds
		}
		return nil
	}
	cost := MKWorshipGold1
	if index == 2 {
		cost = MKWorshipGold2
	}
	_, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost)
	return err
}

func (s *Service) countWorship(ctx context.Context, char *domainchar.Character) error {
	if s.repo == nil {
		return nil
	}
	season := s.SeasonKey()
	cur, err := s.repo.GetMagicKingEntry(ctx, season, char.ID)
	if err != nil {
		return err
	}
	if cur == nil {
		cur = &domainpk.MagicKingEntry{
			SeasonKey:   season,
			CharacterID: char.ID,
			GroupCode:   resolveGroupCode(char.Level),
			CharName:    char.Name,
			CharLevel:   char.Level,
		}
	}
	return s.repo.UpsertMagicKingEntry(ctx, *cur, 1)
}

func deductSilverAuto(c *domainchar.Character, cost int64) bool {
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}
