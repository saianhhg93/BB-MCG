// Dungeon run channel-switch guard: switching to another channel exits the active run to safe map first.
package auth

import (
	"context"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"
)

type DungeonLineLeaveHook interface {
	EvictForChannelChange(ctx context.Context, conn *rtmp.Connection, charID int64) (evicted bool, newMapID int, newX int, newY int)
}

func (h *Handler) SetDungeonLineLeaveHook(hook DungeonLineLeaveHook) {
	h.dungeonLineLeave = hook
}

func (h *Handler) leaveDungeonBeforeChannelChange(ctx *rtmp.RPCContext, oldChannelID, newLineID, mapID int, charID int64) int {
	if h == nil || h.dungeonLineLeave == nil || ctx == nil || ctx.Connection == nil {
		return mapID
	}
	if oldChannelID == newLineID || charID <= 0 {
		return mapID
	}
	if ctx.Connection.GetInstanceRunID() <= 0 && !dungeonrun.IsDungeonMap(mapID) {
		return mapID
	}
	evicted, newMapID, _, _ := h.dungeonLineLeave.EvictForChannelChange(ctx.Context, ctx.Connection, charID)
	if evicted && newMapID > 0 {
		return newMapID
	}
	return mapID
}
