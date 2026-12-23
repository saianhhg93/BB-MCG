// Personal battle experience multiplier of each player (levelling books). It is applied after the party split,
// so one member's book never changes the experience of the others.
package combat

import "context"

type ExpBuffProvider interface {
	BattleExpMultipliers(ctx context.Context, characterID int64) (character float64, pet float64)
}

func (s *Service) SetExpBuffProvider(p ExpBuffProvider) {
	s.expBuffs = p
}

func (s *Service) buffedCharacterExp(ctx context.Context, charID, exp int64) int64 {
	if s.expBuffs == nil || exp <= 0 {
		return exp
	}
	mult, _ := s.expBuffs.BattleExpMultipliers(ctx, charID)
	return scaleExp(exp, mult)
}

func (s *Service) buffedPetExp(ctx context.Context, ownerID, exp int64) int64 {
	if s.expBuffs == nil || exp <= 0 {
		return exp
	}
	_, mult := s.expBuffs.BattleExpMultipliers(ctx, ownerID)
	return scaleExp(exp, mult)
}

func scaleExp(exp int64, mult float64) int64 {
	if mult <= 1 {
		return exp
	}
	return int64(float64(exp) * mult)
}
