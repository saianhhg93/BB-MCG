// Clicks on NPCs that exist only in one run: the clicked id must be a copy standing on this map in the player's own run.
package npc

import (
	"context"
	"errors"
	"fmt"

	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const msgSpawnGone = "Mục tiêu này không còn ở đây."

type dungeonRewardFlusher interface {
	FlushPendingForChar(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, sendCallbacks bool) (bool, string)
}

func (h *Handler) resolveDungeonSpawn(ctx *rtmp.RPCContext, charID int64, clickedID int) (int, *dungeonrun.Spawn, bool) {
	if dungeonrun.IsSpawnTemplate(clickedID) {
		h.dungeonNote(ctx, msgSpawnGone)
		return 0, nil, false
	}
	if !dungeonrun.IsSpawnID(clickedID) {
		return clickedID, nil, true
	}
	if h.dungeonRuns != nil {
		if spawn, ok := h.dungeonRuns.FindSpawn(charID, h.currentMap(ctx, charID), clickedID); ok {
			return spawn.NPCID, &spawn, true
		}
	}
	h.dungeonNote(ctx, msgSpawnGone)
	return 0, nil, false
}

func (h *Handler) collectDungeonSpawn(ctx *rtmp.RPCContext, act dungeonAction) {
	if act.spawn == nil {
		h.dungeonNote(ctx, msgSpawnGone)
		return
	}
	total, err := h.dungeonRuns.Collect(ctx.Context, act.run.ID, act.rule, *act.spawn)
	if errors.Is(err, dungeonrun.ErrSpawnGone) {
		h.dungeonNote(ctx, msgSpawnGone)
		return
	}
	if err != nil {
		h.logger.Error("dungeon collect not saved", zap.Int64("run_id", act.run.ID), zap.Int("npc_id", act.npcID), zap.Error(err))
		h.dungeonNote(ctx, "Không thể lưu tiến độ phó bản, vui lòng thử lại.")
		return
	}
	h.tellDungeonGroup(ctx, act, fmt.Sprintf("%s: %d/%d.", act.rule.ItemName, total, act.rule.Required))
	if total >= act.rule.Required {
		h.tellDungeonGroup(ctx, act, act.rule.Done)
	}
}

func (h *Handler) tellDungeonGroup(ctx *rtmp.RPCContext, act dungeonAction, msg string) {
	if msg == "" {
		return
	}
	for _, id := range act.run.ActiveMemberIDs() {
		if conn := h.connectionOf(ctx, id, act.charID); conn != nil {
			_ = conn.SendCallback("onSystemMidMsg", msg)
		}
	}
}

func (h *Handler) describeDungeonGoal(ctx *rtmp.RPCContext, act dungeonAction) {
	msg := act.rule.Done
	if !act.run.Progress.Done(act.npcID) {
		msg = fmt.Sprintf("%s: %d/%d. %s", act.rule.ItemName, act.run.Progress.Wins[act.npcID], act.rule.Required, act.rule.Missing)
	}
	_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, msg)
}

func (h *Handler) settleOwedItems(ctx *rtmp.RPCContext, charID int64) {
	flusher, ok := h.dungeonChests.(dungeonRewardFlusher)
	if !ok || h.charService == nil {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	if full, notice := flusher.FlushPendingForChar(ctx.Context, ctx.Connection, char, true); full {
		h.dungeonNote(ctx, notice)
	}
}
