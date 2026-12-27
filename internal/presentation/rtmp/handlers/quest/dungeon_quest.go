// Dungeon quest finish validation (Q9): quests of a declared dungeon require an active run of it and same map as finish NPC.
package quest

import (
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) SetDungeonRuns(svc *dungeonrun.Service) {
	h.dungeonRuns = svc
}

func (h *Handler) validateDungeonQuestFinish(ctx *rtmp.RPCContext, charID int64, questID int) (string, bool) {
	spec, ok := dungeonrun.SpecByQuest(questID)
	if !ok {
		return "", true
	}
	if h.dungeonRuns == nil {
		return "Không thể xác minh phiên phó bản.", false
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(charID)
	if !ok || run == nil || run.Dungeon != spec.Key {
		return "Cần ở trong phiên " + spec.Name + " để trả nhiệm vụ này.", false
	}
	if hint, blocked := dungeonrun.QuestBlocked(run, questID); blocked {
		return hint, false
	}
	if h.questService == nil || h.gameDataManager == nil {
		return "", true
	}
	tpl := h.questService.GetQuestTemplate(questID)
	if tpl == nil {
		return "", true
	}
	finishNPCID := int(tpl.FinishNPC)
	npcTpl := h.gameDataManager.GetNPC(finishNPCID)
	if npcTpl == nil {
		return "", true
	}
	curMapID := 0
	if ctx != nil && ctx.Connection != nil {
		curMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if curMapID <= 0 {
		if char, err := h.questService.GetCharacter(ctx.Context, charID); err == nil && char != nil {
			curMapID = char.MapID
		}
	}
	if int(npcTpl.PosMapID) > 0 && curMapID != int(npcTpl.PosMapID) {
		return "Hãy tới cùng bản đồ với NPC trả nhiệm vụ trong " + spec.Name + ".", false
	}
	return "", true
}
