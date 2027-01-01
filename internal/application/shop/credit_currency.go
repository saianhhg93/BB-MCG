// Credit shop currency mappings for non-inventory currency tokens (wisdonCrystal, couragePoint, tkyyhpointV2).
package shop

import "mcgame-server/internal/domain/character"

func creditCurrencyKey(token int) (string, bool) {
	switch token {
	case 32:
		return "wisdonCrystal", true
	case 34:
		return "couragePoint", true
	case 72:
		return "tkyyhpointV2", true
	default:
		return "", false
	}
}

func readCreditCurrency(c *character.Character, token int) int {
	if c == nil {
		return 0
	}
	switch token {
	case 32:
		return c.WisdomCrystal
	case 34:
		return c.CouragePoint
	case 72:
		return c.SkyParkTickets
	default:
		return 0
	}
}

func addCreditCurrency(c *character.Character, token int, delta int) {
	if c == nil {
		return
	}
	switch token {
	case 32:
		c.WisdomCrystal += delta
	case 34:
		c.CouragePoint += delta
	case 72:
		c.SkyParkTickets += delta
	}
}
