// Channels of Ảo Cảnh Tầm Bảo.
package main

import (
	"mcgame-server/internal/infrastructure/config/store"
	miragehandler "mcgame-server/internal/presentation/rtmp/handlers/mirage"
)

func mirageLines(config *store.Store) []miragehandler.Line {
	var out []miragehandler.Line
	for _, l := range guildWarLines(config) {
		out = append(out, miragehandler.Line(l))
	}
	return out
}
