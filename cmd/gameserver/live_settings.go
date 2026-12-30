// Connects the dashboard switches and the game data editors to the running server.
package main

import (
	"context"
	"time"

	appbossloot "mcgame-server/internal/application/bossloot"
	appheiyaoshi "mcgame-server/internal/application/heiyaoshi"
	appsb "mcgame-server/internal/application/scheduleboss"
	"mcgame-server/internal/gamedata"
	configstore "mcgame-server/internal/infrastructure/config/store"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	shophandler "mcgame-server/internal/presentation/rtmp/handlers/shop"

	"go.uber.org/zap"
)

const (
	gameDataReloadLimit = time.Minute
	featurePK           = "pk"
	featureMarriage     = "marriage"
)

type liveData struct {
	log      *zap.Logger
	gameData *gamedata.Manager
	bossLoot *appbossloot.Service
	bosses   *appsb.ConfigCache
	bossRepo *postgres.ScheduleBossConfigRepository
	server   *rtmp.Server
}

func (d liveData) refreshCopies() {
	ctx, cancel := context.WithTimeout(context.Background(), gameDataReloadLimit)
	defer cancel()
	if err := appheiyaoshi.InitFromGameData(d.gameData); err != nil {
		d.log.Warn("heiyaoshi not refreshed", zap.Error(err))
	}
	if err := d.bossLoot.Load(ctx); err != nil {
		d.log.Warn("boss loot not refreshed", zap.Error(err))
	}
	if d.bosses != nil {
		if configs, err := d.bossRepo.List(ctx); err != nil {
			d.log.Warn("schedule bosses not refreshed", zap.Error(err))
		} else {
			d.bosses.Replace(configs)
		}
	}
	for _, batch := range shophandler.ShopConfigBatches(d.gameData) {
		d.server.BroadcastToAll("onGetShopConfig", batch)
	}
}

func (d liveData) reload() {
	ctx, cancel := context.WithTimeout(context.Background(), gameDataReloadLimit)
	defer cancel()
	if _, _, err := d.gameData.ReloadAll(ctx); err != nil {
		d.log.Error("game data not reloaded after an edit", zap.Error(err))
		return
	}
	d.refreshCopies()
}

func featureSwitch(store *configstore.Store, name string) func() bool {
	return func() bool { return store.FeatureEnabled(name) }
}
