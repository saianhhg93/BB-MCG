// Class quest Patrol (6701-6714) and Traitor (6801-6806) battle menu and script handlers (FIX_84 D).
package npc

import (
	"fmt"
	"strconv"
	"strings"

	appcombat "mcgame-server/internal/application/combat"
	appquest "mcgame-server/internal/application/quest"
	"mcgame-server/internal/domain/creature"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	classPatrolHPPercent       = 20
	classPatrolAttackPercent   = 15
	classPatrolDefensePercent  = 25
	classTraitorHPPercent      = 20
	classTraitorAttackPercent  = 25
	classTraitorDefensePercent = 25
)

func scaleClassBattleStat(value, pct int) int {
	if value <= 0 {
		return 0
	}
	scaled := (value * pct) / 100
	if scaled < 1 {
		return 1
	}
	return scaled
}

func applyClassQuestBattleScale(questID int, tpl appcombat.NPCTemplateData) appcombat.NPCTemplateData {
	cat, ok := appquest.ClassQuestCategoryOf(questID)
	if !ok {
		return tpl
	}
	hpPct, atkPct, defPct := 0, 0, 0
	switch cat {
	case appquest.ClassQuestCatPatrol:
		hpPct, atkPct, defPct = classPatrolHPPercent, classPatrolAttackPercent, classPatrolDefensePercent
	case appquest.ClassQuestCatTraitor:
		hpPct, atkPct, defPct = classTraitorHPPercent, classTraitorAttackPercent, classTraitorDefensePercent
	default:
		return tpl
	}
	tpl.Life = scaleClassBattleStat(tpl.Life, hpPct)
	tpl.Attack = scaleClassBattleStat(tpl.Attack, atkPct)
	tpl.MagicAttack = scaleClassBattleStat(tpl.MagicAttack, atkPct)
	tpl.RawDefense, tpl.Defense = appcombat.ScaleRawDefenseForLevel(tpl.RawDefenseOrDefense(), tpl.Level, defPct)
	tpl.RawMagicDefense, tpl.MagicDefense = appcombat.ScaleRawDefenseForLevel(tpl.RawMagicDefenseOrDefense(), tpl.Level, defPct)
	return tpl
}

func (h *Handler) startClassQuestBattle(ctx *rtmp.RPCContext, characterID int64, questID int, creatureIDs []int) (bool, interface{}, error) {
	encounterLevel := h.questEncounterLevel(questID)
	enemyTemplates := make([]appcombat.NPCTemplateData, 0, len(creatureIDs))
	for _, cid := range creatureIDs {
		var tpl appcombat.NPCTemplateData
		var err error
		if encounterLevel > 0 {
			tpl, err = h.combatService.BuildCreatureTemplateAtLevel(ctx.Context, characterID, cid, encounterLevel)
		} else {
			tpl, err = h.combatService.BuildCreatureTemplateForCharacter(ctx.Context, characterID, cid)
		}
		if err != nil {
			return true, rtmp.ErrorToResponse(err), nil
		}
		enemyTemplates = append(enemyTemplates, applyClassQuestBattleScale(questID, tpl))
	}
	return h.launchQuestBattle(ctx, characterID, enemyTemplates)
}

func (h *Handler) sendClassQuestBattleMenu(ctx *rtmp.RPCContext, npcTpl *models.NpcTemplate, qp *domainquest.QuestProgress, qTpl *models.QuestTemplate) {
	if ctx == nil || ctx.Connection == nil || npcTpl == nil || qp == nil || qTpl == nil {
		return
	}
	npcID := int(npcTpl.ID)
	npcName := npcTpl.Name
	if npcName == "" {
		npcName = fmt.Sprintf("NPC %d", npcID)
	}
	options := []map[string]interface{}{
		{
			"label": fmt.Sprintf("Vào trận: %s", qTpl.Name),
			"func":  fmt.Sprintf("class_quest_battle_%d_%d", npcID, qp.QuestID),
		},
		{
			"label": "Nhiệm vụ",
			"func":  npcInteractionFuncID(npcID),
		},
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, "Bạn muốn thực hiện thao tác nào?", options); err != nil && h.logger != nil {
		h.logger.Error("Failed to send class quest battle menu", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) handleClassQuestBattleScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	const prefix = "class_quest_battle_"
	if !strings.HasPrefix(funcID, prefix) {
		return false, nil
	}
	parts := strings.Split(strings.TrimPrefix(funcID, prefix), "_")
	if len(parts) != 2 {
		return true, nil
	}
	npcID, err1 := strconv.Atoi(parts[0])
	questID, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || npcID <= 0 || !appquest.IsClassBattleQuest(questID) {
		return true, nil
	}
	if h.gameData == nil || h.combatService == nil || h.questService == nil {
		return true, nil
	}
	npcTpl := h.gameData.GetNPC(npcID)
	char := h.characterForClassQuest(ctx.Context, characterID)
	if npcTpl == nil || int(npcTpl.Type) != int(creature.NPCTypeClassQuest) || char == nil || char.ClassID <= 0 || int(npcTpl.ClassID) != char.ClassID {
		return true, nil
	}
	curMapID := 0
	if ctx != nil && ctx.Connection != nil {
		curMapID, _ = ctx.Connection.GetSceneInfo()
	}
	if curMapID <= 0 {
		curMapID = char.MapID
	}
	if int(npcTpl.PosMapID) > 0 && curMapID != int(npcTpl.PosMapID) {
		return true, nil
	}
	activeQuests, err := h.questService.GetActiveQuests(ctx.Context, characterID)
	if err != nil {
		return true, nil
	}
	var matched *domainquest.QuestProgress
	for _, qp := range activeQuests {
		if qp != nil && qp.QuestID == questID && !qp.IsComplete() {
			matched = qp
			break
		}
	}
	if matched == nil {
		return true, nil
	}
	targets, sawKill := incompleteKillObjectiveTargets(matched.Objectives)
	if len(targets) == 0 && !sawKill {
		for _, req := range h.gameData.GetQuestRequire(questID) {
			if int(req.Kind) == 2 && int(req.ItemID) > 0 {
				targets = append(targets, int(req.ItemID))
			}
		}
	}
	if len(targets) == 0 {
		return true, nil
	}
	_, _, startErr := h.startClassQuestBattle(ctx, characterID, questID, []int{targets[0]})
	return true, startErr
}
