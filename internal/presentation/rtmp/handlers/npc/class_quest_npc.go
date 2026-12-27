// Class master (NPC type 11, FIX_84 A4) click and offer script handlers.
package npc

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) characterForClassQuest(ctx context.Context, characterID int64) *domainchar.Character {
	if h.charService != nil {
		if c, err := h.charService.GetByID(ctx, characterID); err == nil && c != nil {
			return c
		}
	}
	if h.questService != nil {
		if c, err := h.questService.GetCharacter(ctx, characterID); err == nil && c != nil {
			return c
		}
	}
	return nil
}

func (h *Handler) characterClassID(ctx context.Context, characterID int64) int {
	c := h.characterForClassQuest(ctx, characterID)
	if c == nil {
		return 0
	}
	return c.ClassID
}

func npcInteractionHasOtherQuests(interaction npcInteractionResult) bool {
	if loopInfo, ok := interaction.payload["loopInfo"].(map[string]interface{}); ok {
		if flag, ok := loopInfo["flag"].(bool); ok && flag {
			return true
		}
	}
	nq, ok := interaction.payload["npcQuest"].(map[string]interface{})
	if !ok {
		return false
	}
	list, ok := nq["list"].(map[string]interface{})
	if !ok {
		return false
	}
	for _, raw := range list {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		qType := 0
		switch v := entry["type"].(type) {
		case int:
			qType = v
		case int8:
			qType = int(v)
		case int16:
			qType = int(v)
		case int32:
			qType = int(v)
		case int64:
			qType = int(v)
		case float64:
			qType = int(v)
		}
		if qType != predef.QuestTypeClass {
			return true
		}
	}
	return false
}

func (h *Handler) sendClassQuestOfferCallback(ctx *rtmp.RPCContext, npcID int, offer *appquest.ClassQuestOfferResult) {
	if ctx == nil || ctx.Connection == nil || offer == nil {
		return
	}
	payload := map[string]interface{}{"flag": offer.Flag}
	if offer.Flag == 1 && offer.QuestRow != nil {
		payload["data"] = offer.QuestRow
	}
	if err := ctx.Connection.SendCallback("onClassQuest", payload, npcID); err != nil && h.logger != nil {
		h.logger.Error("Failed to send onClassQuest", zap.Int("npc_id", npcID), zap.Error(err))
	}
	if offer.OutOfTurns {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appquest.MsgClassQuestDailyLimit)
	}
}

func (h *Handler) tryHandleClassMasterClick(ctx *rtmp.RPCContext, characterID int64, npcID int) bool {
	if h.gameData == nil || ctx == nil || ctx.Connection == nil {
		return false
	}
	npc := h.gameData.GetNPC(npcID)
	if npc == nil || int(npc.Type) != int(creature.NPCTypeClassQuest) {
		return false
	}

	interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)
	hasOther := npcInteractionHasOtherQuests(interaction)
	char := h.characterForClassQuest(ctx.Context, characterID)
	if h.questService == nil || char == nil || char.ClassID <= 0 || int(npc.ClassID) != char.ClassID {
		if interaction.hasQuest {
			_ = ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload)
		} else {
			_ = ctx.Connection.SendCallback("onClassQuest", map[string]interface{}{"flag": 3}, npcID)
		}
		return true
	}

	peek, err := h.questService.PeekClassQuestStatus(ctx.Context, characterID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể đọc trạng thái nhiệm vụ gia tộc.")
		return true
	}

	if peek.HasActive && peek.ActiveQuest != nil {
		qTpl := h.gameData.GetQuest(peek.ActiveQuest.QuestID)
		if peek.ActiveQuest.IsComplete() && appquest.EffectiveFinishNPC(h.gameData, qTpl, char.ClassID) == npcID {
			_ = ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload)
			return true
		}
		if !peek.ActiveQuest.IsComplete() && appquest.IsClassBattleQuest(peek.ActiveQuest.QuestID) && qTpl != nil {
			h.sendClassQuestBattleMenu(ctx, npc, peek.ActiveQuest, qTpl)
			return true
		}
		if interaction.hasQuest {
			_ = ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload)
		} else {
			_ = ctx.Connection.SendCallback("onClassQuest", map[string]interface{}{"flag": 2}, npcID)
		}
		return true
	}

	if peek.OutOfTurns || !peek.HasEligible {
		if hasOther {
			_ = ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload)
		} else {
			_ = ctx.Connection.SendCallback("onClassQuest", map[string]interface{}{"flag": 3}, npcID)
			if peek.OutOfTurns {
				_ = ctx.Connection.SendCallback("onSystemMidMsg", appquest.MsgClassQuestDailyLimit)
			}
		}
		return true
	}

	if hasOther {
		npcName := npc.Name
		if npcName == "" {
			npcName = fmt.Sprintf("NPC %d", npcID)
		}
		options := []map[string]interface{}{
			{
				"label": fmt.Sprintf("Nhận nhiệm vụ gia tộc (còn %d lượt)", peek.RemainingTurns),
				"func":  fmt.Sprintf("class_quest_offer_%d", npcID),
			},
			{
				"label": "Nhiệm vụ khác",
				"func":  npcInteractionFuncID(npcID),
			},
		}
		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, "Ngươi muốn nhận nhiệm vụ gì?", options); err != nil && h.logger != nil {
			h.logger.Error("Failed to send class master onList", zap.Int("npc_id", npcID), zap.Error(err))
		}
		return true
	}

	offer, err := h.questService.OfferClassQuest(ctx.Context, characterID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể đọc trạng thái nhiệm vụ gia tộc.")
		return true
	}
	h.sendClassQuestOfferCallback(ctx, npcID, offer)
	return true
}

func (h *Handler) handleClassQuestOfferScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	const prefix = "class_quest_offer_"
	if !strings.HasPrefix(funcID, prefix) {
		return false, nil
	}
	npcID, err := strconv.Atoi(strings.TrimPrefix(funcID, prefix))
	if err != nil || npcID <= 0 || h.gameData == nil || h.questService == nil {
		return true, nil
	}
	npc := h.gameData.GetNPC(npcID)
	char := h.characterForClassQuest(ctx.Context, characterID)
	if npc == nil || int(npc.Type) != int(creature.NPCTypeClassQuest) || char == nil || char.ClassID <= 0 || int(npc.ClassID) != char.ClassID {
		_ = ctx.Connection.SendCallback("onClassQuest", map[string]interface{}{"flag": 3}, npcID)
		return true, nil
	}
	curMapID := 0
	if ctx.Connection != nil {
		curMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if curMapID <= 0 {
		curMapID = char.MapID
	}
	if int(npc.PosMapID) > 0 && curMapID != int(npc.PosMapID) {
		_ = ctx.Connection.SendCallback("onClassQuest", map[string]interface{}{"flag": 3}, npcID)
		return true, nil
	}
	offer, offerErr := h.questService.OfferClassQuest(ctx.Context, characterID)
	if offerErr != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể đọc trạng thái nhiệm vụ gia tộc.")
		return true, nil
	}
	h.sendClassQuestOfferCallback(ctx, npcID, offer)
	return true, nil
}
