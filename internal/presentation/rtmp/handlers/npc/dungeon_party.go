// Members of dungeons with a fixed leader: who fights and jumps together, and talks with NPCs that answer at random.
//
// The group may be split or rebuilt inside such a dungeon, so only the present group of the player acts with them.
package npc

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type VitalsChanger func(ctx context.Context, charID int64, change func(petID int64, hp, maxHP int) int) error

const msgGroupMemberOnly = "Hãy để trưởng nhóm dẫn đường, hoặc tạm rời nhóm để tự hành động."

func (h *Handler) SetVitalsChanger(fn VitalsChanger) {
	h.changeVitals = fn
}

func (h *Handler) dungeonParty(ctx context.Context, spec dungeonrun.DungeonSpec, charID int64, afk map[int64]bool) ([]int64, string) {
	if !spec.FixedLeader {
		return nil, ""
	}
	alone := []int64{charID}
	if h.groupService == nil || afk[charID] {
		return alone, ""
	}
	g, err := h.groupService.GetGroupByMember(ctx, charID)
	if err != nil {
		return nil, "Không thể kiểm tra trạng thái nhóm."
	}
	if g == nil {
		return alone, ""
	}
	if g.LeaderID != charID {
		return nil, msgGroupMemberOnly
	}
	for _, m := range g.Members {
		if m.CharID != charID && !m.AFK {
			alone = append(alone, m.CharID)
		}
	}
	return alone, ""
}

func keepParty(roster, party []int64) []int64 {
	if party == nil {
		return roster
	}
	return slices.DeleteFunc(roster, func(id int64) bool { return !slices.Contains(party, id) })
}

func (h *Handler) jumpDungeonParty(ctx *rtmp.RPCContext, charID int64, spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule) error {
	party, reason := h.dungeonParty(ctx.Context, spec, charID, h.afkMembers(ctx.Context, charID))
	if reason != "" {
		h.dungeonNote(ctx, reason)
		return nil
	}
	runID := ctx.Connection.GetInstanceRunID()
	for _, id := range party {
		conn := h.connectionOf(ctx, id, charID)
		if id == charID || conn == nil || conn.IsInBattle() || conn.GetInstanceRunID() != runID {
			continue
		}
		if mapID, _ := conn.GetSceneInfo(); mapID != gate.MapID {
			continue
		}
		member := &rtmp.RPCContext{Context: ctx.Context, ConnID: conn.ID, CharacterID: strconv.FormatInt(id, 10), Connection: conn, Timestamp: ctx.Timestamp}
		if err := h.relocateToPoint(member, id, gate.MapID, gate.Landing.X, gate.Landing.Y); err != nil {
			h.logger.Warn("dungeon member not taken through the portal", zap.Int64("char_id", id), zap.Error(err))
		}
	}
	return h.relocateToPoint(ctx, charID, gate.MapID, gate.Landing.X, gate.Landing.Y)
}

func (h *Handler) talkToDungeonSpawn(ctx *rtmp.RPCContext, charID int64, npcID int, spec dungeonrun.DungeonSpec, rule dungeonrun.ActionRule, spawn *dungeonrun.Spawn) (interface{}, error) {
	act, ok := h.openDungeonAction(ctx, charID, npcID, spec, rule, spawn)
	if !ok {
		return nil, nil
	}
	if spawn == nil {
		h.dungeonNote(ctx, msgSpawnGone)
		return nil, nil
	}
	outcome, total, err := h.dungeonRuns.Talk(ctx.Context, act.run.ID, rule, *spawn)
	if errors.Is(err, dungeonrun.ErrSpawnGone) {
		h.dungeonNote(ctx, msgSpawnGone)
		return nil, nil
	}
	if err != nil {
		h.logger.Error("dungeon talk not saved", zap.Int64("run_id", act.run.ID), zap.Int("npc_id", npcID), zap.Error(err))
		h.dungeonNote(ctx, "Không thể lưu tiến độ phó bản, vui lòng thử lại.")
		return nil, nil
	}
	switch outcome.Kind {
	case dungeonrun.TalkFight:
		h.dungeonNote(ctx, outcome.Text)
		return h.startDungeonBattle(ctx, charID, spec, spec.Battles[npcID], spawn)
	case dungeonrun.TalkGift:
		h.tellCollected(ctx, act, total)
	default:
		h.applyTalkVitals(ctx, charID, outcome)
	}
	return nil, nil
}

func (h *Handler) applyTalkVitals(ctx *rtmp.RPCContext, charID int64, outcome dungeonrun.TalkOutcome) {
	if h.changeVitals == nil {
		return
	}
	if err := h.changeVitals(ctx.Context, charID, func(petID int64, hp, maxHP int) int {
		if petID != 0 {
			return hp
		}
		return outcome.ChangeHP(hp, maxHP)
	}); err != nil {
		h.logger.Error("dungeon talk effect not saved", zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	h.dungeonNote(ctx, outcome.Text)
}

func (h *Handler) tellCollected(ctx *rtmp.RPCContext, act dungeonAction, total int) {
	h.tellDungeonGroup(ctx, act, fmt.Sprintf("%s: %d/%d.", act.rule.ItemName, total, act.rule.Required))
	if total >= act.rule.Required {
		h.tellDungeonGroup(ctx, act, act.rule.Done)
	}
}
