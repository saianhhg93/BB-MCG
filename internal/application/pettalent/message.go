// Player-facing text for rejected Pet Talent operations; internal errors fall back to the caller's generic text.
package pettalent

import (
	"errors"
	"strings"
	"unicode"
)

const errorPrefix = "thiên phú: "

var playerErrors = []error{
	ErrInvalidSlot, ErrMaxSlotLevel, ErrInsufficientPve, ErrInsufficientGold,
	ErrBagEntryMissing, ErrBagFull, ErrStoneMismatch, ErrNotStoneSlot, ErrSlotLocked,
	ErrSlotOccupied, ErrSlotEmpty, ErrStoneLevelTooHigh, ErrStonePageTooHigh, ErrItemMissing,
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
