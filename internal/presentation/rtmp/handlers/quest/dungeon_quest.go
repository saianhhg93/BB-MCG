// Dungeon quest finish validation (Q9): quests of a declared dungeon require an active run of it and same map as finish NPC.
//
// Bosses of a run fall only once, so a kill made before the leader took the quest counts from the moment it is taken.
package quest

import (
	"mcgame-server/internal/application/dungeonrun"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/rtmp"
)

const msgRunLeaderOnly = "Chỉ trưởng nhóm lúc mở phiên mới được nhận và trả nhiệm vụ này."

func (h *Handler) SetDungeonRuns(svc *dungeonrun.Service) {
	h.dungeonRuns = svc
}

func (h *Handler) validateDungeonQuestTake(charID int64, questID int) (string, bool) {
	spec, ok := dungeonrun.SpecByQuest(questID)
	if !ok || !spec.FixedLeader {
		return "", true
	}
	if h.dungeonRuns == nil {
		return "Không thể xác minh phiên phó bản.", false
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(charID)
	if !ok || run.Dungeon != spec.Key {
		return "Cần ở trong phiên " + spec.Name + " để nhận nhiệm vụ này.", false
	}
	if run.LeaderID != charID {
		return msgRunLeaderOnly, false
	}
	return "", true
}

func (h *Handler) startingObjectives(charID int64, questID int) []domainquest.Objective {
	objectives := h.questService.GetInitialObjectives(questID)
	spec, ok := dungeonrun.SpecByQuest(questID)
	if !ok || !spec.FixedLeader || h.dungeonRuns == nil {
		return objectives
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(charID)
	if !ok || run.Dungeon != spec.Key {
		return objectives
	}
	for i, o := range objectives {
		if o.Type == domainquest.ObjectiveKillMonster && dungeonrun.CreatureBeaten(run, o.Target) {
			objectives[i].Current = o.Required
		}
	}
	return objectives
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
	if run.FixedLeader() && run.LeaderID != charID {
		return msgRunLeaderOnly, false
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
