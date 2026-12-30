// Event and medal currencies a shop slot asks for (p_type1, p_type2), and the World Cup shop, whose slots cost World
// Cup points (29) or football tickets (30) and are bought one at a time with their own RPC.
package shop

import (
	"context"

	"mcgame-server/internal/domain/character"
)

const WorldCupShopID = 107

func currencySpent(c *character.Character, currencyType int, amount int64) CurrencySpent {
	desc, _ := character.GameCurrencyDescriptor(currencyType)
	left, _ := c.GetGameCurrencyTotal(currencyType)
	return CurrencySpent{Key: desc.ClientKey, Label: desc.Label, Amount: amount, Left: int64(left)}
}

func (s *shopService) BuyWorldCupItem(ctx context.Context, characterID int64, shopSlotID, templateID int) (*BuyResult, error) {
	if s.gameDataRec == nil {
		return nil, ErrShopSlotDisabled
	}
	slot, err := s.resolveSystemShopSlot(shopSlotID)
	if err != nil {
		return nil, err
	}
	if int(slot.Sid) != WorldCupShopID || int(slot.ItemID) != templateID {
		return nil, ErrShopSlotDisabled
	}
	return s.BuyItem(ctx, characterID, shopSlotID, 1)
}
