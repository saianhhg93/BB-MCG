// Fish that only a quest asks for. Salmon (2368) is the level 8 fish, but the game data has no level 8 school,
// so the highest school (level 7) yields it while the character has an unfinished quest that collects it (5048).
package npc

import (
	"context"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

const (
	salmonTemplateID  = 2368
	salmonSchoolLevel = 7
)

func (h *Handler) fishingCatchTemplateID(ctx context.Context, characterID int64, npc *models.NpcTemplate) int {
	if npc != nil && int(npc.Lv) == salmonSchoolLevel && h.questNeedsItem(ctx, characterID, salmonTemplateID) {
		return salmonTemplateID
	}
	return fishingRewardTemplateIDForNPC(npc)
}

func (h *Handler) questNeedsItem(ctx context.Context, characterID int64, templateID int) bool {
	if h.questService == nil {
		return false
	}
	active, err := h.questService.GetActiveQuests(ctx, characterID)
	if err != nil {
		return false
	}
	for _, progress := range active {
		if progress != nil && hasUnfinishedObjective(progress, domainquest.ObjectiveCollectItem, templateID) {
			return true
		}
	}
	return false
}
