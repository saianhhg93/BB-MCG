// Routing of clicks and script choices to the gates, battles and actions that dungeons declare.
package npc

import (
	"context"
	"strconv"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const (
	dungeonConfirmPrefix = "dungeon_confirm_"
	dungeonFightPrefix   = "dungeon_fight_"
	dungeonKeyPrefix     = "dungeon_key_"
	dungeonTryPrefix     = "dungeon_try_"

	npcStateAcceptable = 102
	npcStateReturnable = 104
)

func (h *Handler) tryHandleDungeonClick(ctx *rtmp.RPCContext, charID int64, npcID int, spawn *dungeonrun.Spawn) (bool, interface{}, error) {
	if runner := h.runnerOf(spawn); runner != nil {
		return true, runner.ClickSpawn(ctx, charID, *spawn), nil
	}
	if spec, action, ok := dungeonrun.ActionByNPC(npcID); ok && action.Kind == dungeonrun.ActionTalk {
		resp, err := h.talkToDungeonSpawn(ctx, charID, npcID, spec, action, spawn)
		return true, resp, err
	}
	if handled, resp, err := h.tryHandleDungeonBattleClick(ctx, charID, npcID, spawn); handled || err != nil {
		return true, resp, err
	}
	if spec, gate, ok := dungeonrun.GateByNPC(npcID); ok {
		return true, nil, h.clickDungeonGate(ctx, charID, spec, gate, false)
	}
	if spec, action, ok := dungeonrun.ActionByNPC(npcID); ok && action.Kind != dungeonrun.ActionQuestShard {
		return true, nil, h.clickDungeonAction(ctx, charID, npcID, spec, action, spawn)
	}
	if h.dungeonRuns != nil {
		if _, hidden := h.dungeonRuns.HiddenNPCs(charID, h.currentMap(ctx, charID))[npcID]; hidden {
			h.dungeonNote(ctx, "Hãy đánh bại tất cả thủ lĩnh trước.")
			return true, nil, nil
		}
	}
	return false, nil, nil
}

func (h *Handler) handleDungeonScript(ctx *rtmp.RPCContext, charID int64, funcID string) (bool, error) {
	for _, runner := range h.spawnRunners {
		if runner.RunScript(ctx, charID, funcID) {
			return true, nil
		}
	}
	for prefix, confirmed := range map[string]bool{dungeonConfirmPrefix: true, dungeonLevelPrefix: false} {
		rest, ok := strings.CutPrefix(funcID, prefix)
		if !ok {
			continue
		}
		npcPart, raw, _ := strings.Cut(rest, "_")
		npcID, err := strconv.Atoi(npcPart)
		key, difficulty := splitDungeonKey(raw)
		spec, found := dungeonrun.SpecByKey(key)
		if err != nil || !found || h.dungeonRuns == nil {
			return true, nil
		}
		if door := findInstanceDoorByKey(key); door != nil && door.RequiredMap > 0 && h.currentMap(ctx, charID) != door.RequiredMap {
			return true, nil
		}
		return true, h.enterDungeonAt(ctx, charID, npcID, spec, difficulty, confirmed)
	}
	if strings.HasPrefix(funcID, dungeonFightPrefix) {
		spec, rule, ok := dungeonrun.BattleByNPC(parseTrailingNPCID(funcID, dungeonFightPrefix, 0))
		if !ok || dungeonrun.IsSpawnTemplate(rule.NPCID) {
			return true, nil
		}
		_, err := h.startDungeonBattle(ctx, charID, spec, rule, nil)
		return true, err
	}
	if strings.HasPrefix(funcID, dungeonQuizPrefix) {
		h.answerDungeonQuestion(ctx, charID, funcID)
		return true, nil
	}
	for prefix, open := range map[string]func(dungeonrun.DungeonSpec, dungeonrun.GateRule) error{
		dungeonTryPrefix: func(spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule) error {
			return h.clickDungeonGate(ctx, charID, spec, gate, true)
		},
		dungeonKeyPrefix: func(spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule) error {
			return h.openGateWithKey(ctx, charID, spec, gate)
		},
	} {
		if !strings.HasPrefix(funcID, prefix) {
			continue
		}
		spec, gate, ok := dungeonrun.GateByNPC(parseTrailingNPCID(funcID, prefix, 0))
		if !ok || dungeonrun.IsSpawnTemplate(gate.GateID) {
			return true, nil
		}
		return true, open(spec, gate)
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

func (h *Handler) gateRun(ctx *rtmp.RPCContext, charID int64, spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule) (*dungeonrun.Run, bool) {
	if h.currentMap(ctx, charID) != gate.MapID {
		h.dungeonNote(ctx, "Bạn không đứng cùng bản đồ với cổng này.")
		return nil, false
	}
	if h.dungeonRuns == nil {
		h.dungeonNote(ctx, "Hệ thống phiên phó bản chưa sẵn sàng.")
		return nil, false
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(charID)
	if !ok || run.Dungeon != spec.Key {
		h.dungeonNote(ctx, "Bạn không thuộc phiên phó bản hợp lệ.")
		return nil, false
	}
	if ctx.Connection.IsInBattle() {
		h.dungeonNote(ctx, "Bạn đang trong trận đấu.")
		return nil, false
	}
	return run, true
}

func (h *Handler) clickDungeonGate(ctx *rtmp.RPCContext, charID int64, spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule, skipKey bool) error {
	run, ok := h.gateRun(ctx, charID, spec, gate)
	if !ok {
		return nil
	}
	if !skipKey && gate.KeyItemID > 0 && !run.Progress.OpenedGates[gate.GateID] && h.offerGateKey(ctx, charID, gate) {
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
	if gate.Landing != nil {
		return h.jumpDungeonParty(ctx, charID, spec, gate)
	}
	return h.teleportToMap(ctx, charID, gate.ToMap)
}

func (h *Handler) offerGateKey(ctx *rtmp.RPCContext, charID int64, gate dungeonrun.GateRule) bool {
	if h.itemService == nil {
		return false
	}
	if has, err := h.hasBagTicket(ctx.Context, charID, gate.KeyItemID); err != nil || !has {
		return false
	}
	options := []map[string]interface{}{
		{"label": "Dùng " + gate.KeyItemName, "func": dungeonKeyPrefix + strconv.Itoa(gate.GateID)},
		{"label": "Đi thử không dùng chìa", "func": dungeonTryPrefix + strconv.Itoa(gate.GateID)},
		{"label": "Ở lại", "func": "inst_door_close_" + strconv.Itoa(gate.GateID)},
	}
	content := "Chỉ một trong các cổng của tầng này dẫn tới tầng tiếp theo. Dùng [" + gate.KeyItemName + "] thì chắc chắn qua được."
	if err := ctx.Connection.SendCallbackSync("onList", gate.GateID, h.npcDisplayName(gate.GateID), content, options); err != nil {
		h.logger.Error("Failed to send gate key onList", zap.Int("npc_id", gate.GateID), zap.Error(err))
	}
	return true
}

func (h *Handler) openGateWithKey(ctx *rtmp.RPCContext, charID int64, spec dungeonrun.DungeonSpec, gate dungeonrun.GateRule) error {
	run, ok := h.gateRun(ctx, charID, spec, gate)
	if !ok || gate.KeyItemID <= 0 || h.itemService == nil {
		return nil
	}
	if run.Progress.OpenedGates[gate.GateID] {
		return h.teleportToMap(ctx, charID, gate.ToMap)
	}
	ledger, err := h.takeTicketLedger(ctx.Context, charID, gate.KeyItemID)
	if err != nil {
		h.dungeonNote(ctx, "Bạn không có ["+gate.KeyItemName+"].")
		return nil
	}
	if err := h.teleportToMap(ctx, charID, gate.ToMap); err != nil {
		h.undoLedger(ctx, charID, ledger)
		return err
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, ledger.Drain())
	return nil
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
	x, y := h.sceneService.GetSafePoint(mapID)
	return h.relocateToPoint(ctx, characterID, mapID, x, y)
}

func (h *Handler) relocateToPoint(ctx *rtmp.RPCContext, characterID int64, mapID, x, y int) error {
	channelID := ctx.Connection.GetChannelID()
	h.sceneManager.BroadcastToScene(channelID, mapID, ctx.ConnID, "onCharLeaveScene", characterID)
	if err := h.moveCharacterToPoint(ctx, characterID, mapID, x, y); err != nil {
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

func (h *Handler) currentMap(ctx *rtmp.RPCContext, charID int64) int {
	if ctx.Connection != nil {
		if mapID, _ := ctx.Connection.GetSceneInfo(); mapID != 0 {
			return mapID
		}
	}
	if char, err := h.charService.GetByID(ctx.Context, charID); err == nil && char != nil {
		return char.MapID
	}
	return 0
}

func (h *Handler) connectionOf(ctx *rtmp.RPCContext, charID, ownerID int64) *rtmp.Connection {
	if charID == ownerID {
		return ctx.Connection
	}
	if h.rtmpServer == nil {
		return nil
	}
	return h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}
