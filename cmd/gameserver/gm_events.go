// Wiring of the GM events: mall discount, start and end announcements, price refresh for players already online.
package main

import (
	"context"
	"time"

	appgmevent "mcgame-server/internal/application/gmevent"
	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/gamedata"
	configstore "mcgame-server/internal/infrastructure/config/store"
	"mcgame-server/internal/infrastructure/rtmp"
	shophandler "mcgame-server/internal/presentation/rtmp/handlers/shop"
	"mcgame-server/pkg/gametime"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const gmEventTick = 5 * time.Second

func startGMEvents(ctx context.Context, log *zap.Logger, store *configstore.Store, gd *gamedata.Manager, server *rtmp.Server) {
	appshop.SetEventDiscount(gd, func() int { return store.EventEffects().ShopDiscount })
	announcer := &appgmevent.Announcer{
		Events: store.GMEvents,
		Say: func(text string) {
			log.Info("gm event", zap.String("text", text))
			server.BroadcastToAll("onSystemMidMsg", text)
		},
		PushPrices: func() {
			for _, batch := range shophandler.ShopConfigBatches(gd) {
				server.BroadcastToAll("onGetShopConfig", batch)
			}
		},
	}
	announcer.Tick(gametime.Now())
	go guard.Every(ctx, log, "gm events", gmEventTick, func() { announcer.Tick(gametime.Now()) })
}
