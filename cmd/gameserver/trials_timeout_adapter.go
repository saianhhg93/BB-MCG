// Trials timeout adapter bridging online RTMP connections on Trials maps to LifecycleScheduler.
package main

import (
	"context"
	"time"

	appinstance "mcgame-server/internal/application/instance"
	appstagerun "mcgame-server/internal/application/stagerun"
	"mcgame-server/internal/infrastructure/rtmp"
)

type trialsTimeoutAdapter struct {
	svc        *appinstance.Service
	rtmpServer *rtmp.Server
	inBattle   func(int64) bool
}

func (a *trialsTimeoutAdapter) ExpireTimedOutRuns(ctx context.Context, now time.Time) []int64 {
	if a == nil || a.svc == nil || a.rtmpServer == nil {
		return nil
	}
	var candidates []int64
	for _, idStr := range a.rtmpServer.GetOnlineCharacterIDs() {
		conn := a.rtmpServer.GetConnectionByCharacterID(idStr)
		if conn == nil {
			continue
		}
		mapID, cid := conn.GetSceneInfo()
		if cid > 0 && appstagerun.IsTrialsMap(mapID) {
			candidates = append(candidates, cid)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return a.svc.ExpireTimedOutTrialsRuns(ctx, candidates, a.inBattle, now)
}
