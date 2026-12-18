// Open-sourced by BaoLT

// NPC shop routing helpers enforcing shop availability before opening the client shop dialog.
package npc

import (
	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
)

const directNPCShopCallback = "onOpenShop"

func callbackForDirectNPCShop(_ int) string {
	return directNPCShopCallback
}

func sendDirectNPCShop(ctx *rtmp.RPCContext, gd *gamedata.Manager, shopID int) error {
	if ctx == nil || ctx.Connection == nil {
		return nil
	}
	if !appshop.ShopIsEnabled(gd, shopID) {
		return ctx.Connection.SendCallback("onRedMsg", appshop.ErrShopClosed.Error())
	}
	return ctx.Connection.SendCallbackSync(callbackForDirectNPCShop(shopID), shopID)
}
