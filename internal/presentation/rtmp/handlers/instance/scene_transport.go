// Open-sourced by BaoLT

// Scene transport helper for instance maps (Dota, Trials). Prefers the scene
// handler's TransportPlayer (same path as admin/world-boss transport); otherwise it
// moves the connection between scenes, broadcasts onCharLeaveScene to the old scene
// and sends onSceneEnter(mapID, x, y, -1), the callback both Flash and H5 implement.
package instance

import "mcgame-server/internal/infrastructure/rtmp"

type SceneTransporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

func (h *Handler) SetSceneTransporter(t SceneTransporter) {
	h.transporter = t
}

func (h *Handler) transportTo(ctx *rtmp.RPCContext, charID int64, oldMap, mapID, x, y int) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	if h.transporter != nil && h.transporter.TransportPlayer(charID, mapID, x, y) {
		return
	}
	chID := ctx.Connection.GetChannelID()
	if h.sceneManager != nil && oldMap != mapID {
		if oldMap > 0 {
			h.sceneManager.BroadcastToScene(chID, oldMap, ctx.Connection.ID, "onCharLeaveScene", charID)
			h.sceneManager.MoveToScene(chID, oldMap, mapID, ctx.Connection)
		} else {
			h.sceneManager.AddToScene(chID, mapID, ctx.Connection)
		}
	}
	ctx.Connection.SetSceneInfo(mapID, charID)
	_ = ctx.Connection.SendCallback("onSceneEnter", mapID, x, y, -1)
}
