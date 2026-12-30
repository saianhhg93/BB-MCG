// Dungeon entry/floor-jump guards for ToMovable and SceneChange.
package scene

import (
	"context"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/domain/demonhall"
	"mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
)

type DungeonGateChecker interface {
	CheckAndUnlockGate(ctx context.Context, charID int64, currentMapID, gateID int, completedLookup func(context.Context, int64) ([]int, error)) (bool, string)
}

func (h *Handler) SetDungeonRuns(checker DungeonGateChecker) {
	h.dungeonGates = checker
}

func (h *Handler) rejectDungeonToMovable(ctx *rtmp.RPCContext, oldRoomID, targetMapID int) (map[string]interface{}, bool) {
	if oldRoomID == targetMapID || !dungeonrun.IsDungeonMap(targetMapID) && !demonhall.Sealed(targetMapID) && !guildwar.Sealed(targetMapID) && !treasurehunt.Sealed(targetMapID) {
		return nil, false
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể dịch chuyển trực tiếp vào hoặc nhảy tầng phó bản.")
	}
	return map[string]interface{}{
		"success": false,
		"error":   "Cannot teleport directly into or between dungeon maps",
	}, true
}

func (h *Handler) checkDungeonSceneChange(ctx *rtmp.RPCContext, characterID int64, currentMapID, gateID int) bool {
	if !dungeonrun.IsDungeonMap(currentMapID) {
		return true
	}
	if h.dungeonGates == nil {
		if ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể xác minh trạng thái phiên phó bản.")
		}
		return false
	}
	lookup := func(c context.Context, leaderID int64) ([]int, error) {
		if h.questService == nil {
			return nil, dungeonrun.ErrRunNotFound
		}
		return h.questService.GetCompletedQuestIDs(c, leaderID)
	}
	allowed, reason := h.dungeonGates.CheckAndUnlockGate(ctx.Context, characterID, currentMapID, gateID, lookup)
	if !allowed && ctx != nil && ctx.Connection != nil {
		if reason == "" {
			reason = "Cổng này chưa được mở."
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", reason)
	}
	return allowed
}
