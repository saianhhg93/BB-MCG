// Shop purchase update helpers: the new bag slots, and the balance the purchase was paid from. Event and medal
// currencies go out as onMinusMoney with the key the client knows; silver, gold and honor go out as onUPP.
package shop

import (
	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/infrastructure/rtmp"
)

func sendPurchaseSlotUpdates(ctx *rtmp.RPCContext, res *appshop.BuyResult) {
	if res == nil {
		return
	}

	if len(res.AddedItemDTOs) > 0 {
		for _, itemDTO := range res.AddedItemDTOs {
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", itemDTO)
		}
		return
	}

	if len(res.AddedItemDTO) == 0 {
		return
	}

	_ = ctx.Connection.SendCallback("onAddCharactorSlot", res.AddedItemDTO)
}

func purchaseCurrencyName(res *appshop.BuyResult) string {
	if len(res.Spent) > 0 && res.Spent[0].Label != "" {
		return res.Spent[0].Label
	}
	return getCurrencyName(res.CurrencyType)
}

func sendPurchaseBalance(ctx *rtmp.RPCContext, charID int64, res *appshop.BuyResult) {
	if len(res.Spent) == 0 {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{getCurrencyKey(res.CurrencyType): res.NewMoney})
		return
	}
	for _, spent := range res.Spent {
		if spent.Key != "" {
			_ = ctx.Connection.SendCallback("onMinusMoney", float64(charID), spent.Key, float64(spent.Amount), float64(spent.Left))
		}
	}
}
