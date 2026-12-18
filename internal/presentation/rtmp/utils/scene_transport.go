// Shared scene transport helper for activity and instance RTMP handlers,
// routing map changes through SceneTransporter / onSceneEnter instead of onChangeScene.
package utils

import "mcgame-server/internal/infrastructure/rtmp"

type SceneTransporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

func TransportToScene(ctx *rtmp.RPCContext, transporter SceneTransporter, sceneManager *rtmp.SceneManager, charID int64, mapID, x, y int) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	if transporter != nil && transporter.TransportPlayer(charID, mapID, x, y) {
		return
	}
	oldMap, _ := ctx.Connection.GetSceneInfo()
	chID := ctx.Connection.GetChannelID()
	if sceneManager != nil && oldMap != mapID {
		if oldMap > 0 {
			sceneManager.BroadcastToScene(chID, oldMap, ctx.Connection.ID, "onCharLeaveScene", charID)
			sceneManager.MoveToScene(chID, oldMap, mapID, ctx.Connection)
		} else {
			sceneManager.AddToScene(chID, mapID, ctx.Connection)
		}
	}
	ctx.Connection.SetSceneInfo(mapID, charID)
	_ = ctx.Connection.SendCallback("onSceneEnter", mapID, x, y, -1)
}
