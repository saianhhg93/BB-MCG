// Open-sourced by BaoLT

package quest

import (
	"fmt"
	"strconv"
	"time"

	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type questStartItemGrant struct {
	templateID int
	amount     int
}

var questStartItemGrants = map[int][]questStartItemGrant{
	160:  {{templateID: 335, amount: 1}},
	162:  {{templateID: 515, amount: 1}},
	164:  {{templateID: 517, amount: 1}},
	4671: {{templateID: 2263, amount: 1}},
	7667: {{templateID: 4843, amount: 1}},
}

func (h *Handler) TakeQuest(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	questID, err := parseIntArg(args[0])
	if err != nil {
		h.logger.Error("TakeQuest: invalid questID type", zap.Any("val", args[0]))
		return nil, pkgerrors.ErrInvalidArgs
	}

	npcID := 0
	if value, err := parseIntArg(args[1]); err == nil {
		npcID = value
	}

	if tpl := h.questService.GetQuestTemplate(questID); tpl != nil && (int(tpl.Type) == 7 || int(tpl.Type) == 9) {
		return map[string]interface{}{"flag": false, "info": "Không thể nhận loại nhiệm vụ này qua đường dẫn trực tiếp."}, nil
	}
	if msg, ok := h.validateClassQuestAcceptMap(ctx, characterID, questID); !ok {
		return map[string]interface{}{"flag": false, "info": msg}, nil
	}
	if msg, ok := h.validateDungeonQuestTake(characterID, questID); !ok {
		return map[string]interface{}{"flag": false, "info": msg}, nil
	}

	qp, char, feeInfo, err := h.questService.AcceptQuestWithFeeInfo(ctx.Context, characterID, questID, h.startingObjectives(characterID, questID))
	if err != nil {
		return map[string]interface{}{"flag": false, "info": appquest.RuleErrorMessage(err)}, nil
	}
	if feeInfo.Amount > 0 && ctx.Connection != nil {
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

	h.logger.Info("Quest accepted", zap.Int64("character_id", characterID), zap.Int("quest_id", questID))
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
		if len(uniqueNPCs) > 0 {
			npcIDs := make([]int, 0, len(uniqueNPCs))
			for id := range uniqueNPCs {
				npcIDs = append(npcIDs, id)
			}
			h.questNotify.PushNpcQuestStates(ctx, characterID, npcIDs)
		}
	}

	return nil, nil
}

func (h *Handler) TakeBuildQuest(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	questID := 0
	npcID := 0
	switch v := args[0].(type) {
	case map[string]interface{}:
		if val, ok := v["id"]; ok {
			questID, _ = parseIntArg(val)
		} else if val, ok := v["i"]; ok {
			questID, _ = parseIntArg(val)
		}
		if val, ok := v["nid"]; ok {
			npcID, _ = parseIntArg(val)
		} else if val, ok := v["npcId"]; ok {
			npcID, _ = parseIntArg(val)
		} else if val, ok := v["npcID"]; ok {
			npcID, _ = parseIntArg(val)
		}
		if len(args) >= 2 && npcID == 0 {
			if parsed, pErr := parseIntArg(args[1]); pErr == nil {
				npcID = parsed
			}
		}
	default:
		if len(args) < 2 {
			return nil, pkgerrors.ErrInvalidArgs
		}
		questID, err = parseIntArg(args[0])
		if err != nil {
			return nil, err
		}
		npcID, err = parseIntArg(args[1])
		if err != nil {
			return nil, err
		}
	}
	if questID <= 0 {
		return map[string]interface{}{"flag": false, "info": "Không tìm thấy thông tin nhiệm vụ."}, nil
	}
	if msg, ok := h.validateClassQuestAcceptMap(ctx, characterID, questID); !ok {
		return map[string]interface{}{"flag": false, "info": msg}, nil
	}

	objectives := h.questService.GetInitialObjectives(questID)

	qp, char, feeInfo, err := h.questService.AcceptQuestWithFeeInfo(ctx.Context, characterID, questID, objectives)
	if err != nil {
		return map[string]interface{}{"flag": false, "info": appquest.RuleErrorMessage(err)}, nil
	}
	if feeInfo.Amount > 0 && ctx.Connection != nil {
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

	h.logger.Info("Quest accepted from NPC", zap.Int64("character_id", characterID), zap.Int("quest_id", questID), zap.Int("npc_id", npcID))
	h.sendAddQuestCallback(ctx, characterID, qp)
	h.grantQuestStartItems(ctx, characterID, questID)

	if h.questNotify != nil {
		questTemplate := h.questService.GetQuestTemplate(questID)
		npcIDs := []int{}
		if npcID > 0 {
			npcIDs = append(npcIDs, npcID)
		}
		if questTemplate != nil {
			if int(questTemplate.StartNPC) > 0 && int(questTemplate.StartNPC) != npcID {
				npcIDs = append(npcIDs, int(questTemplate.StartNPC))
			}
			classID := h.characterClassID(ctx, characterID, char)
			if finishNPC := appquest.EffectiveFinishNPC(h.gameDataManager, questTemplate, classID); finishNPC > 0 && finishNPC != npcID {
				npcIDs = append(npcIDs, finishNPC)
			}
			if int(questTemplate.Type) == predef.QuestTypeClass {
				if master := h.questService.FindClassMasterNPC(classID); master != nil && int(master.ID) != npcID {
					npcIDs = append(npcIDs, int(master.ID))
				}
			}
		}
		if len(npcIDs) > 0 {
			h.questNotify.PushNpcQuestStates(ctx, characterID, npcIDs)
		}
	}

	return nil, nil
}

func (h *Handler) resolveQuestStartGrants(questID int) []questStartItemGrant {
	if h.gameDataManager != nil {
		if tpl := h.gameDataManager.GetQuest(questID); tpl != nil && tpl.StartGrantItem != nil && *tpl.StartGrantItem > 0 {
			qty := 1
			if tpl.StartGrantQty != nil && *tpl.StartGrantQty > 0 {
				qty = *tpl.StartGrantQty
			}
			return []questStartItemGrant{{templateID: *tpl.StartGrantItem, amount: qty}}
		}
	}
	if grants, ok := questStartItemGrants[questID]; ok {
		return grants
	}
	return nil
}

func (h *Handler) grantQuestStartItems(ctx *rtmp.RPCContext, characterID int64, questID int) {
	if h.itemService == nil {
		return
	}

	grants := h.resolveQuestStartGrants(questID)
	if len(grants) == 0 {
		return
	}

	for _, grant := range grants {
		addedItem, err := h.itemService.AddItemToSlot(ctx.Context, characterID, grant.templateID, domainitem.ItemTypeQuest, grant.amount, false, domainitem.SlotTypeQuestBag)
		if err != nil {
			h.logger.Warn("Failed to add quest start item", zap.Int64("character_id", characterID), zap.Int("quest_id", questID), zap.Int("item_id", grant.templateID), zap.Error(err))
			continue
		}
		if addedItem == nil || ctx.Connection == nil {
			continue
		}

		itemName := "Item " + strconv.Itoa(grant.templateID)
		itemKind := 0
		if h.gameDataManager != nil {
			if itemTpl := h.gameDataManager.GetItem(grant.templateID); itemTpl != nil {
				itemName = itemTpl.Name
				itemKind = int(itemTpl.Kind)
			}
		}

		itemDTO := map[string]interface{}{
			"i":  grant.templateID,
			"q":  grant.amount,
			"s":  "",
			"c":  addedItem.ColorCode,
			"t":  28,
			"n":  itemName,
			"tt": itemKind,
		}
		ctx.Connection.SendCallback("onAddItem", itemDTO)
		ctx.Connection.SendCallback("onAddCharactorSlot", addedItem.ToDTO())
	}
}

func (h *Handler) FinishQuest(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	questID := 0
	selectedAwardID := 0
	switch v := args[0].(type) {
	case map[string]interface{}:
		if val, ok := v["i"]; ok {
			questID, _ = parseIntArg(val)
		}
		if val, ok := v["s"]; ok {
			selectedAwardID, _ = parseIntArg(val)
		}
		if questID == 0 {
			h.logger.Warn("FinishQuest: map argument missing 'i' field or invalid", zap.Any("arg", v))
			return nil, pkgerrors.ErrInvalidArgs
		}
	default:
		questID, err = parseIntArg(args[0])
		if err != nil {
			return nil, pkgerrors.ErrInvalidArgs
		}
		if len(args) >= 2 {
			if parsed, pErr := parseIntArg(args[1]); pErr == nil {
				selectedAwardID = parsed
			}
		}
	}

	if msg, ok := h.validateClassQuestFinishMap(ctx, characterID, questID); !ok {
		return map[string]interface{}{"flag": false, "info": msg}, nil
	}
	if msg, ok := h.validateDungeonQuestFinish(ctx, characterID, questID); !ok {
		return map[string]interface{}{"flag": false, "info": msg}, nil
	}

	_, rewards, err := h.questService.CompleteQuestWithChoice(ctx.Context, characterID, questID, selectedAwardID)
	if err != nil {
		if rollbackLedger := appquest.ExtractRollbackLedger(err); rollbackLedger != nil && h.itemService != nil && ctx.Connection != nil {
			rtmputils.SendLedger(ctx.Connection, rollbackLedger, h.itemService.BuildClientItemDTO)
		}
		return map[string]interface{}{"flag": false, "info": appquest.RuleErrorMessage(err)}, nil
	}

	h.logger.Info("Quest completed", zap.Int64("character_id", characterID), zap.Int("quest_id", questID), zap.Any("rewards", rewards))

	if rewards != nil {
		if consumed, ok := rewards["consumedItems"].([]map[string]interface{}); ok {
			sendConsumedItemCallbacks(ctx, consumed)
		}

		char, _ := rewards["char"].(*domainchar.Character)
		preLevel, _ := rewards["oldLevel"].(int)

		totalMoney := int64(0)
		if changes, ok := rewards["currencyChanges"].(map[string]int64); ok {
			if m, ok := changes["money"]; ok {
				totalMoney = m
			}
			if char != nil {
				for currType, amount := range changes {
					if amount > 0 {
						_ = ctx.Connection.SendCallback("onAddMoney", float64(characterID), currType, float64(amount), getCurrencyAmount(char, currType))
						if currType == "expBattle" {
							_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"expBattle": char.ExpBattle})
							_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Nhận %d chiến tích", amount))
						}
					}
				}
			}
		}

		totalExp := int64(0)
		if e, ok := rewards["exp"].(int64); ok {
			totalExp = e
		}
		isLevelUp := false
		if l, ok := rewards["levelUp"].(bool); ok && l {
			isLevelUp = true
		}

		if (totalExp > 0 || totalMoney > 0) && char != nil {
			if h.itemService != nil {
				h.itemService.ApplyCharacterElementState(ctx.Context, char)
				h.itemService.ApplyCharacterMakerSetState(ctx.Context, char)
				bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, characterID)
				rtmputils.SendExpAndLevelUpCallbacksWithEquipment(ctx.Connection, char, totalExp, isLevelUp, &bonuses)
			} else {
				rtmputils.SendExpAndLevelUpCallbacks(ctx.Connection, char, totalExp, isLevelUp)
			}
			if isLevelUp && h.eventBus != nil {
				h.eventBus.EmitLevelUp(ctx.Context, char.ID, preLevel, char.Level)
			}
		}
		if h.eventBus != nil {
			if loopInfo, ok := rewards["loop"].(map[string]interface{}); ok {
				loopID, _ := loopInfo["id"].(int)
				round, _ := loopInfo["ft"].(int)
				h.eventBus.EmitLoopQuestFinished(ctx.Context, characterID, int64(questID), loopID, round)
			}
			h.eventBus.EmitQuestFinished(ctx.Context, characterID, int64(questID))
		}
		if _, ok := rewards["activePet"].(map[string]interface{}); ok && h.petService != nil {
			pet, err := h.petService.GetActivePet(ctx.Context, characterID)
			if err != nil {
				h.logger.Warn("FinishQuest: failed to load active pet reward state",
					zap.Int64("character_id", characterID),
					zap.Int("quest_id", questID),
					zap.Error(err))
			} else if pet != nil {
				petLeveledUp, _ := rewards["activePetLevelUp"].(bool)
				sendQuestPetRewardCallbacks(ctx.Connection, pet, petLeveledUp)
			}
		}

		if newCL, ok := rewards["classRankUp"].(int); ok {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"cl": newCL})
		}

		if notified, ok := rewards["notifiedItems"].([]map[string]interface{}); ok {
			for _, nItem := range notified {
				_ = ctx.Connection.SendCallback("onAddItem", nItem)
			}
		}
		if items, ok := rewards["items"].([]map[string]interface{}); ok {
			for _, itemDTO := range items {
				_ = ctx.Connection.SendCallback("onAddCharactorSlot", itemDTO)
			}
		}
		if pets, ok := rewards["pets"].([]map[string]interface{}); ok {
			for _, petDTO := range pets {
				_ = rtmp.SendOnAddPet(ctx.Connection, petDTO, 0, "", 400*time.Millisecond)
			}
		}
		if consumedPets, ok := rewards["consumedPets"].([]int64); ok {
			for _, petID := range consumedPets {
				_ = ctx.Connection.SendCallback("onDelPet", petID)
			}
		}

		if medals, ok := rewards["grantedMedals"].([]appquest.GrantedMedalEntry); ok {
			for _, medal := range medals {
				_ = ctx.Connection.SendCallback("updateMedalInBag", map[string]interface{}{
					"i": medal.Slot,
					"t": medal.TemplateID,
					"n": medal.Count,
				})
			}
		}
		if spDelta, ok := rewards["spiritualityDelta"].(int64); ok && spDelta > 0 && char != nil {
			spTotal, _ := rewards["spiritualityTotal"].(int64)
			_ = ctx.Connection.SendCallback("onAddMoney", float64(characterID), "spirituality", float64(spDelta), float64(spTotal))
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"spirituality": char.Spirituality})
			rtmputils.SendInitViewProp(ctx, h.itemService, char)
		}
		if notices, ok := rewards["notices"].([]string); ok {
			for _, msg := range notices {
				if msg != "" {
					_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
				}
			}
		}

		if gr, ok := rewards["guildLoopReward"].(*appquest.GuildLoopRewardResult); ok && gr != nil {
			h.sendGuildLoopRewardCallbacks(ctx, characterID, gr)
		}
		if loopInfo, ok := rewards["loop"].(map[string]interface{}); ok {
			if err := ctx.Connection.SendCallback("onFinishLoopQuest", loopInfo); err != nil {
				h.logger.Error("Failed to send onFinishLoopQuest callback", zap.Error(err))
			}
			h.clearLoopBossForRound(ctx, characterID, questID)
			if nextQP, ok := rewards["loopNextQuest"].(*domainquest.QuestProgress); ok && nextQP != nil {
				h.sendAddQuestCallback(ctx, characterID, nextQP)
				h.grantQuestStartItems(ctx, characterID, nextQP.QuestID)
				h.pushLoopBossOnIfMapMode(ctx, characterID, nextQP.QuestID)
			}
			if npcIDs, ok := rewards["loopNpcIDs"].([]int); ok && len(npcIDs) > 0 && h.questNotify != nil {
				h.questNotify.PushNpcQuestStates(ctx, characterID, npcIDs)
			}
		}
	}

	rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)

	activeQuests, _ := h.questService.GetActiveQuests(ctx.Context, characterID)
	if h.questNotify != nil {
		mapID, _ := ctx.Connection.GetSceneInfo()
		h.questNotify.PushNpcQuestStatesByMap(ctx, characterID, mapID)
	}

	return map[string]interface{}{"flag": true, "qid": questID, "qn": len(activeQuests)}, nil
}

func (h *Handler) CancelQuest(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Debug("CancelQuest called", zap.Any("args", args))
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	questID, err := parseIntArg(args[0])
	if err != nil {
		h.logger.Warn("CancelQuest: invalid questID type", zap.Any("val", args[0]))
		return map[string]interface{}{"flag": false}, nil
	}

	h.logger.Info("Abandoning quest", zap.Int64("char_id", characterID), zap.Int("quest_id", questID))

	if err := h.questService.AbandonQuest(ctx.Context, characterID, questID); err != nil {
		h.logger.Warn("CancelQuest: abandon rejected", zap.Int64("char_id", characterID), zap.Int("quest_id", questID), zap.Error(err))
		activeQuests, _ := h.questService.GetActiveQuests(ctx.Context, characterID)
		failPayload := map[string]interface{}{"flag": false, "qid": strconv.Itoa(questID), "qn": len(activeQuests)}
		if err := ctx.Connection.SendCallback("onCancelQuest", failPayload); err != nil {
			h.logger.Error("CancelQuest: failed to send failure callback", zap.Error(err))
		}
		return failPayload, nil
	}

	activeQuests, err := h.questService.GetActiveQuests(ctx.Context, characterID)
	if err != nil {
		h.logger.Error("CancelQuest: failed to get active quests", zap.Error(err))
	}

	if err := ctx.Connection.SendCallback("onCancelQuest", map[string]interface{}{"flag": true, "qn": len(activeQuests), "qid": strconv.Itoa(questID)}); err != nil {
		h.logger.Error("CancelQuest: failed to send callback", zap.Error(err))
	}
	if h.questNotify != nil {
		if tpl := h.questService.GetQuestTemplate(questID); tpl != nil && int(tpl.Type) == predef.QuestTypeClass {
			classID := h.characterClassID(ctx, characterID, nil)
			var npcIDs []int
			if master := h.questService.FindClassMasterNPC(classID); master != nil {
				npcIDs = append(npcIDs, int(master.ID))
			}
			if finishNPC := appquest.EffectiveFinishNPC(h.gameDataManager, tpl, classID); finishNPC > 0 {
				npcIDs = append(npcIDs, finishNPC)
			}
			if len(npcIDs) > 0 {
				h.questNotify.PushNpcQuestStates(ctx, characterID, npcIDs)
			}
		}
	}

	return map[string]interface{}{"flag": true, "qid": questID, "qn": len(activeQuests)}, nil
}

func (h *Handler) sendGuildLoopRewardCallbacks(ctx *rtmp.RPCContext, characterID int64, gr *appquest.GuildLoopRewardResult) {
	expPayload := map[string]interface{}{"type": 4, "num": gr.GuildExp}
	fundsPayload := map[string]interface{}{"type": 3, "num": gr.GuildFunds}
	if h.rtmpServer != nil && len(gr.MemberIDs) > 0 {
		for _, memberID := range gr.MemberIDs {
			if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(memberID, 10)); conn != nil {
				if gr.GuildExp > 0 {
					_ = conn.SendCallback("onUpdateGuildNumProp", expPayload)
				}
				if gr.GuildFunds > 0 {
					_ = conn.SendCallback("onUpdateGuildNumProp", fundsPayload)
				}
			}
		}
	} else if ctx != nil && ctx.Connection != nil {
		if gr.GuildExp > 0 {
			_ = ctx.Connection.SendCallback("onUpdateGuildNumProp", expPayload)
		}
		if gr.GuildFunds > 0 {
			_ = ctx.Connection.SendCallback("onUpdateGuildNumProp", fundsPayload)
		}
	}
	if ctx != nil && ctx.Connection != nil && gr.PersonalContrib > 0 {
		_ = ctx.Connection.SendCallback("onUpdatePerNumProp", map[string]interface{}{
			"name": gr.CharName,
			"type": 2,
			"cid":  characterID,
			"num":  gr.PersonalContrib,
		})
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"guildContrib":  gr.NewNormalContrib,
			"donateContrib": gr.NewDonateContrib,
		})
	}
}

func sendConsumedItemCallbacks(ctx *rtmp.RPCContext, consumed []map[string]interface{}) {
	for _, change := range consumed {
		deleted, _ := change["deleted"].(bool)
		if deleted {
			var itemID int64
			switch v := change["id"].(type) {
			case int64:
				itemID = v
			case int:
				itemID = int64(v)
			case float64:
				itemID = int64(v)
			}
			var sid int
			switch v := change["sid"].(type) {
			case int:
				sid = v
			case int64:
				sid = int(v)
			case float64:
				sid = int(v)
			}
			if itemID > 0 && sid > 0 {
				_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(itemID), float64(sid))
			}
			continue
		}
		if itemDTO, ok := change["item"].(map[string]interface{}); ok {
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", itemDTO)
		}
	}
}
