// Pet Arena fight currency reward logic with dual petArenaPoint/paPnt and petArenaActPoint/petPK emission support.
package petarena

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

type FightReward struct {
	ArenaPointsGain int
	ActPointsGain   int
	PetArenaPoint   int
	PetArenaAct     int
}

func (s *Service) AwardFightCurrencies(ctx context.Context, charID int64, won, isActivity bool) (*FightReward, error) {
	if s == nil || s.charRepo == nil {
		return nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, err
	}

	paGain := 5
	if won {
		paGain = 20
	}
	_ = char.AddCurrency(domainchar.CurrencyPetArena, paGain)

	actGain := 0
	if isActivity {
		actGain = 5
		if won {
			actGain = 15
		}
		_ = char.AddCurrency(domainchar.CurrencyPetArenaAct, actGain)
	}

	updater, ok := s.charRepo.(interface {
		Update(context.Context, *domainchar.Character) error
	})
	if ok {
		if err := updater.Update(ctx, char); err != nil {
			return nil, err
		}
	}

	return &FightReward{
		ArenaPointsGain: paGain,
		ActPointsGain:   actGain,
		PetArenaPoint:   char.PetArenaPoint,
		PetArenaAct:     char.PetArenaActPoint,
	}, nil
}
