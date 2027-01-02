// Gate for NPCTypeBattle (10) NPCs whose sub_type lists quest ids (for example "3247" or "1839|1840|1841").
// Such an NPC only fights while the character has an unfinished quest that needs it: a quest listed in sub_type,
// a quest whose remaining kill or pet-capture target is one of its data_tbl_npc_creature rows, or a quest whose missing item is
// quest loot (data_tbl_creature_loot.qid) of those creatures. Otherwise the click falls through to the quest list.
// NPCs with sub_type "all" or "-1" list no quest and stay plain map bosses.
package npc

import (
	"context"
	"slices"

	domainquest "mcgame-server/internal/domain/quest"
)

func (h *Handler) questNPCNeedsBattle(ctx context.Context, characterID int64, npcID int, questIDs []int) bool {
	if h.questService == nil || h.gameData == nil {
		return false
	}
	activeQuests, err := h.questService.GetActiveQuests(ctx, characterID)
	if err != nil {
		return false
	}
	for _, progress := range activeQuests {
		if progress == nil || progress.IsComplete() {
			continue
		}
		if slices.Contains(questIDs, progress.QuestID) || h.npcCreaturesServeQuest(npcID, progress) {
			return true
		}
	}
	return false
}

func (h *Handler) npcCreaturesServeQuest(npcID int, progress *domainquest.QuestProgress) bool {
	for _, row := range h.gameData.GetNpcCreaturesByNid(npcID) {
		if row == nil {
			continue
		}
		creatureID := int(row.Cid)
		if hasUnfinishedObjective(progress, domainquest.ObjectiveKillMonster, creatureID) ||
			hasUnfinishedObjective(progress, domainquest.ObjectiveSubmitPet, creatureID) {
			return true
		}
		for _, loot := range h.gameData.GetCreatureLootByCreatureID(creatureID) {
			if loot == nil || int(loot.Qid) != progress.QuestID {
				continue
			}
			if hasUnfinishedObjective(progress, domainquest.ObjectiveCollectItem, int(loot.ItemID)) {
				return true
			}
		}
	}
	return false
}

func hasUnfinishedObjective(progress *domainquest.QuestProgress, kind domainquest.ObjectiveType, target int) bool {
	for i := range progress.Objectives {
		objective := &progress.Objectives[i]
		if objective.Type == kind && objective.Target == target && !objective.IsComplete() {
			return true
		}
	}
	return false
}
