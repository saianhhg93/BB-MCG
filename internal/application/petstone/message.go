// Player-facing text for rejected Pet Stone operations; internal errors fall back to the caller's generic text.
package petstone

import (
	"errors"
	"strings"
	"unicode"
)

const errorPrefix = "tụ linh: "

var playerErrors = []error{
	ErrInvalidSlot, ErrStoneNotFound, ErrInvalidQty, ErrInsufficientQty, ErrNoNextTier, ErrInsufficientSil,
	ErrInvalidInlaySlot, ErrInlaySlotTaken, ErrInlaySlotEmpty, ErrNotEnergyStone, ErrInsufficientEnergyStone,
	ErrNoEnergyTarget, ErrAbsorbNeedsFive, ErrNotPetEquipment, ErrDuplicateProp, ErrEnergySlotOnly,
}

func PlayerMessage(err error, fallback string) string {
	for _, known := range playerErrors {
		if errors.Is(err, known) {
			text := []rune(strings.TrimPrefix(known.Error(), errorPrefix))
			text[0] = unicode.ToUpper(text[0])
			return string(text) + "!"
		}
	}
	return fallback
}
