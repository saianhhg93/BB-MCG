// Pet side of the soul service: the pet's owner, and the number of outer slots its level has opened. Without a pet
// lookup (unit tests) only the stored state counts.
package soul

import (
	"context"
	"errors"
	"fmt"
	"strings"

	domainpet "mcgame-server/internal/domain/pet"
)

var (
	ErrPetNotFound   = errors.New("không tìm thấy thú cưng")
	ErrPetSlotLocked = errors.New("ô mệnh hồn này của thú chưa mở")
	ErrBagSlotLocked = errors.New("ô túi mệnh hồn này chưa mở")
	ErrSoulMaxLevel  = errors.New("mệnh hồn đã đạt cấp tối đa")
)

type PetLookup interface {
	FindByID(ctx context.Context, id int64) (*domainpet.Pet, error)
}

func (s *Service) SetPetLookup(lookup PetLookup) {
	s.pets = lookup
}

func (s *Service) ownedPetState(ctx context.Context, charID, petID int64) (*PetSoulState, error) {
	level := 0
	if s.pets != nil {
		pet, err := s.pets.FindByID(ctx, petID)
		if err != nil {
			return nil, fmt.Errorf("soul: load pet: %w", err)
		}
		if pet == nil || pet.CharacterID != charID {
			return nil, ErrPetNotFound
		}
		level = pet.Level
	}
	state, err := s.loadPetState(ctx, petID)
	if err != nil {
		return nil, err
	}
	state.OpenNum = max(state.OpenNum, domainpet.SoulOpenNum(level))
	return state, nil
}

func (s *PetSoulState) slotOpen(slot int) bool {
	if slot < 1 || slot > domainpet.SoulMaxSlots {
		return false
	}
	if slot <= domainpet.SoulOuterSlots {
		return slot <= s.OpenNum
	}
	return slot <= domainpet.SoulOuterSlots+s.OpenNum2
}

func (s *CharSoulState) slotOpen(slot int) bool {
	return slot >= 1 && slot <= s.Open
}

func (s *Service) sameKindInlaid(slots map[int]SoulSlot, slot int) bool {
	gem := s.petSoulTemplate(slots[slot].Sid)
	if gem == nil || gem.PropType <= 0 {
		return false
	}
	for other, inlaid := range slots {
		if other == slot {
			continue
		}
		if template := s.petSoulTemplate(inlaid.Sid); template != nil && template.PropType == gem.PropType {
			return true
		}
	}
	return false
}

func RefusalMessage(err error) (string, bool) {
	for _, refusal := range []error{
		ErrBagFull, ErrInsufficientGold, ErrInsufficientExp, ErrInsufficientChip, ErrSlotEmpty, ErrSlotLocked,
		ErrInvalidCrystal, ErrTempBagFull, ErrEmptyPool, ErrTempSlotEmpty, ErrPetBagMaxed, ErrPetBagLocked,
		ErrPetNotFound, ErrPetSlotLocked, ErrBagSlotLocked, ErrSoulMaxLevel,
	} {
		if errors.Is(err, refusal) {
			text := []rune(refusal.Error())
			return strings.ToUpper(string(text[:1])) + string(text[1:]) + "!", true
		}
	}
	return "", false
}
