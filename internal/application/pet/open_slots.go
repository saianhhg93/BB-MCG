// Multi-slot pet bag unlocking (petOpenSlots) with goldBind-first currency deduction up to 180 slots.
package pet

import (
	"context"

	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

const maxPetSlotsMulti = 180

type OpenPetSlotsResult struct {
	NewSlots      int
	GoldBindSpent int64
	GoldSpent     int64
	GoldBindLeft  int64
	GoldLeft      int64
}

func (s *Service) OpenPetSlots(ctx context.Context, charID int64, count int) (*OpenPetSlotsResult, error) {
	if s.charRepo == nil || count <= 0 {
		return nil, pkgerrors.ErrInvalidInput
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}
	char.NormalizeSlotFields()

	cur := char.PetMaxNum
	if cur >= maxPetSlotsMulti {
		return nil, pkgerrors.ErrInventoryFull
	}
	if cur+count > maxPetSlotsMulti {
		count = maxPetSlotsMulti - cur
	}

	unitCost := int64(s.petSlotOpenCost())
	var bindSpent, goldSpent int64
	for i := 0; i < count; i++ {
		switch {
		case char.GoldBind >= unitCost:
			char.GoldBind -= unitCost
			bindSpent += unitCost
		case char.Gold >= unitCost:
			char.Gold -= unitCost
			goldSpent += unitCost
		default:
			if i == 0 {
				return nil, pkgerrors.ErrInsufficientFunds
			}
			count = i
			goto doneDeduct
		}
	}

doneDeduct:
	char.PetMaxNum = cur + count
	char.PetSlots = char.PetMaxNum
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	_ = domainpet.MaxPets
	return &OpenPetSlotsResult{
		NewSlots:      char.PetMaxNum,
		GoldBindSpent: bindSpent,
		GoldSpent:     goldSpent,
		GoldBindLeft:  char.GoldBind,
		GoldLeft:      char.Gold,
	}, nil
}
