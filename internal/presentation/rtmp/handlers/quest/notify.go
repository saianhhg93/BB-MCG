// Open-sourced by BaoLT

package quest

import (
	appquest "mcgame-server/internal/application/quest"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type QuestNotifyHelper struct {
	questService *appquest.Service
	gameData     *gamedata.Manager
	logger       *zap.Logger
}

func NewQuestNotifyHelper(qs *appquest.Service, gd *gamedata.Manager, logger *zap.Logger) *QuestNotifyHelper {
	return &QuestNotifyHelper{
		questService: qs,
		gameData:     gd,
		logger:       logger,
	}
}

func (h *QuestNotifyHelper) charClassID(ctx *rtmp.RPCContext, charID int64) int {
	if h.questService == nil || ctx == nil {
		return 0
	}
	char, err := h.questService.GetCharacter(ctx.Context, charID)
	if err != nil || char == nil {
		return 0
	}
	return char.ClassID
}

func (h *QuestNotifyHelper) PushCollectQuestNpcStates(ctx *rtmp.RPCContext, charID int64) {
	if h.questService == nil || h.gameData == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	activeQuests, err := h.questService.GetActiveQuests(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("Failed to get active quests for collect state push", zap.Error(err))
		return
	}
	classID := h.charClassID(ctx, charID)
	seenNPCs := make(map[int]bool)
	for _, qp := range activeQuests {
		if !appquest.HasCollectObjective(qp) {
			continue
		}
		questTemplate := h.gameData.GetQuest(qp.QuestID)
		if questTemplate == nil {
			continue
		}
		finishNPC := appquest.EffectiveFinishNPC(h.gameData, questTemplate, classID)
		if finishNPC <= 0 || seenNPCs[finishNPC] {
			continue
		}
		seenNPCs[finishNPC] = true
		state := h.calculateNpcQuestStateInMemory(ctx, charID, finishNPC, activeQuests)
		if ctx.Connection.ShouldSendNpcQuestState(finishNPC, state) {
			if err := ctx.Connection.SendCallback("onSetNpcState", finishNPC, state); err != nil {
				h.logger.Warn("Failed to push collect NPC state callback", zap.Int("npc_id", finishNPC), zap.Error(err))
			}
		}
	}
}

func (h *QuestNotifyHelper) calculateNpcQuestStateInMemory(ctx *rtmp.RPCContext, charID int64, npcID int, activeQuests []*domainquest.QuestProgress) int {
	bestState := -1
	classID := h.charClassID(ctx, charID)
	activeQuestIDs := make(map[int]bool, len(activeQuests))
	for _, qp := range activeQuests {
		activeQuestIDs[qp.QuestID] = true
		questTemplate := h.gameData.GetQuest(qp.QuestID)
		if questTemplate == nil || appquest.EffectiveFinishNPC(h.gameData, questTemplate, classID) != npcID {
			continue
		}
		if h.questService.EvaluateQuestCompleteInMemory(ctx.Context, qp) {
			return 104
		}
		if bestState == -1 {
			bestState = 103
		}
	}
	return h.resolveAcceptableNpcState(ctx, charID, npcID, activeQuestIDs, bestState)
}

func (h *QuestNotifyHelper) PushNpcQuestStates(ctx *rtmp.RPCContext, charID int64, npcIDs []int) {
	if h.questService == nil || h.gameData == nil {
		return
	}

	uniqueNpcs := make(map[int]bool)
	for _, id := range npcIDs {
		if id > 0 {
			uniqueNpcs[id] = true
		}
	}

	for npcID := range uniqueNpcs {
		state := h.CalculateNpcQuestState(ctx, charID, npcID)
		if ctx.Connection != nil {
			ctx.Connection.RecordNpcQuestState(npcID, state)
		}
		if err := ctx.Connection.SendCallback("onSetNpcState", npcID, state); err != nil {
			h.logger.Warn("Failed to push NPC state callback", zap.Int("npc_id", npcID), zap.Error(err))
		}
	}
}

func (h *QuestNotifyHelper) PushNpcQuestStatesByMap(ctx *rtmp.RPCContext, charID int64, mapID int) {
	if h.gameData == nil {
		return
	}

	mapCreatures := h.gameData.GetCache().GetMapCreaturesByMapID(mapID)
	npcIDs := make([]int, 0)
	for _, mc := range mapCreatures {
		if mc != nil && mc.Cid > 0 {
			npcIDs = append(npcIDs, int(mc.Cid))
		}
	}

	h.PushNpcQuestStates(ctx, charID, npcIDs)
}

func (h *QuestNotifyHelper) CalculateNpcQuestState(ctx *rtmp.RPCContext, charID int64, npcID int) int {
	activeQuests, _ := h.questService.GetActiveQuests(ctx.Context, charID)
	if activeQuests == nil {
		activeQuests = []*domainquest.QuestProgress{}
	}

	bestState := -1
	classID := h.charClassID(ctx, charID)
	activeQuestIDs := make(map[int]bool, len(activeQuests))

	for _, qp := range activeQuests {
		activeQuestIDs[qp.QuestID] = true

		questTemplate := h.gameData.GetQuest(qp.QuestID)
		if questTemplate == nil {
			continue
		}

		if appquest.EffectiveFinishNPC(h.gameData, questTemplate, classID) == npcID {
			if qp.IsComplete() {
				return 104
			}
			if bestState == -1 {
				bestState = 103
			}
		}
	}

	return h.resolveAcceptableNpcState(ctx, charID, npcID, activeQuestIDs, bestState)
}

func (h *QuestNotifyHelper) resolveAcceptableNpcState(ctx *rtmp.RPCContext, charID int64, npcID int, activeQuestIDs map[int]bool, bestState int) int {
	char, err := h.questService.GetCharacter(ctx.Context, charID)
	if err != nil {
		return bestState
	}

	completedIDs, _ := h.questService.GetCompletedQuestIDs(ctx.Context, charID)
	completedMap := make(map[int]bool)
	for _, id := range completedIDs {
		completedMap[id] = true
	}

	allQuests := h.gameData.GetAllQuests()
	for _, questTemplate := range allQuests {
		if questTemplate == nil || int(questTemplate.StartNPC) != npcID {
			continue
		}

		questID := int(questTemplate.ID)
		if completedMap[questID] {
			continue
		}
		if activeQuestIDs[questID] {
			continue
		}

		canAccept, _ := h.questService.CanAcceptQuestWithSnapshot(ctx.Context, char, questTemplate, activeQuestIDs, completedMap)
		if canAccept {
			if bestState == -1 || bestState == 103 {
				bestState = 102
			}
		}
	}

	if bestState == -1 || bestState == 103 {
		if master := h.questService.FindClassMasterNPC(char.ClassID); master != nil && int(master.ID) == npcID {
			if h.questService.CanShowClassQuestMarker(ctx.Context, char, activeQuestIDs, completedMap) {
				bestState = 102
			}
		}
	}

	return bestState
}
