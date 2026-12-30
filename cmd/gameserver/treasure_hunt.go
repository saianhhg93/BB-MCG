// Channels of Đoạt Bảo Kỳ Binh, and the one observer of player battles shared by the events that fight them.
package main

import (
	"context"

	appcombat "mcgame-server/internal/application/combat"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/config/store"
	treasurehunthandler "mcgame-server/internal/presentation/rtmp/handlers/treasurehunt"
)

func treasureHuntLines(config *store.Store) []treasurehunthandler.Line {
	var out []treasurehunthandler.Line
	for _, l := range guildWarLines(config) {
		out = append(out, treasurehunthandler.Line(l))
	}
	return out
}

func everyPVPEnd(observers ...appcombat.PVPEndObserver) appcombat.PVPEndObserver {
	return func(ctx context.Context, battle *combatdomain.Battle, winner combatdomain.Side) {
		for _, observe := range observers {
			observe(ctx, battle, winner)
		}
	}
}
