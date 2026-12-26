package npc

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

var bossQuestOverrideIDs = map[int]bool{
	1940:  true,
	1943:  true,
	1945:  true,
	1947:  true,
	4549:  true,
	4589:  true,
	4595:  true,
	4606:  true,
	4618:  true,
	4635:  true,
	4740:  true,
	4772:  true,
	5315:  true,
	31526: true,
	31592: true,
	31593: true,
	31595: true,
	31607: true,
	31609: true,
	50329: true,
	50330: true,
	50331: true,
	50376: true,
}

type bossQuestMatch struct {
	questID     int
	questName   string
	creatureIDs []int
}

func (h *Handler) eligibleBossQuestsForNPC(ctx context.Context, characterID int64, npcID int) []bossQuestMatch {
	if h.questService == nil || h.gameData == nil || npcID <= 0 {
		return nil
	}
	activeQuests, err := h.questService.GetActiveQuests(ctx, characterID)
	if err != nil || len(activeQuests) == 0 {
		return nil
	}
	matches := make([]bossQuestMatch, 0)
	for _, progress := range activeQuests {
		if progress == nil || !bossQuestOverrideIDs[progress.QuestID] {
			continue
		}
		qTpl := h.gameData.GetQuest(progress.QuestID)
		if qTpl == nil {
			continue
		}
		if int(qTpl.StartNPC) != npcID && int(qTpl.FinishNPC) != npcID {
			continue
		}
		targets, sawKill := incompleteKillObjectiveTargets(progress.Objectives)
		if len(targets) == 0 {
			if sawKill {
				continue
			}
			for _, req := range h.gameData.GetQuestRequire(progress.QuestID) {
				if int(req.Kind) == 2 && int(req.ItemID) > 0 {
					targets = append(targets, int(req.ItemID))
				}
			}
		}
		if len(targets) == 0 {
			continue
		}
		matches = append(matches, bossQuestMatch{
			questID:     progress.QuestID,
			questName:   qTpl.Name,
			creatureIDs: targets,
		})
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].questID < matches[j].questID
	})
	return matches
}

func (h *Handler) tryHandleBossQuestOverrideClick(ctx *rtmp.RPCContext, characterID int64, npcID int) (bool, interface{}, error) {
	if h.combatService == nil || h.questService == nil || h.gameData == nil {
		return false, nil, nil
	}
	npcTpl := h.gameData.GetNPC(npcID)
	if npcTpl == nil {
		return false, nil, nil
	}
	matches := h.eligibleBossQuestsForNPC(ctx.Context, characterID, npcID)
	if len(matches) == 0 {
		return false, nil, nil
	}
	if isQuestBattleNPCType(creature.NPCType(npcTpl.Type)) {
		m := matches[0]
		return h.startQuestBattleForQuest(ctx, characterID, m.questID, m.creatureIDs)
	}
	options := make([]map[string]interface{}, 0, len(matches)+1)
	for _, m := range matches {
		options = append(options, map[string]interface{}{
			"label": fmt.Sprintf("Khiêu chiến: %s", m.questName),
			"func":  fmt.Sprintf("boss_quest_battle_%d_%d", npcID, m.questID),
		})
	}
	options = append(options, map[string]interface{}{
		"label": "Nhiệm vụ",
		"func":  npcInteractionFuncID(npcID),
	})
	npcName := npcTpl.Name
	if npcName == "" {
		npcName = fmt.Sprintf("NPC %d", npcID)
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, "Bạn muốn khiêu chiến mục tiêu nhiệm vụ nào?", options); err != nil && h.logger != nil {
		h.logger.Error("Failed to send boss quest challenge onList", zap.Int("npc_id", npcID), zap.Error(err))
	}
	return true, nil, nil
}

func (h *Handler) handleBossQuestBattleScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	if !strings.HasPrefix(funcID, "boss_quest_battle_") {
		return false, nil
	}
	raw := strings.TrimPrefix(funcID, "boss_quest_battle_")
	parts := strings.Split(raw, "_")
	if len(parts) != 2 {
		return true, nil
	}
	npcID, err1 := strconv.Atoi(parts[0])
	questID, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || npcID <= 0 || !bossQuestOverrideIDs[questID] {
		return true, nil
	}
	if h.gameData == nil || h.combatService == nil || h.questService == nil {
		return true, nil
	}
	npcTpl := h.gameData.GetNPC(npcID)
	if npcTpl == nil {
		return true, nil
	}
	if ctx.Connection != nil && int(npcTpl.PosMapID) > 0 {
		curMapID, _ := ctx.Connection.GetSceneInfo()
		if curMapID > 0 && curMapID != int(npcTpl.PosMapID) {
			return true, nil
		}
	}
	matches := h.eligibleBossQuestsForNPC(ctx.Context, characterID, npcID)
	for _, m := range matches {
		if m.questID == questID {
			_, _, err := h.startQuestBattleForQuest(ctx, characterID, m.questID, m.creatureIDs)
			return true, err
		}
	}
	return true, nil
}

func (h *Handler) tryHandleNPC489(ctx *rtmp.RPCContext, characterID int64, npcID int) bool {
	if npcID != 489 {
		return false
	}
	interaction := h.buildNPCInteractionData(ctx.Context, characterID, 489)
	if interaction.hasQuest {
		_ = ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload)
		return true
	}
	_ = ctx.Connection.SendCallback("onNpcMsg", 489, "Ở đây không có nhiệm vụ gia tộc bạn có thể nhận")
	return true
}

func (h *Handler) tryHandleNPC1637(ctx *rtmp.RPCContext, characterID int64, npcID int) bool {
	if npcID != 1637 {
		return false
	}
	npcName := "Tiểu Tinh Linh"
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil {
			npcName = npc.Name
		}
	}
	content := "Các Tiểu Tinh Linh khi mang bên mình không những trợ giúp sức mạnh cho các chủ nhân mà còn là 1 người bạn đồng hành lý tưởng."
	options := h.prependQuestOptionIfAvailable(ctx, characterID, npcID, []map[string]interface{}{
		{"label": "Miễn phí nhận nuôi Tinh Linh ( Thiên sứ )", "func": "adopt_free_fairy"},
		{"label": "Mua Tinh Linh khác", "func": "buy_other_fairy"},
		{"label": "Tìm hiểu thông tin về Tiểu Tinh Linh", "func": "fairy_info"},
	})
	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil && h.logger != nil {
		h.logger.Error("Failed to send onList callback", zap.Error(err))
	}
	return true
}

func (h *Handler) sendOpenNPCInteraction(ctx *rtmp.RPCContext, characterID int64, npcID int) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)
	if err := ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload); err != nil && h.logger != nil {
		h.logger.Error("Failed to send npcFuncInit", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) prependQuestOptionIfAvailable(ctx *rtmp.RPCContext, characterID int64, npcID int, options []map[string]interface{}) []map[string]interface{} {
	interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)
	if !interaction.hasQuest {
		return options
	}
	return append([]map[string]interface{}{{"label": "Nhiệm vụ", "func": npcInteractionFuncID(npcID)}}, options...)
}

func filterPositiveInts(ids []int) []int {
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			out = append(out, id)
		}
	}
	return out
}
