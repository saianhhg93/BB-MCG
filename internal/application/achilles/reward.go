// After a fight: the winner gets a tenth of the opponent's level in arena points, one Achilles medal and a win on the board. The loser of a
// fight that the server arranged gets 2 points, the loser of an attack nothing. A fight that ran out of rounds has no winner.
package achilles

import (
	"context"

	domain "mcgame-server/internal/domain/achilles"
	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

type Fight struct {
	Contest domain.Contest
	BySpike bool
	Drawn   bool
	Winner  int64
	Loser   int64
}

type Pay struct {
	Points int
	Medals int
	Char   *domainchar.Character
}

type Outcome struct {
	Pays    map[int64]Pay
	Fighter *Fighter
}

func (s *Service) Settle(ctx context.Context, f Fight) Outcome {
	ctx = context.WithoutCancel(ctx)
	out := Outcome{Pays: map[int64]Pay{}}
	if !f.BySpike {
		s.pay(ctx, &out, f.Loser, domain.LossPoints, 0)
	}
	if f.Drawn {
		if !f.BySpike {
			s.pay(ctx, &out, f.Winner, domain.LossPoints, 0)
		}
		return out
	}
	s.achieve(ctx, f.Loser, domain.DefeatAchievement, domain.DefeatsAchievement)
	s.achieve(ctx, f.Winner, domain.WinAchievements...)
	if foe, err := s.Chars.GetByID(ctx, f.Loser); err != nil || foe == nil {
		s.Logger.Error("achilles: loser not loaded", zap.Int64("char_id", f.Loser), zap.Error(err))
	} else {
		s.pay(ctx, &out, f.Winner, domain.PointsFor(foe.Level), domain.WinMedals)
	}
	row, err := s.Store.Win(ctx, f.Contest.Key(), f.Winner, f.BySpike)
	if err != nil {
		s.Logger.Error("achilles: win not counted", zap.Int64("char_id", f.Winner), zap.Error(err))
		return out
	}
	out.Fighter = &row
	return out
}

func (s *Service) pay(ctx context.Context, out *Outcome, charID int64, points, medals int) {
	char, err := s.edit(ctx, charID, func(char *domainchar.Character) error {
		if err := char.AddCurrency(domainchar.CurrencyArenaPoint, points); err != nil {
			return s.fail("points not added", charID, err)
		}
		if err := char.AddCurrency(domainchar.CurrencyAchillesMedal, medals); err != nil {
			return s.fail("medals not added", charID, err)
		}
		return nil
	})
	if err == nil {
		out.Pays[charID] = Pay{Points: points, Medals: medals, Char: char}
	}
}
