// Pet Arena point rewards: every challenge pays arena points, the event arena also pays its own currency, and a
// finished season pays round(coef[group] * 1.02^(200-rank)) points, the formula printed on the award panels.
package petarena

import (
	"context"
	"math"

	domainchar "mcgame-server/internal/domain/character"
)

const (
	awardRankSpan         = 200
	awardedActivityRanks  = 100
	arenaWinPoints        = 20
	arenaLossPoints       = 5
	arenaActivityWinPnts  = 15
	arenaActivityLossPnts = 5
)

var regionAwardCoef = [arenaRegions]float64{40, 60, 80, 100, 120, 140}

type FightReward struct {
	ArenaPointsGain int
	ActPointsGain   int
	PetArenaPoint   int
	PetArenaAct     int
}

func awardedRanks(activity bool) int {
	if activity {
		return awardedActivityRanks
	}
	return awardRankSpan
}

func seasonAward(region, rank int) int {
	return int(math.Round(regionAwardCoef[region] * math.Pow(1.02, float64(awardRankSpan-1-rank))))
}

func fightPoints(won, activity bool) int {
	switch {
	case activity && won:
		return arenaActivityWinPnts
	case activity:
		return arenaActivityLossPnts
	case won:
		return arenaWinPoints
	}
	return arenaLossPoints
}

func arenaPoints(char *domainchar.Character, activity bool) int {
	if activity {
		return char.PetArenaActPoint
	}
	return char.PetArenaPoint
}

func (s *Service) creditPoints(ctx context.Context, char *domainchar.Character, points int, activity bool) error {
	currency := domainchar.CurrencyPetArena
	if activity {
		currency = domainchar.CurrencyPetArenaAct
	}
	if err := char.AddCurrency(currency, points); err != nil {
		return err
	}
	return s.charRepo.Update(ctx, char)
}

func (s *Service) AwardFightCurrencies(ctx context.Context, charID int64, won, isActivity bool) (*FightReward, error) {
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, err
	}
	reward := &FightReward{ArenaPointsGain: fightPoints(won, false)}
	if err := char.AddCurrency(domainchar.CurrencyPetArena, reward.ArenaPointsGain); err != nil {
		return nil, err
	}
	if isActivity {
		reward.ActPointsGain = fightPoints(won, true)
		if err := char.AddCurrency(domainchar.CurrencyPetArenaAct, reward.ActPointsGain); err != nil {
			return nil, err
		}
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	reward.PetArenaPoint, reward.PetArenaAct = char.PetArenaPoint, char.PetArenaActPoint
	return reward, nil
}
