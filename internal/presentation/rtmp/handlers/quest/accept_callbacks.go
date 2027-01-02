// Shared post-accept callback helper used by TakeQuest, TakeBuildQuest, and Angel Blessing accept.
package quest

import (
	"fmt"

	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) PushQuestAcceptedCallbacks(ctx *rtmp.RPCContext, characterID int64, questID, npcID int, qp *domainquest.QuestProgress, char *domainchar.Character, feeInfo appquest.AcceptFeeInfo) {
	if feeInfo.Amount > 0 && ctx != nil && ctx.Connection != nil {
		if feeInfo.Type == 13 {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Đã dùng %d điểm năng nổ, hôm nay còn %d.", feeInfo.Amount, feeInfo.VitalityRemaining))
		} else if feeInfo.Type == 10 && char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"expBattle": char.ExpBattle})
			_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Mất %d chiến tích", feeInfo.Amount))
		} else if char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"moneyBind": char.MoneyBind,
				"money":     char.Money,
				"goldBind":  char.GoldBind,
				"gold":      char.Gold,
			})
		}
	}

	h.sendAddQuestCallback(ctx, characterID, qp)
	h.grantQuestStartItems(ctx, characterID, questID)

	if h.questNotify != nil {
		questTemplate := h.questService.GetQuestTemplate(questID)
		uniqueNPCs := make(map[int]bool)
		if npcID > 0 {
			uniqueNPCs[npcID] = true
		}
		if questTemplate != nil {
			if int(questTemplate.StartNPC) > 0 {
				uniqueNPCs[int(questTemplate.StartNPC)] = true
			}
			classID := h.characterClassID(ctx, characterID, char)
			if finishNPC := appquest.EffectiveFinishNPC(h.gameDataManager, questTemplate, classID); finishNPC > 0 {
				uniqueNPCs[finishNPC] = true
			}
			if int(questTemplate.Type) == predef.QuestTypeClass {
				if master := h.questService.FindClassMasterNPC(classID); master != nil {
					uniqueNPCs[int(master.ID)] = true
				}
			}
		}
		for _, id := range h.keyItemConsumerNPCs(questID) {
			uniqueNPCs[id] = true
		}
		if len(uniqueNPCs) > 0 {
			npcIDs := make([]int, 0, len(uniqueNPCs))
			for id := range uniqueNPCs {
				npcIDs = append(npcIDs, id)
			}
			h.questNotify.PushNpcQuestStates(ctx, characterID, npcIDs)
		}
	}
}
