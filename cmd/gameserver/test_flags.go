// Play-test switches read from the environment: TET_TEST_OPEN=1 opens the Tet event before its first day.
package main

import (
	"os"
	"time"

	appfestival "mcgame-server/internal/application/festival"

	"go.uber.org/zap"
)

func tetConfig(now time.Time, log *zap.Logger) appfestival.TetConfig {
	cfg := appfestival.DefaultTetConfig()
	if os.Getenv("TET_TEST_OPEN") != "1" {
		return cfg
	}
	log.Warn("TET_TEST_OPEN=1 is set: the Tet event is open before its first day")
	return cfg.OpenEarly(now)
}
