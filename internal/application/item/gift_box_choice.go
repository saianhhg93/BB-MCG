// Granting of the reward picked in the client's choose-one panel. The choice goes through the same capacity
// check and grant code as a random award row, so colour, prefix, pet growth and expiry match both paths.
package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

func resolveChoice(choice *GiftBoxChoice) resolvedItemAward {
	count := choice.StackNum
	if count <= 0 || choice.TableType == 12 {
		count = 1
	}
	row := resolvedItemAward{
		AwardID:     choice.ID,
		AwardType:   choice.TableType,
		Count:       count,
		ItemQuality: normalizeAwardQuality(choice.Quality),
	}
	if choice.ExpireMinutes > 0 {
		row.Payload = map[string]interface{}{awardPayloadExpireMinutes: choice.ExpireMinutes}
	}
	return row
}

func (s *Service) CheckChoiceCapacity(ctx context.Context, charID int64, choice *GiftBoxChoice) error {
	if choice == nil {
		return pkgerrors.ErrInvalidInput
	}
	h := &awardEffectHandler{gameData: s.gameDataRec, itemService: s}
	return h.ensureAwardCapacity(ctx, charID, []resolvedItemAward{resolveChoice(choice)})
}

func (s *Service) GrantChoice(ctx context.Context, char *character.Character, choice *GiftBoxChoice) (map[string]interface{}, error) {
	if char == nil || choice == nil {
		return nil, pkgerrors.ErrInvalidInput
	}
	result := NewEffectResult()
	if choice.TableType == 12 {
		if s.petService == nil {
			return nil, pkgerrors.ErrSystemError
		}
		contract := s.petService.ContractPets
		if choice.Quality > 0 {
			contract = func(ctx context.Context, charID int64, ids []int) ([]*domainpet.Pet, error) {
				return s.petService.ContractPetsWithQuality(ctx, charID, ids, choice.Quality)
			}
		}
		pets, err := contract(ctx, char.ID, []int{choice.ID})
		if err != nil {
			return nil, err
		}
		if len(pets) == 0 {
			return nil, pkgerrors.ErrSystemError
		}
		result.Pets = pets
		return s.effectResultToMap(result), nil
	}
	h := &awardEffectHandler{gameData: s.gameDataRec, itemService: s}
	if err := h.grantResolvedAward(ctx, char, resolveChoice(choice), result); err != nil {
		return nil, err
	}
	return s.effectResultToMap(result), nil
}
