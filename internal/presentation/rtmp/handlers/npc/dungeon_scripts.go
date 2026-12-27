// Routing of clicks and script choices to the gates, battles and actions that dungeons declare.
package npc

import (
	"context"
	"strconv"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	dungeonConfirmPrefix = "dungeon_confirm_"
	dungeonFightPrefix   = "dungeon_fight_"

	npcStateAcceptable = 102
	npcStateReturnable = 104
)

func (h *Handler) tryHandleDungeonClick(ctx *rtmp.RPCContext, charID int64, npcID int) (bool, interface{}, error) {
	if handled, resp, err := h.tryHandleDungeonBattleClick(ctx, charID, npcID); handled || err != nil {
		return true, resp, err
	}
	if spec, gate, ok := dungeonrun.GateByNPC(npcID); ok {
		return true, nil, h.clickDungeonGate(ctx, charID, spec, gate)
	}
	return false, nil, nil
}

func (h *Handler) handleDungeonScript(ctx *rtmp.RPCContext, charID int64, funcID string) (bool, error) {
	if rest, ok := strings.CutPrefix(funcID, dungeonConfirmPrefix); ok {
		npcPart, key, _ := strings.Cut(rest, "_")
		npcID, err := strconv.Atoi(npcPart)
		spec, found := dungeonrun.SpecByKey(key)
		if err != nil || !found || h.dungeonRuns == nil {
			return true, nil
		}
		return true, h.enterDungeon(ctx, charID, npcID, spec, true)
	}
	if strings.HasPrefix(funcID, dungeonFightPrefix) {
		spec, rule, ok := dungeonrun.BattleByNPC(parseTrailingNPCID(funcID, dungeonFightPrefix, 0))
		if !ok {
			return true, nil
		}
		_, err := h.startDungeonBattle(ctx, charID, spec, rule)
		return true, err
	}
	return false, nil
}

func (h *Handler) completedQuestLookup() dungeonrun.CompletedLookup {
	return func(c context.Context, leaderID int64) ([]int, error) {
		if h.questService == nil {
			return nil, dungeonrun.ErrRunNotFound
		}
		return h.questService.GetCompletedQuestIDs(c, leaderID)
	}
}

func (h *Handler) clickDungeonGate(ctx *rtmp.RPCContext, charID int64, spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule) error {
	if h.currentMap(ctx, charID) != gate.MapID {
		h.dungeonNote(ctx, "Bạn không đứng cùng bản đồ với cổng này.")
		return nil
	}
	if h.dungeonRuns == nil {
		h.dungeonNote(ctx, "Hệ thống phiên phó bản chưa sẵn sàng.")
		return nil
	}
	res := h.dungeonRuns.TryGate(ctx.Context, charID, gate.MapID, gate.GateID, h.completedQuestLookup())
	h.dungeonNote(ctx, res.Message)
	if res.Wrong {
		return h.returnToFloorStart(ctx, charID, gate.MapID)
	}
	if !res.Open {
		return nil
	}
	return h.teleportToMap(ctx, charID, gate.ToMap)
}

func (h *Handler) teleportToMap(ctx *rtmp.RPCContext, characterID int64, mapID int) error {
	oldRoomID, _ := ctx.Connection.GetSceneInfo()
	if err := h.moveCharacterToMap(ctx, characterID, mapID); err != nil {
		return err
	}
	if oldRoomID != 0 && oldRoomID != mapID {
		x, y := h.sceneService.GetSafePoint(mapID)
		h.groupTransportDeps().FollowLeaderToMap(ctx.Context, characterID, oldRoomID, mapID, x, y)
	}
	return nil
}

func (h *Handler) relocateOnMap(ctx *rtmp.RPCContext, characterID int64, mapID int) error {
	channelID := ctx.Connection.GetChannelID()
	h.sceneManager.BroadcastToScene(channelID, mapID, ctx.ConnID, "onCharLeaveScene", characterID)
	if err := h.moveCharacterToMap(ctx, characterID, mapID); err != nil {
		return err
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		return err
	}
	h.sceneManager.BroadcastToScene(channelID, mapID, ctx.ConnID, "onScenePlayerEntered", h.sceneService.GetCharacterForClient(char))
	return nil
}

func (h *Handler) returnToFloorStart(ctx *rtmp.RPCContext, charID int64, mapID int) error {
	run, ok := h.dungeonRuns.ActiveRunForChar(charID)
	if ok && run.LeaderID == charID {
		afk := h.afkMembers(ctx.Context, charID)
		for _, mid := range run.ActiveMemberIDs() {
			if mid == charID || afk[mid] {
				continue
			}
			conn := h.connectionOf(ctx, mid, charID)
			if conn == nil || conn.IsInBattle() {
				continue
			}
			if mMap, _ := conn.GetSceneInfo(); mMap != mapID {
				continue
			}
			mctx := &rtmp.RPCContext{Context: ctx.Context, ConnID: conn.ID, CharacterID: strconv.FormatInt(mid, 10), Connection: conn, Timestamp: ctx.Timestamp}
			if err := h.relocateOnMap(mctx, mid, mapID); err != nil {
				h.logger.Warn("dungeon member not returned to floor start", zap.Int64("char_id", mid), zap.Error(err))
			}
		}
	}
	return h.relocateOnMap(ctx, charID, mapID)
}
