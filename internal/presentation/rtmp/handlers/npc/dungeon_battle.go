// Battle entry for every NPC a dungeon declares as a battle: run and leader checks, roster, re-fight rules, stat scaling.
package npc

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) dungeonNote(ctx *rtmp.RPCContext, msg string) {
	if ctx.Connection != nil && msg != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
	}
}

func (h *Handler) tryHandleDungeonBattleClick(ctx *rtmp.RPCContext, characterID int64, npcID int, spawn *dungeonrun.Spawn) (bool, interface{}, error) {
	spec, rule, ok := dungeonrun.BattleByNPC(npcID)
	if !ok {
		return false, nil, nil
	}
	if rule.QuestNPC && h.currentMap(ctx, characterID) == rule.MapID {
		return h.clickDungeonQuestBoss(ctx, characterID, spec, rule)
	}
	resp, err := h.startDungeonBattle(ctx, characterID, spec, rule, spawn)
	return true, resp, err
}

func (h *Handler) startDungeonBattle(ctx *rtmp.RPCContext, characterID int64, spec dungeonrun.DungeonSpec, rule dungeonrun.BattleRule, spawn *dungeonrun.Spawn) (interface{}, error) {
	if h.currentMap(ctx, characterID) != rule.MapID {
		h.dungeonNote(ctx, "Bạn không đứng cùng bản đồ với mục tiêu này.")
		return nil, nil
	}
	if h.dungeonRuns == nil || h.combatService == nil || h.stageCombat == nil {
		h.dungeonNote(ctx, "Hệ thống chiến đấu phó bản chưa sẵn sàng.")
		return nil, nil
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(characterID)
	if !ok || run == nil || run.Dungeon != spec.Key {
		h.dungeonNote(ctx, fmt.Sprintf("Bạn cần ở trong phiên %s để khiêu chiến.", spec.Name))
		return nil, nil
	}
	if run.LeaderID != characterID && !rule.AnyMember {
		h.dungeonNote(ctx, "Chỉ trưởng nhóm mới có thể phát động trận đấu này.")
		return nil, nil
	}
	if ctx.Connection == nil || ctx.Connection.IsInBattle() {
		h.dungeonNote(ctx, "Bạn đang trong trận đấu, không thể khiêu chiến.")
		return nil, nil
	}
	afk := h.afkMembers(ctx.Context, characterID)
	if afk[characterID] && !rule.AnyMember {
		h.dungeonNote(ctx, "Bạn đang tạm rời nhóm, không thể khiêu chiến.")
		return nil, nil
	}
	if h.charService != nil {
		leaderChar, lErr := h.charService.GetByID(ctx.Context, characterID)
		if lErr != nil || leaderChar == nil {
			h.dungeonNote(ctx, "Không thể kiểm tra trạng thái nhân vật.")
			return nil, nil
		}
		if leaderChar.CurrentHP <= 0 {
			h.dungeonNote(ctx, "Bạn đã hết máu, hãy hồi phục trước khi khiêu chiến.")
			return nil, nil
		}
	}
	party, reason := h.dungeonParty(ctx.Context, spec, characterID, afk)
	if reason != "" {
		h.dungeonNote(ctx, reason)
		return nil, nil
	}
	delete(afk, characterID)
	roster := keepParty(h.dungeonRoster(ctx, run, characterID, rule.MapID, afk), party)
	if len(roster) == 0 {
		h.dungeonNote(ctx, "Không có thành viên nào đủ điều kiện vào trận.")
		return nil, nil
	}
	if reason := h.dungeonBattleBlocked(ctx.Context, run, rule, roster); reason != "" {
		h.dungeonNote(ctx, reason)
		return nil, nil
	}

	enemyTemplates, err := h.dungeonFormation(ctx.Context, characterID, spec, rule, run)
	if err != nil || len(enemyTemplates) == 0 {
		if err != nil {
			h.logger.Warn("dungeon build templates failed", zap.Int("npc_id", rule.NPCID), zap.Error(err))
		}
		h.dungeonNote(ctx, "Không thể khởi tạo đội hình quái.")
		return nil, nil
	}
	bossCtx := &combatdomain.BossContext{
		BossNID:       rule.NPCID,
		Source:        "stage",
		StageKey:      spec.StageKey,
		InstanceRunID: run.ID,
	}
	if spawn != nil {
		bossCtx.SpawnSlot = spawn.Slot
	}
	battle, startErr := h.stageCombat.StartStageBattle(ctx.Context, roster, rule.MapID, ctx.Connection.GetChannelID(), enemyTemplates, ctx.Connection.IsPlayerInFront(), bossCtx)
	if startErr != nil {
		return rtmp.ErrorToResponse(startErr), nil
	}
	return map[string]interface{}{
		"success":    true,
		"battleId":   battle.ID,
		"battleData": battle.ToDTO(),
	}, nil
}

func (h *Handler) dungeonFormation(ctx context.Context, characterID int64, spec dungeonrun.DungeonSpec, rule dungeonrun.BattleRule, run *dungeonrun.Run) ([]appcombat.NPCTemplateData, error) {
	if rule.Rank != dungeonrun.RankFromData {
		if h.gameData == nil {
			return nil, fmt.Errorf("npc %d: game data is not loaded", rule.NPCID)
		}
		templates, err := dungeonrun.BuildRankedFormation(h.gameData, spec, rule, run.Difficulty)
		return dungeonrun.WeakenFormation(templates, rule.WeakenPct(&run.Progress)), err
	}
	templates, _, err := h.combatService.BuildNPCTemplatesForCharacter(ctx, characterID, rule.NPCID)
	return dungeonrun.ApplyEncounterScale(rule.NPCID, templates), err
}

func (h *Handler) afkMembers(ctx context.Context, characterID int64) map[int64]bool {
	afk := map[int64]bool{}
	if h.groupService == nil {
		return afk
	}
	if g, err := h.groupService.GetGroupByMember(ctx, characterID); err == nil && g != nil {
		for _, m := range g.Members {
			if m.AFK {
				afk[m.CharID] = true
			}
		}
	}
	return afk
}

func (h *Handler) dungeonRoster(ctx *rtmp.RPCContext, run *dungeonrun.Run, leaderID int64, mapID int, afk map[int64]bool) []int64 {
	active := make([]*dungeonrun.Member, 0, len(run.Members))
	for _, m := range run.Members {
		if m != nil && m.Status == dungeonrun.MemberStatusIn && !afk[m.CharacterID] {
			active = append(active, m)
		}
	}
	sort.Slice(active, func(i, j int) bool {
		if (active[i].CharacterID == leaderID) != (active[j].CharacterID == leaderID) {
			return active[i].CharacterID == leaderID
		}
		return active[i].JoinOrder < active[j].JoinOrder
	})
	roster := make([]int64, 0, len(active))
	for _, member := range active {
		mid := member.CharacterID
		conn := h.connectionOf(ctx, mid, leaderID)
		if conn == nil || conn.IsInBattle() {
			continue
		}
		if mMap, _ := conn.GetSceneInfo(); mMap != mapID {
			continue
		}
		if h.charService != nil {
			if ch, err := h.charService.GetByID(ctx.Context, mid); err == nil && ch != nil && ch.CurrentHP <= 0 {
				continue
			}
		}
		roster = append(roster, mid)
	}
	return roster
}

func (h *Handler) dungeonBattleBlocked(ctx context.Context, run *dungeonrun.Run, rule dungeonrun.BattleRule, roster []int64) string {
	if rule.Treasure {
		if run.Progress.KilledTreasures[rule.NPCID] {
			return "Bồi Táng Phẩm này đã bị tiêu diệt trong phiên hiện tại."
		}
		return ""
	}
	if !run.Progress.AllDone(rule.Needs) {
		if rule.Hint != "" {
			return rule.Hint
		}
		return "Mục tiêu này chưa xuất hiện, hãy hạ các thủ lĩnh trước nó."
	}
	if run.Progress.KilledBosses[rule.NPCID] {
		if h.rosterMayRefight(ctx, run, rule, roster) {
			return ""
		}
		return "Boss này đã bị đánh bại trong phiên hiện tại."
	}
	switch rule.Start {
	case dungeonrun.StartIfRosterDoing:
		if !slices.ContainsFunc(roster, func(id int64) bool { return h.isDoingQuest(ctx, id, rule.QuestID) }) {
			return "Chưa có ai trong đội nhận nhiệm vụ của thủ lĩnh này."
		}
	case dungeonrun.StartIfLeaderDoingOrDone:
		if !h.isDoingQuest(ctx, run.LeaderID, rule.QuestID) && !h.finishedQuestToday(ctx, run.LeaderID, rule.QuestID) {
			return "Trưởng nhóm cần nhận nhiệm vụ của thủ lĩnh này trước."
		}
	}
	return ""
}

func (h *Handler) rosterMayRefight(ctx context.Context, run *dungeonrun.Run, rule dungeonrun.BattleRule, roster []int64) bool {
	for _, id := range roster {
		if run.Progress.Owes(rule.NPCID, id) {
			return true
		}
		if rule.RefightItem > 0 && h.isDoingQuest(ctx, id, rule.QuestID) {
			if have, err := h.countBagItem(ctx, id, rule.RefightItem); err == nil && have < rule.RefightQty {
				return true
			}
		}
	}
	return h.rosterNeedsBossQuestKill(ctx, roster, rule.QuestID, rule.CreatureID)
}

func (h *Handler) rosterNeedsBossQuestKill(ctx context.Context, roster []int64, questID, creatureID int) bool {
	if h.questService == nil || questID <= 0 || creatureID <= 0 {
		return false
	}
	for _, cid := range roster {
		qp, err := h.questService.GetQuestProgress(ctx, cid, questID)
		if err != nil || qp == nil || qp.Status != 0 {
			continue
		}
		if len(qp.Objectives) == 0 {
			if !qp.IsComplete() {
				return true
			}
			continue
		}
		for _, obj := range qp.Objectives {
			if obj.Target == creatureID && obj.Current < obj.Required {
				return true
			}
		}
	}
	return false
}

func (h *Handler) isDoingQuest(ctx context.Context, charID int64, questID int) bool {
	if h.questService == nil || questID <= 0 {
		return false
	}
	qp, err := h.questService.GetQuestProgress(ctx, charID, questID)
	return err == nil && qp != nil && qp.Status == 0
}

func (h *Handler) finishedQuestToday(ctx context.Context, charID int64, questID int) bool {
	if h.questService == nil {
		return false
	}
	ids, err := h.questService.GetCompletedQuestIDs(ctx, charID)
	return err == nil && slices.Contains(ids, questID)
}

func (h *Handler) clickDungeonQuestBoss(ctx *rtmp.RPCContext, characterID int64, spec dungeonrun.DungeonSpec, rule dungeonrun.BattleRule) (bool, interface{}, error) {
	questReady := h.buildNPCInteractionData(ctx.Context, characterID, rule.NPCID).npcState
	hasDialog := questReady == npcStateAcceptable || questReady == npcStateReturnable
	canFight := false
	if h.dungeonRuns != nil {
		if run, ok := h.dungeonRuns.ActiveRunForChar(characterID); ok && run.Dungeon == spec.Key && run.LeaderID == characterID {
			roster := h.dungeonRoster(ctx, run, characterID, rule.MapID, h.afkMembers(ctx.Context, characterID))
			canFight = len(roster) > 0 && h.dungeonBattleBlocked(ctx.Context, run, rule, roster) == ""
		}
	}
	if hasDialog && canFight {
		name := h.npcDisplayName(rule.NPCID)
		options := []map[string]interface{}{
			{"label": "Khiêu chiến", "func": fmt.Sprintf("%s%d", dungeonFightPrefix, rule.NPCID)},
			{"label": "Nhiệm vụ", "func": npcInteractionFuncID(rule.NPCID)},
		}
		if err := ctx.Connection.SendCallbackSync("onList", rule.NPCID, name, "Ngươi đến đây để làm gì?", options); err != nil {
			h.logger.Error("Failed to send dungeon boss onList", zap.Int("npc_id", rule.NPCID), zap.Error(err))
		}
		return true, nil, nil
	}
	if hasDialog || !h.isDoingQuest(ctx.Context, characterID, rule.QuestID) && !canFight {
		h.sendOpenNPCInteraction(ctx, characterID, rule.NPCID)
		return true, nil, nil
	}
	resp, err := h.startDungeonBattle(ctx, characterID, spec, rule, nil)
	return true, resp, err
}

func (h *Handler) npcDisplayName(npcID int) string {
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
			return npc.Name
		}
	}
	return "NPC " + strconv.Itoa(npcID)
}
