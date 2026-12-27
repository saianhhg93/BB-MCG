// Dungeon run eviction and leadership transfer hooks for group leave, kick, and leader-change events.
package group

import (
	"context"

	domaingroup "mcgame-server/internal/domain/group"
)

type DungeonGroupHooks interface {
	OnGroupMemberRemoved(ctx context.Context, charID int64, reason string)
	OnGroupLeaderChanged(ctx context.Context, oldLeaderID, newLeaderID int64)
}

func (h *Handler) SetDungeonGroupHooks(hooks DungeonGroupHooks) {
	h.dungeonHooks = hooks
}

func (h *Handler) notifyDungeonMemberLeft(ctx context.Context, charID int64, reason string) {
	if h == nil || h.dungeonHooks == nil || charID <= 0 {
		return
	}
	h.dungeonHooks.OnGroupMemberRemoved(ctx, charID, reason)
}

func (h *Handler) notifyDungeonLeaderChanged(ctx context.Context, oldLeaderID, newLeaderID int64) {
	if h == nil || h.dungeonHooks == nil || oldLeaderID <= 0 || newLeaderID <= 0 {
		return
	}
	h.dungeonHooks.OnGroupLeaderChanged(ctx, oldLeaderID, newLeaderID)
}

func (h *Handler) notifyDungeonDisbandExceptSurvivor(ctx context.Context, oldGroup *domaingroup.Group, leavingCharID int64, reason string) {
	if h == nil || h.dungeonHooks == nil || oldGroup == nil {
		return
	}
	if len(oldGroup.Members) <= 2 {
		h.dungeonHooks.OnGroupMemberRemoved(ctx, leavingCharID, reason)
		return
	}
	for _, m := range oldGroup.Members {
		h.dungeonHooks.OnGroupMemberRemoved(ctx, m.CharID, reason)
	}
}
