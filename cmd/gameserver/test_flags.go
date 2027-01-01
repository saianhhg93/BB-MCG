// Play-test switches read from the environment: TET_TEST_OPEN=1 opens the Tet event before its first day, KING_TEST_OPEN=1 opens Thú Vương
// Tranh Bá in every week.
package main

import (
	"os"
	"time"

	appfestival "mcgame-server/internal/application/festival"
	apppetarena "mcgame-server/internal/application/petarena"

	"go.uber.org/zap"
)

func openKingArena(arena *apppetarena.Service, log *zap.Logger) {
	if os.Getenv("KING_TEST_OPEN") == "1" {
		log.Warn("KING_TEST_OPEN=1 is set: Thú Vương Tranh Bá is open in every week")
		arena.OpenKingEarly()
	}
}

func tetConfig(now time.Time, log *zap.Logger) appfestival.TetConfig {
	cfg := appfestival.DefaultTetConfig()
	if os.Getenv("TET_TEST_OPEN") != "1" {
		return cfg
	}
	log.Warn("TET_TEST_OPEN=1 is set: the Tet event is open before its first day")
	return cfg.OpenEarly(now)
}
