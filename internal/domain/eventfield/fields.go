// Maps of scheduled events that players enter through the event's own NPC. Nobody teleports in, attacks at random or pays to revive there.
package eventfield

import (
	"mcgame-server/internal/domain/achilles"
	"mcgame-server/internal/domain/asura"
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/domain/treasurehunt"
)

func Sealed(mapID int) bool {
	return guildwar.Sealed(mapID) || treasurehunt.Sealed(mapID) || mirage.Sealed(mapID) || achilles.Sealed(mapID) || asura.Sealed(mapID)
}

var soloClosed = map[string]bool{
	"buyItemClient": true, "buyAmountItemClient": true, "buySystemItemClient": true, "buySystemItemMulti": true, "buyVipShopItem": true,
	"buyLimitTimeItem": true, "openShopDirect": true, "clickShop": true, "newTrade": true, "pkInvite": true,
	"groupInvite": true, "groupJoin": true, "groupAdd": true, "groupRequest": true, "reqAddGroup": true,
}

func ClosedToSolo(method string) bool { return soloClosed[method] }
