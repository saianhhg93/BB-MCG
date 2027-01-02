// Key items: start grants that the granting quest does not collect itself, but that other quests list as a
// prerequisite item (data_tbl_quest_pre kind 1, type 29). Examples: the five parcels of quest 125 open quests
// 126-130, item 3790 of quest 31589 opens 31590-31593, the letters of quest 1802 open 1803-1810.
// A character only ever needs as many as there are follow-up quests left to finish, so retaking the quest or
// clicking the start NPC again tops up what is missing and never piles up extra copies.
package quest

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

func (h *Handler) keyItemConsumers(templateID int) []*models.QuestTemplate {
	if h.gameDataManager == nil {
		return nil
	}
	var consumers []*models.QuestTemplate
	for _, tpl := range h.gameDataManager.GetAllQuests() {
		if tpl == nil {
			continue
		}
		for _, pre := range h.gameDataManager.GetQuestPre(int(tpl.ID)) {
			if pre != nil && int(pre.Kind) == domainquest.RequireKindItem && int(pre.Type) == domainitem.TableItemTemplate && int(pre.ItemID) == templateID {
				consumers = append(consumers, tpl)
				break
			}
		}
	}
	return consumers
}

func (h *Handler) missingKeyItems(ctx context.Context, characterID int64, grant questStartItemGrant, consumers []*models.QuestTemplate) (int, error) {
	completedIDs, err := h.questService.GetCompletedQuestIDs(ctx, characterID)
	if err != nil {
		return 0, err
	}
	completed := make(map[int]bool, len(completedIDs))
	for _, id := range completedIDs {
		completed[id] = true
	}
	open := 0
	for _, tpl := range consumers {
		if !completed[int(tpl.ID)] {
			open++
		}
	}
	held, err := h.itemService.CountCarriedItemsByTemplate(ctx, characterID, grant.templateID, domainitem.TableItemTemplate, -1)
	if err != nil {
		return 0, err
	}
	return max(min(grant.amount, open)-held, 0), nil
}

func (h *Handler) keyItemConsumerNPCs(questID int) []int {
	var npcIDs []int
	for _, grant := range h.resolveQuestStartGrants(questID) {
		if _, isReq := h.questRequiredItemAmount(questID, grant.templateID); isReq {
			continue
		}
		for _, tpl := range h.keyItemConsumers(grant.templateID) {
			if int(tpl.StartNPC) > 0 {
				npcIDs = append(npcIDs, int(tpl.StartNPC))
			}
		}
	}
	return npcIDs
}
