// Every event loop gets a handler that panics on each round (its services are missing). The loops must report the panic,
// come back for the next round, and end normally with the server.
package main

import (
	"context"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appwarspace "mcgame-server/internal/application/warspace"
	appzombielair "mcgame-server/internal/application/zombielair"
	achilleshandler "mcgame-server/internal/presentation/rtmp/handlers/achilles"
	asurahandler "mcgame-server/internal/presentation/rtmp/handlers/asura"
	demonhallhandler "mcgame-server/internal/presentation/rtmp/handlers/demonhall"
	guildwarhandler "mcgame-server/internal/presentation/rtmp/handlers/guildwar"
	miragehandler "mcgame-server/internal/presentation/rtmp/handlers/mirage"
	skyparkhandler "mcgame-server/internal/presentation/rtmp/handlers/skypark"
	sunkenhandler "mcgame-server/internal/presentation/rtmp/handlers/sunken"
	treasurehunthandler "mcgame-server/internal/presentation/rtmp/handlers/treasurehunt"
	warspacehandler "mcgame-server/internal/presentation/rtmp/handlers/warspace"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestEventLoopsSurvivePanics(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for two rounds of the real event clocks")
	}
	loops := map[string]func(log *zap.Logger) func(context.Context){
		"achilles": func(l *zap.Logger) func(context.Context) {
			return achilleshandler.NewHandler(achilleshandler.Deps{Logger: l}).Run
		},
		"asura": func(l *zap.Logger) func(context.Context) {
			return asurahandler.NewHandler(asurahandler.Deps{Logger: l}).Run
		},
		"demon hall": func(l *zap.Logger) func(context.Context) {
			return demonhallhandler.NewHandler(demonhallhandler.Deps{Logger: l}).Run
		},
		"guild war": func(l *zap.Logger) func(context.Context) {
			return guildwarhandler.NewHandler(guildwarhandler.Deps{Logger: l}).Run
		},
		"mirage": func(l *zap.Logger) func(context.Context) {
			return miragehandler.NewHandler(miragehandler.Deps{Logger: l}).Run
		},
		"sky park": func(l *zap.Logger) func(context.Context) {
			return skyparkhandler.NewHandler(skyparkhandler.Deps{Logger: l}).Run
		},
		"sunken city": func(l *zap.Logger) func(context.Context) {
			return sunkenhandler.NewHandler(sunkenhandler.Deps{Logger: l}).Run
		},
		"treasure hunt": func(l *zap.Logger) func(context.Context) {
			return treasurehunthandler.NewHandler(treasurehunthandler.Deps{Logger: l}).Run
		},
		"war space": func(l *zap.Logger) func(context.Context) {
			return warspacehandler.NewHandler(warspacehandler.Deps{Logger: l, Space: &appwarspace.Service{}}).Run
		},
		"zombie lair": func(l *zap.Logger) func(context.Context) {
			broken := func() time.Time { panic("clock is broken") }
			lair := appzombielair.NewService(appzombielair.Deps{NowFn: broken})
			return zombielairhandler.NewHandler(zombielairhandler.Deps{Logger: l, Lair: lair, Runs: dungeonrun.NewService(nil)}).Run
		},
	}
	for name, build := range loops {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core, logs := observer.New(zap.ErrorLevel)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ended := make(chan struct{})
			run := build(zap.New(core))
			go func() { defer close(ended); run(ctx) }()
			panics := func() int { return logs.FilterMessage("background job panicked, server keeps running").Len() }
			for deadline := time.Now().Add(20 * time.Second); panics() < 2; time.Sleep(50 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("loop stuck after %d panics", panics())
				}
			}
			cancel()
			select {
			case <-ended:
			case <-time.After(5 * time.Second):
				t.Fatal("loop does not stop with the server")
			}
		})
	}
}
