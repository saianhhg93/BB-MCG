// Class quest (type 3, FIX_84) helpers for TakeQuest/TakeBuildQuest map validation and FinishQuest checks.
package quest

import (
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) characterClassID(ctx *rtmp.RPCContext, charID int64, cached *domainchar.Character) int {
	if cached != nil {
		return cached.ClassID
	}
	if h.questService == nil || ctx == nil {
		return 0
	}
	c, err := h.questService.GetCharacter(ctx.Context, charID)
	if err != nil || c == nil {
		return 0
	}
	return c.ClassID
}

func (h *Handler) validateClassQuestAcceptMap(ctx *rtmp.RPCContext, charID int64, questID int) (string, bool) {
	if h.questService == nil {
		return "", true
	}
	tpl := h.questService.GetQuestTemplate(questID)
	if tpl == nil || int(tpl.Type) != predef.QuestTypeClass {
		return "", true
	}
	char, err := h.questService.GetCharacter(ctx.Context, charID)
	if err != nil || char == nil || char.ClassID <= 0 {
		return appquest.MsgClassQuestNoClan, false
	}
	master := h.questService.FindClassMasterNPC(char.ClassID)
	if master == nil {
		return appquest.MsgClassQuestNoClan, false
	}
	curMapID := 0
	if ctx != nil && ctx.Connection != nil {
		curMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if curMapID <= 0 {
		curMapID = char.MapID
	}
	if int(master.PosMapID) > 0 && curMapID != int(master.PosMapID) {
		return "Hãy tới gặp " + master.Name + " để nhận nhiệm vụ gia tộc.", false
	}
	return "", true
}

func (h *Handler) validateClassQuestFinishMap(ctx *rtmp.RPCContext, charID int64, questID int) (string, bool) {
	if h.questService == nil || h.gameDataManager == nil {
		return "", true
	}
	tpl := h.questService.GetQuestTemplate(questID)
	if tpl == nil || int(tpl.Type) != predef.QuestTypeClass {
		return "", true
	}
	char, err := h.questService.GetCharacter(ctx.Context, charID)
	if err != nil || char == nil {
		return appquest.MsgClassQuestNoClan, false
	}
	finishNPCID := appquest.EffectiveFinishNPC(h.gameDataManager, tpl, char.ClassID)
	npcTpl := h.gameDataManager.GetNPC(finishNPCID)
	if npcTpl == nil {
		return appquest.MsgClassQuestNoClan, false
	}
	curMapID := 0
	if ctx != nil && ctx.Connection != nil {
		curMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if curMapID <= 0 {
		curMapID = char.MapID
	}
	if int(npcTpl.PosMapID) > 0 && curMapID != int(npcTpl.PosMapID) {
		mapName := "bản đồ đích"
		if mapTpl := h.gameDataManager.GetMap(int(npcTpl.PosMapID)); mapTpl != nil && mapTpl.Name != "" {
			mapName = mapTpl.Name
		}
		return "Hãy tới gặp " + npcTpl.Name + " ở " + mapName + " để trả nhiệm vụ.", false
	}
	return "", true
}
