// Channels of Trận Chiến Achilles: the arena uses the first one.
package main

import (
	"mcgame-server/internal/infrastructure/config/store"
	achilleshandler "mcgame-server/internal/presentation/rtmp/handlers/achilles"
)

func achillesLines(config *store.Store) []achilleshandler.Line {
	var out []achilleshandler.Line
	for _, l := range guildWarLines(config) {
		out = append(out, achilleshandler.Line(l))
	}
	return out
}
