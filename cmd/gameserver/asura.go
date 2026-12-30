// Channels of Đấu Trường Tu La, and the maps from which nobody may jump onto its field.
package main

import (
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/domain/demonhall"
	"mcgame-server/internal/domain/eventfield"
	"mcgame-server/internal/infrastructure/config/store"
	asurahandler "mcgame-server/internal/presentation/rtmp/handlers/asura"
)

func asuraLines(config *store.Store) []asurahandler.Line {
	var out []asurahandler.Line
	for _, l := range guildWarLines(config) {
		out = append(out, asurahandler.Line(l))
	}
	return out
}

func closedToTravel(mapID int) bool {
	return dungeonrun.IsDungeonMap(mapID) || demonhall.Sealed(mapID) || eventfield.Sealed(mapID)
}
