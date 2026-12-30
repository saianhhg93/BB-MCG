// Maps of scheduled events that players enter through the event's own NPC. Nobody teleports in, attacks at random or pays to revive there.
package eventfield

import (
	"mcgame-server/internal/domain/achilles"
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/domain/treasurehunt"
)

func Sealed(mapID int) bool {
	return guildwar.Sealed(mapID) || treasurehunt.Sealed(mapID) || mirage.Sealed(mapID) || achilles.Sealed(mapID)
}
