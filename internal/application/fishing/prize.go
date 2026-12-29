// Closing of a contest and prizes of the first three. The sources name experience, silver, a title and an achievement without
// amounts; the amounts and the seven days of the title are a server choice.
package fishing

import (
	"context"

	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/fishing"

	"go.uber.org/zap"
)

type prize struct {
	titleID       int
	achievementID int64
	expPerLevel   int64
	silverPerLv   int64
}

var prizes = map[int]prize{
	1: {142, 6060, 10000, 3000},
	2: {143, 6059, 6000, 2000},
	3: {144, 6058, 3000, 1000},
}

type PrizeResult struct {
	Place     int
	Char      *domainchar.Character
	OldLevel  int
	LeveledUp bool
	Exp       int64
	Silver    int64
	Title     apptitle.GrantResult
}

func (s *Service) CloseLast(ctx context.Context) (season string, top []Rank, err error) {
	now := s.Now()
	last := domain.SeasonAt(now)
	if last.Open(now) {
		return "", nil, nil
	}
	top, err = s.Store.Settle(ctx, last.Key())
	return last.Key(), top, err
}

func (s *Service) ClaimPrize(ctx context.Context, charID int64) (*PrizeResult, error) {
	defer s.Items.LockCharacter(charID)()
	season, place, err := s.Store.Claim(ctx, charID, domain.ClaimableSince(s.Now()))
	if err != nil {
		return nil, s.fail("claim prize", charID, err)
	}
	won, ok := prizes[place]
	if !ok {
		return nil, nil
	}
	res, err := s.payPrize(ctx, charID, place, won)
	if err != nil {
		if undoErr := s.Store.Unclaim(context.WithoutCancel(ctx), season, charID); undoErr != nil {
			s.Logger.Error("fishing prize lost its claim", zap.Int64("char_id", charID), zap.String("season", season), zap.Error(undoErr))
		}
		return nil, s.fail("pay prize", charID, err)
	}
	if s.Achievements != nil {
		if err := s.Achievements.AdvanceOne(ctx, charID, won.achievementID, 1); err != nil {
			s.Logger.Error("fishing achievement not granted", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	return res, nil
}

func (s *Service) payPrize(ctx context.Context, charID int64, place int, won prize) (*PrizeResult, error) {
	if err := s.Store.GrantTimedTitle(ctx, charID, won.titleID, s.Now().Add(domain.ClaimPeriod)); err != nil {
		return nil, err
	}
	title, err := s.Titles.GrantTitle(ctx, charID, won.titleID)
	if err != nil {
		return nil, err
	}
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	res := &PrizeResult{Place: place, Char: char, OldLevel: char.Level, Title: title}
	res.Exp, res.Silver = won.expPerLevel*int64(char.Level), won.silverPerLv*int64(char.Level)
	char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, res.Silver)
	res.LeveledUp = char.GainExperience(res.Exp)
	return res, s.Chars.Update(ctx, char)
}
