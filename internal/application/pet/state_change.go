// Đấu / Theo / Nghỉ switch of a pet. Hồn Khí bonuses belong to the fielded pet only, so both the pet that leaves the
// battle state and the one that enters it are recalculated before they are saved.
package pet

import (
	"context"

	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) ChangeState(ctx context.Context, charID int64, petID int64, newState int) (*domainpet.Pet, error) {
	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}

	switch newState {
	case int(domainpet.PetStateBattle):
		if p.Life <= 0 {
			return nil, pkgerrors.ErrPetDead
		}
		pets, err := s.petRepo.FindByCharacterID(ctx, charID)
		if err != nil {
			return nil, err
		}

		for _, candidate := range pets {
			if candidate == nil || candidate.ID == petID {
				continue
			}
			if candidate.ClientState() != int(domainpet.PetStateBattle) {
				continue
			}

			candidate.SetClientState(int(domainpet.PetStateRest))
			s.enrichPetPreservingVitals(ctx, candidate)
			if err := s.petRepo.Save(ctx, candidate); err != nil {
				return nil, err
			}
		}

		p.SetBinded(true)
	case int(domainpet.PetStateFollowing):
		pets, err := s.petRepo.FindByCharacterID(ctx, charID)
		if err != nil {
			return nil, err
		}

		for _, candidate := range pets {
			if candidate == nil || candidate.ID == petID {
				continue
			}
			if candidate.ClientState() != int(domainpet.PetStateFollowing) {
				continue
			}

			candidate.SetClientState(int(domainpet.PetStateRest))
			s.enrichPetPreservingVitals(ctx, candidate)
			if err := s.petRepo.Save(ctx, candidate); err != nil {
				return nil, err
			}
		}
	case int(domainpet.PetStateRest):
	default:
		return nil, pkgerrors.ErrInvalidInput
	}

	p.SetClientState(newState)
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	s.logger.Info("Pet state changed",
		zap.Int64("character_id", charID),
		zap.Int64("pet_id", petID),
		zap.Int("state", newState))

	return p, nil
}
