// Arena purchases. Prices are the ones both clients ask the player to confirm: an extra turn costs (max-19)*5 gold up
// to 30 turns a day, and skipping the wait costs one gold per started 30 seconds.
package petarena

import (
	"context"
	"errors"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/petarena"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	BaseDailyFights = 20
	MaxDailyFights  = 30
)

func (s *Service) buy(ctx context.Context, entry *petarena.Entry, cost int, apply func()) (*domainchar.Character, error) {
	return s.spend(ctx, entry, domainchar.BasicCurrencyGold, cost, ErrGold, apply)
}

func (s *Service) spend(ctx context.Context, entry *petarena.Entry, currency, cost int, short error, apply func()) (*domainchar.Character, error) {
	char, err := s.character(ctx, entry.CharacterID)
	if err != nil {
		return nil, err
	}
	if _, err := char.DeductBasicCurrency(currency, int64(cost)); err != nil {
		return nil, short
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	apply()
	if err := s.arenaRepo.SaveEntry(ctx, entry); err != nil {
		_, _ = char.AddBasicCurrency(currency, int64(cost))
		if refundErr := s.charRepo.Update(ctx, char); refundErr != nil {
			s.logger.Error("pet arena refund failed", zap.Int64("character_id", char.ID), zap.Int("gold", cost), zap.Error(refundErr))
		}
		return nil, err
	}
	return char, nil
}

func (s *Service) ownEntry(ctx context.Context, charID int64, activity bool) (*petarena.Entry, error) {
	season, err := currentSeason(s.now(), activity)
	if err != nil {
		return nil, err
	}
	return s.loadEntry(ctx, charID, season)
}

func (s *Service) BuyExtraFight(ctx context.Context, charID int64, activity bool) (*domainchar.Character, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, err := s.ownEntry(ctx, charID, activity)
	if err != nil {
		return nil, 0, err
	}
	if entry.MaxFights >= MaxDailyFights {
		return nil, entry.MaxFights, ErrFightCap
	}
	char, err := s.buy(ctx, entry, (entry.MaxFights-BaseDailyFights+1)*5, func() { entry.MaxFights++ })
	return char, entry.MaxFights, err
}

func (s *Service) ClearCooldown(ctx context.Context, charID int64, activity bool) (*domainchar.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, err := s.ownEntry(ctx, charID, activity)
	if err != nil {
		return nil, err
	}
	left := entry.CooldownEndsAtMS - s.now().UnixMilli()
	if left <= 0 {
		return s.character(ctx, charID)
	}
	return s.buy(ctx, entry, int((left+29999)/30000), func() { entry.CooldownEndsAtMS = 0 })
}

func (s *Service) ClaimSeasonReward(ctx context.Context, charID int64, activity bool) (*domainchar.Character, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	season := previousSeason(now, activity)
	reward, err := s.arenaRepo.GetReward(ctx, charID, season)
	if err != nil && !errors.Is(err, pkgerrors.ErrNotFound) {
		return nil, 0, err
	}
	if reward != nil && reward.ClaimedAt != nil {
		return nil, 0, ErrClaimed
	}
	region, rank := s.lastPlacement(ctx, charID, now, activity)
	if rank < 0 {
		return nil, 0, ErrNoAward
	}
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	points := seasonAward(region, rank)
	reward = &petarena.ArenaReward{
		CharacterID:    charID,
		Season:         season,
		Rank:           rank + 1,
		RewardsClaimed: map[string]interface{}{"points": points},
		ClaimedAt:      &now,
		CreatedAt:      now,
	}
	if err := s.arenaRepo.SaveReward(ctx, reward); err != nil {
		return nil, 0, err
	}
	if err := s.creditPoints(ctx, char, points, activity); err != nil {
		reward.ClaimedAt = nil
		if undoErr := s.arenaRepo.SaveReward(ctx, reward); undoErr != nil {
			s.logger.Error("pet arena award neither credited nor reopened", zap.Int64("character_id", charID), zap.Error(undoErr))
		}
		return nil, 0, err
	}
	return char, points, nil
}
