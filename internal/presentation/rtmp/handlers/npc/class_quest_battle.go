// Class quest Patrol (6701-6714) and Traitor (6801-6806) battle menu and script handlers (FIX_84 D).
package npc

import (
	"fmt"
	"strconv"
	"strings"

	appquest "mcgame-server/internal/application/quest"
	"mcgame-server/internal/domain/creature"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) sendClassQuestBattleMenu(ctx *rtmp.RPCContext, npcTpl *models.NpcTemplate, qp *domainquest.QuestProgress, qTpl *models.QuestTemplate) {
	if ctx == nil || ctx.Connection == nil || npcTpl == nil || qp == nil || qTpl == nil {
		return
	}
	npcID := int(npcTpl.ID)
	npcName := npcTpl.Name
	if npcName == "" {
		npcName = fmt.Sprintf("NPC %d", npcID)
	}
	options := []map[string]interface{}{
		{
			"label": fmt.Sprintf("Vào trận: %s", qTpl.Name),
			"func":  fmt.Sprintf("class_quest_battle_%d_%d", npcID, qp.QuestID),
		},
		{
			"label": "Nhiệm vụ",
			"func":  npcInteractionFuncID(npcID),
		},
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, "Bạn muốn thực hiện thao tác nào?", options); err != nil && h.logger != nil {
		h.logger.Error("Failed to send class quest battle menu", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) handleClassQuestBattleScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	const prefix = "class_quest_battle_"
	if !strings.HasPrefix(funcID, prefix) {
		return false, nil
	}
	parts := strings.Split(strings.TrimPrefix(funcID, prefix), "_")
	if len(parts) != 2 {
		return true, nil
	}
	npcID, err1 := strconv.Atoi(parts[0])
	questID, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || npcID <= 0 || !appquest.IsClassBattleQuest(questID) {
		return true, nil
	}
	if h.gameData == nil || h.combatService == nil || h.questService == nil {
		return true, nil
	}
	npcTpl := h.gameData.GetNPC(npcID)
	char := h.characterForClassQuest(ctx.Context, characterID)
	if npcTpl == nil || int(npcTpl.Type) != int(creature.NPCTypeClassQuest) || char == nil || char.ClassID <= 0 || int(npcTpl.ClassID) != char.ClassID {
		return true, nil
	}
	curMapID := 0
	if ctx != nil && ctx.Connection != nil {
		curMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if curMapID <= 0 {
		curMapID = char.MapID
	}
	if int(npcTpl.PosMapID) > 0 && curMapID != int(npcTpl.PosMapID) {
		return true, nil
	}
	activeQuests, err := h.questService.GetActiveQuests(ctx.Context, characterID)
	if err != nil {
		return true, nil
	}
	var matched *domainquest.QuestProgress
	for _, qp := range activeQuests {
		if qp != nil && qp.QuestID == questID && !qp.IsComplete() {
			matched = qp
			break
		}
	}
	if matched == nil {
		return true, nil
	}
	targets, sawKill := incompleteKillObjectiveTargets(matched.Objectives)
	if len(targets) == 0 && !sawKill {
		for _, req := range h.gameData.GetQuestRequire(questID) {
			if int(req.Kind) == 2 && int(req.ItemID) > 0 {
				targets = append(targets, int(req.ItemID))
			}
		}
	}
	if len(targets) == 0 {
		return true, nil
	}
	_, _, startErr := h.startQuestBattleForQuest(ctx, characterID, questID, []int{targets[0]})
	return true, startErr
}
