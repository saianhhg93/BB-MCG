// Open-sourced by BaoLT

// Combat battle flow handlers.
package combat

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const randomEncounterCooldown = 4 * time.Second

func (h *Handler) HitNpc(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var npcID int
	switch v := args[0].(type) {
	case float64:
		npcID = int(v)
	case int:
		npcID = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	playerInFront := ctx.Connection == nil || ctx.Connection.IsPlayerInFront()
	currentMapID, _ := ctx.Connection.GetSceneInfo()
	channelID := 0
	if ctx.Connection != nil {
		channelID = ctx.Connection.GetChannelID()
	}
	roster := h.eligibleBattleRoster(ctx.Context, characterID, currentMapID)

	var battle *combatdomain.Battle
	if len(roster) > 1 {
		npcTemplates, bossCtx, templateErr := h.combatService.BuildNPCTemplatesForCharacter(ctx.Context, characterID, npcID)
		if templateErr != nil {
			return rtmp.ErrorToResponse(templateErr), nil
		}
		battle, err = h.combatService.StartPVEBattleWithRoster(ctx.Context, roster, currentMapID, channelID, npcTemplates, playerInFront)
		if err == nil && battle != nil && bossCtx != nil {
			battle.BossCtx = bossCtx
		}
	} else {
		battle, err = h.combatService.StartPVEBattle(ctx.Context, characterID, npcID, channelID, playerInFront)
	}
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("PVE battle initiated",
		zap.Int64("character_id", characterID),
		zap.Int("npc_id", npcID),
		zap.Int64s("roster", roster),
		zap.Bool("player_in_front", playerInFront),
		zap.String("battle_id", battle.ID))

	battleDTO := battle.ToDTO()
	onBattleStartData := h.notifyBattleStarted(battle)

	h.logger.Info("Sending onBattleStart",
		zap.String("battle_field_id", battle.BattleFieldID),
		zap.Bool("player_in_front", playerInFront),
		zap.Any("onBattleStartData", onBattleStartData))

	return map[string]interface{}{
		"success":    true,
		"battleId":   battle.ID,
		"battleData": battleDTO,
	}, nil
}

func (h *Handler) CombatAction(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 4 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var battleID string
	var actionType, skillID int
	var targetID string

	switch v := args[0].(type) {
	case string:
		battleID = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	switch v := args[1].(type) {
	case float64:
		actionType = int(v)
	case int:
		actionType = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	switch v := args[2].(type) {
	case float64:
		skillID = int(v)
	case int:
		skillID = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	switch v := args[3].(type) {
	case string:
		targetID = v
	case float64:
		targetID = string(rune(int(v)))
	case int:
		targetID = string(rune(v))
	default:
		targetID = ""
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	playerAction, err := h.combatService.ExecuteAction(
		ctx.Context,
		battleID,
		fmt.Sprintf("%d", characterID),
		combatdomain.ActionType(actionType),
		skillID,
		targetID,
	)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	battle, err := h.combatService.GetBattleForCleanup(battleID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	var npcActions []*combatdomain.BattleAction
	if battle.IsActive() {
		npcActions = h.combatService.ProcessNPCTurn(ctx.Context, battle)
	}

	actionDTOs := make([]map[string]interface{}, 0)
	actionDTOs = append(actionDTOs, playerAction.ToDTO())
	for _, action := range npcActions {
		actionDTOs = append(actionDTOs, action.ToDTO())
	}

	response := map[string]interface{}{
		"success":      true,
		"battleId":     battleID,
		"round":        battle.CurrentRound,
		"actions":      actionDTOs,
		"participants": nil,
	}

	participants := make([]map[string]interface{}, len(battle.Participants))
	for index, participant := range battle.Participants {
		participants[index] = participant.ToDTO()
	}
	response["participants"] = participants

	if battle.IsEnded() && battle.Result != nil {
		response["battleEnded"] = true
		response["result"] = battle.Result.ToDTO()
	}

	h.logger.Debug("Combat action processed",
		zap.String("battle_id", battleID),
		zap.Int64("character_id", characterID),
		zap.Int("skill_id", skillID))

	return response, nil
}

func (h *Handler) GetBattleInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	var battleID string
	characterID := ""
	if ctx != nil {
		characterID = ctx.CharacterID
	}

	if len(args) >= 1 && args[0] != nil {
		switch v := args[0].(type) {
		case string:
			battleID = v
		}
	}

	if battleID == "" && ctx != nil && ctx.Connection != nil {
		battleID = ctx.Connection.GetBattleID()
	}

	if battleID == "" {
		return emptyBattleInfoResponse(), nil
	}

	battle, err := h.lookupBattleForInfo(battleID)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrNotFound) {
			h.logger.Debug("Battle info requested after battle cleanup",
				zap.String("battle_id", battleID),
				zap.String("character_id", characterID))
			return emptyBattleInfoResponse(), nil
		}

		h.logger.Warn("Failed to load battle info",
			zap.String("battle_id", battleID),
			zap.String("character_id", characterID),
			zap.Error(err))
		return rtmp.ErrorToResponse(err), nil
	}

	return buildBattleInfoResponse(battle), nil
}

func (h *Handler) lookupBattleForInfo(battleID string) (*combatdomain.Battle, error) {
	if h.battleInfoLookup != nil {
		return h.battleInfoLookup(battleID)
	}
	if h.combatService == nil {
		return nil, pkgerrors.ErrNotFound
	}

	return h.combatService.GetBattleForCleanup(battleID)
}

func buildBattleInfoResponse(battle *combatdomain.Battle) map[string]interface{} {
	if battle == nil {
		return emptyBattleInfoResponse()
	}

	response := make(map[string]interface{}, len(battle.Participants))
	for _, participant := range battle.Participants {
		if participant == nil {
			continue
		}

		response[strconv.Itoa(participant.Position)] = map[string]interface{}{
			"keepRound": map[string]interface{}{},
		}
	}

	if len(response) == 0 {
		return emptyBattleInfoResponse()
	}

	return response
}

func emptyBattleInfoResponse() map[string]interface{} {
	return map[string]interface{}{}
}

func (h *Handler) EndBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	var battleID string
	if len(args) >= 1 && args[0] != nil {
		switch v := args[0].(type) {
		case string:
			battleID = v
		}
	}
	if battleID == "" {
		battleID = ctx.Connection.GetBattleID()
	}
	if battleID == "" {
		return map[string]interface{}{
			"success": true,
			"rewards": map[string]interface{}{
				"exp":   0,
				"money": 0,
				"items": []interface{}{},
			},
		}, nil
	}

	battle, err := h.combatService.GetBattleForCleanup(battleID)
	if err != nil {
		if h.battleService != nil {
			h.battleService.ClearBattleDeadlines(battleID)
		}
		ctx.Connection.ClearBattle()
		ctx.Connection.SendCallback("onSetCharState", map[string]interface{}{
			"cid":   ctx.CharacterID,
			"state": clientCharStateNormal,
		})
		h.broadcastSceneCharState(ctx.Connection, ctx.CharacterID, clientCharStateNormal)
		h.logger.Warn("Battle not found on battlePlayEnd, cleared connection state",
			zap.String("battle_id", battleID),
			zap.String("character_id", ctx.CharacterID),
			zap.Error(err))
		return map[string]interface{}{
			"success": true,
			"rewards": map[string]interface{}{
				"exp":   0,
				"money": 0,
				"items": []interface{}{},
			},
		}, nil
	}

	characterID, parseErr := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if parseErr == nil && !battle.HasPlayerParticipant(characterID) {
		h.logger.Warn("Rejected battlePlayEnd for non-participant",
			zap.String("battle_id", battleID),
			zap.Int64("char_id", characterID))
		if ctx.Connection != nil && ctx.Connection.GetBattleID() == battleID {
			ctx.Connection.ClearBattle()
			_ = ctx.Connection.SendCallback("onSetCharState", map[string]interface{}{
				"cid":   ctx.CharacterID,
				"state": clientCharStateNormal,
			})
		}
		return map[string]interface{}{
			"success": false,
			"rewards": map[string]interface{}{
				"exp":   0,
				"money": 0,
				"items": []interface{}{},
			},
		}, nil
	}

	callerID := int64(0)
	if parseErr == nil {
		callerID = characterID
	}
	h.closeActiveBattle(ctx.Context, battle, callerID)

	if parseErr == nil {
		allowed, firstClaim := battle.ClaimBattleEnd(characterID)
		if !allowed {
			h.logger.Warn("Rejected battlePlayEnd for non-participant or active battle",
				zap.String("battle_id", battleID),
				zap.Int64("char_id", characterID))
			if ctx.Connection != nil && ctx.Connection.GetBattleID() == battleID {
				ctx.Connection.ClearBattle()
				_ = ctx.Connection.SendCallback("onSetCharState", map[string]interface{}{
					"cid":   ctx.CharacterID,
					"state": clientCharStateNormal,
				})
			}
			return map[string]interface{}{
				"success": false,
				"rewards": map[string]interface{}{
					"exp":   0,
					"money": 0,
					"items": []interface{}{},
				},
			}, nil
		}
		if !firstClaim {
			if ctx.Connection != nil {
				curBattleID := ctx.Connection.GetBattleID()
				if curBattleID == "" || curBattleID == battleID {
					ctx.Connection.ClearBattle()
					_ = ctx.Connection.SendCallback("onSetCharState", map[string]interface{}{
						"cid":   ctx.CharacterID,
						"state": clientCharStateNormal,
					})
					h.broadcastSceneCharState(ctx.Connection, ctx.CharacterID, clientCharStateNormal)
				}
			}
			if h.postBattleClear != nil {
				h.postBattleClear(ctx.Context, characterID)
			}
			if ctx.Connection.IsWebSocket() {
				return nil, nil
			}
			return map[string]interface{}{
				"success": true,
				"rewards": map[string]interface{}{
					"exp":   0,
					"money": 0,
					"items": []interface{}{},
				},
			}, nil
		}
	}

	if parseErr == nil {
		updatedQuests, questKill := h.collectQuestKillUpdates(ctx.Context, characterID, battle)
		classID := 0
		if h.questService != nil {
			if c, cErr := h.questService.GetCharacter(ctx.Context, characterID); cErr == nil && c != nil {
				classID = c.ClassID
			}
		}
		for _, questProgress := range updatedQuests {
			if questProgress.IsComplete() && h.questNotify != nil && h.gameData != nil {
				questTemplate := h.gameData.GetQuest(questProgress.QuestID)
				if questTemplate != nil {
					finishNPC := appquest.EffectiveFinishNPC(h.gameData, questTemplate, classID)
					if finishNPC > 0 {
						h.questNotify.PushNpcQuestStates(ctx, characterID, []int{finishNPC})
					}
				}
			}
		}
		if len(questKill) > 0 {
			if err := ctx.Connection.SendCallback("onUpdateQuestKill", questKill); err != nil {
				h.logger.Warn("Failed to send onUpdateQuestKill callback",
					zap.Int64("char_id", characterID),
					zap.Error(err))
			}
		}
		callerSide, hasSide := battle.ParticipantSide(characterID)
		callerWon := battle.Result != nil && hasSide && battle.Result.WinnerSide == callerSide
		if h.instanceVictory != nil && callerWon && callerSide == combatdomain.SidePlayer {
			h.instanceVictory.OnInstanceBattleWon(ctx, characterID, battle)
		}
		if h.stagePlayEnd != nil && battle.BossCtx != nil && battle.BossCtx.Source == "stage" {
			h.stagePlayEnd.OnStageBattlePlayEnd(ctx, characterID, battle)
		}
		if h.eventBus != nil {
			h.eventBus.EmitBattleEnded(ctx.Context, characterID, int(battle.BattleType), callerWon)
			if callerWon {
				opposingSide := combatdomain.SideEnemy
				if callerSide == combatdomain.SideEnemy {
					opposingSide = combatdomain.SidePlayer
				}
				for _, enemy := range battle.GetParticipantsBySide(opposingSide) {
					if enemy != nil && enemy.EntityType == combatdomain.ParticipantTypeCreature {
						h.eventBus.EmitMonsterKilled(ctx.Context, characterID, enemy.EntityID, 1)
					}
				}
			}
		}
	}

	var starInstanceResponse interface{}
	battleResult := 0
	if battle.Result != nil && battle.Result.WinnerSide == combatdomain.SidePlayer {
		battleResult = 1
	}
	isStarWin := battle.EndMarkerType(battleResult) == 1
	if battle.BattleType == combatdomain.BattleTypeStarInstance && characterID != 0 {
		deaths := 0
		for _, p := range battle.Participants {
			if p.Side == combatdomain.SidePlayer && p.CurrentHP <= 0 {
				deaths++
			}
		}
		var elapsedMs int64
		if battle.StartedAt != nil && !battle.StartedAt.IsZero() {
			elapsedMs = int64(time.Since(*battle.StartedAt).Milliseconds())
			if elapsedMs < 0 {
				elapsedMs = 0
			}
		}
		elapsedSec := elapsedMs / 1000
		win := battleResult == 1
		if h.starInstanceService != nil {
			siResult, siErr := h.starInstanceService.OnBattleEnd(ctx.Context, characterID, battle.WarMapSid, battle.WarMapLevel, deaths, elapsedSec, win)
			if siErr != nil {
				h.logger.Error("StarInstance OnBattleEnd failed",
					zap.Int64("char_id", characterID),
					zap.Error(siErr))
				if isStarWin {
					starInstanceResponse = map[string]interface{}{
						"r": 1,
						"s": map[string]interface{}{
							"id":    battle.WarMapSid,
							"level": battle.WarMapLevel,
							"score": 0,
							"time":  int(elapsedMs),
							"die":   deaths,
						},
					}
				}
			} else {
				_ = ctx.Connection.SendCallback("setStarPoint", siResult.NewStarPnt)
				rVal := 0
				if win {
					rVal = 1
				}
				starInstanceResponse = map[string]interface{}{
					"r": rVal,
					"s": map[string]interface{}{
						"id":    battle.WarMapSid,
						"level": battle.WarMapLevel,
						"score": siResult.Score,
						"time":  int(elapsedMs),
						"die":   deaths,
					},
				}
			}
		} else if isStarWin {
			starInstanceResponse = map[string]interface{}{
				"r": 1,
				"s": map[string]interface{}{
					"id":    battle.WarMapSid,
					"level": battle.WarMapLevel,
					"score": 0,
					"time":  int(elapsedMs),
					"die":   deaths,
				},
			}
		}
	}

	result := battle.Result
	if result == nil {
		result = &combatdomain.BattleResult{
			WinnerSide:       combatdomain.SideEnemy,
			ItemRewards:      []combatdomain.ItemDrop{},
			PetRewards:       []combatdomain.PetReward{},
			CharacterRewards: map[int64]*combatdomain.CharacterReward{},
		}
	}
	characterID, _ = strconv.ParseInt(ctx.CharacterID, 10, 64)
	rewardDTO := result.ToDTOForCharacter(characterID)
	playerParticipant := battle.GetParticipant(fmt.Sprintf("%d", characterID))
	if playerParticipant != nil {
		char, charErr := h.charService.GetByID(ctx.Context, characterID)
		if charErr == nil {
			if playerParticipant.CurrentHP > 0 || char.CurrentHP <= 0 {
				char.CurrentHP = playerParticipant.CurrentHP
				char.CurrentMP = playerParticipant.CurrentMP
			}
			char.CurrentSP = combatdomain.ClampSP(playerParticipant.CurrentSP, playerParticipant.MaxSP)
			if err := h.charService.Save(ctx.Context, char); err != nil {
				h.logger.Warn("Failed to save character HP after battle", zap.Error(err))
			} else {
				rewardSnapshot := result.CharacterReward(characterID)
				expReward := int64(0)
				leveledUp := false
				skills := []map[string]interface{}{}
				if rewardSnapshot != nil {
					expReward = rewardSnapshot.ExpReward
					leveledUp = rewardSnapshot.LeveledUp
				}
				if leveledUp && h.skillService != nil {
					loadedSkills, skillErr := h.skillService.GetSkillsForCallback(ctx.Context, characterID)
					if skillErr != nil {
						h.logger.Warn("Failed to build skill callback payload after battle level up",
							zap.Int64("character_id", characterID),
							zap.Error(skillErr))
					} else {
						skills = loadedSkills
					}
				}
				var bonusesPtr *domainchar.EquipmentStatBonuses
				if h.itemService != nil {
					bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, characterID)
					bonusesPtr = &bonuses
				}
				sendBattleCharacterProgressCallbacks(ctx.Connection, char, expReward, leveledUp, bonusesPtr, skills)
				battlePet, hasBattlePet := playerBattlePetParticipantByOwner(battle.Participants, ctx.CharacterID)
				if hasBattlePet && h.petService != nil {
					refreshedPet, petErr := h.petService.GetPetDetail(ctx.Context, characterID, battlePet.EntityID)
					if petErr != nil {
						h.logger.Warn("Failed to load battle pet for progress refresh",
							zap.Int64("character_id", characterID),
							zap.Error(petErr))
					} else if refreshedPet != nil {
						sendBattlePetProgressCallbacks(ctx.Connection, refreshedPet, refreshedPet.Level > battlePet.Level)
					}
				}
				sendBattleRewardItemCallbacks(ctx.Connection, rewardDTO, h.gameData)
				if pets, ok := rewardDTO["pets"].([]map[string]interface{}); ok {
					for _, petReward := range pets {
						if petData, ok := petReward["pet"].(map[string]interface{}); ok {
							_ = rtmp.SendOnAddPet(ctx.Connection, petData, 0, "", 400*time.Millisecond)
						}
					}
				}
				if h.itemService != nil {
					rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)
				}
			}
		}
	}

	rtmputils.SendBattleEndCharacterSP(ctx.Connection, ctx.CharacterID, battle.Participants, h.logger)

	if h.battleService != nil {
		h.battleService.ClearBattleDeadlines(battleID)
	}

	ctx.Connection.ClearBattle()
	ctx.Connection.SendCallback("onSetCharState", map[string]interface{}{
		"cid":   ctx.CharacterID,
		"state": clientCharStateNormal,
	})
	h.broadcastSceneCharState(ctx.Connection, ctx.CharacterID, clientCharStateNormal)
	ctx.Connection.SetRandomEncounterCooldown(ctx.Timestamp.Add(randomEncounterCooldown))
	h.combatService.AckBattleCleanup(battleID, characterID)
	if parseErr == nil && h.postBattleClear != nil {
		h.postBattleClear(ctx.Context, characterID)
	}

	h.logger.Info("Battle play ended",
		zap.String("battle_id", battleID),
		zap.Int64("exp_reward", result.ExpReward),
		zap.Int64("money_reward", result.MoneyReward))

	if ctx != nil && ctx.Connection != nil && ctx.Connection.IsWebSocket() && battle.EndMarkerType(battleResult) == 0 {
		return nil, nil
	}

	if starInstanceResponse != nil {
		return starInstanceResponse, nil
	}

	return map[string]interface{}{
		"success": true,
		"rewards": rewardDTO,
	}, nil
}

func incrementQuestKillCount(current interface{}) int {
	switch typed := current.(type) {
	case int:
		return typed + 1
	case int32:
		return int(typed) + 1
	case int64:
		return int(typed) + 1
	case float64:
		return int(typed) + 1
	default:
		return 1
	}
}

func (h *Handler) collectQuestKillUpdates(ctx context.Context, characterID int64, battle *combatdomain.Battle) ([]*domainquest.QuestProgress, map[string]interface{}) {
	if h.questService == nil || battle == nil {
		return nil, nil
	}

	winner := combatdomain.SideEnemy
	switch {
	case battle.Result != nil:
		winner = battle.Result.WinnerSide
	case battle.IsActive():
		ended, resolvedWinner := battle.CheckVictory()
		if !ended {
			return nil, nil
		}
		winner = resolvedWinner
	default:
		return nil, nil
	}

	if winner != combatdomain.SidePlayer {
		return nil, nil
	}

	enemies := battle.GetParticipantsBySide(combatdomain.SideEnemy)
	questKill := map[string]interface{}{}
	updatedQuests := make([]*domainquest.QuestProgress, 0)
	for _, enemy := range enemies {
		if enemy.EntityType != combatdomain.ParticipantTypeCreature {
			continue
		}

		entityID := strconv.FormatInt(enemy.EntityID, 10)
		questKill[entityID] = incrementQuestKillCount(questKill[entityID])

		quests, err := h.questService.OnMonsterKilled(ctx, characterID, int(enemy.EntityID))
		if err != nil {
			h.logger.Warn("Failed to update quest progress", zap.Error(err))
			continue
		}
		updatedQuests = append(updatedQuests, quests...)
	}

	return updatedQuests, questKill
}

func (h *Handler) LearnSkill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	skillID, ok := parseFlexibleSkillInt(args[0])
	if !ok || skillID <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	if response, handled, handlerErr := h.tryUpgradeLifeSkill(ctx, characterID, skillID); handled || handlerErr != nil {
		return response, handlerErr
	}

	if h.skillService == nil {
		return false, nil
	}

	position, positionProvided, err := parseSkillLearnPosition(args)
	if err != nil {
		return nil, err
	}

	charSkill, err := h.skillService.UpgradeSkill(ctx.Context, characterID, skillID)
	if err != nil {
		h.logger.Warn("Failed to learn or upgrade skill",
			zap.Int64("character_id", characterID),
			zap.Int("skill_id", skillID),
			zap.Error(err))
		return false, nil
	}

	if positionProvided {
		if err := h.skillService.ApplySkillPosition(ctx.Context, characterID, charSkill.SkillID, position); err != nil {
			h.logger.Warn("Failed to apply skill position",
				zap.Int64("character_id", characterID),
				zap.Int("skill_id", charSkill.SkillID),
				zap.Error(err))
		}
	}

	h.sendSkillStateUpdate(ctx, characterID)
	h.pushSkillCharacterRefresh(ctx, characterID)

	h.logger.Info("Skill learned",
		zap.Int64("character_id", characterID),
		zap.Int("skill_id", skillID))

	return true, nil
}

func (h *Handler) LearnSkillFromNPC(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) >= 2 {
		return h.LearnSkill(ctx, []interface{}{args[1]})
	}
	if len(args) == 1 {
		return h.LearnSkill(ctx, []interface{}{args[0]})
	}
	return false, pkgerrors.ErrInvalidArgs
}

func parseFlexibleSkillInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case float64:
		return int(v), true
	case float32:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case int32:
		return int(v), true
	case uint:
		return int(v), true
	case uint64:
		return int(v), true
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return 0, false
		}
		n, err := strconv.Atoi(trimmed)
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}

func parseSkillLearnPosition(args []interface{}) (*int, bool, error) {
	if len(args) < 2 || args[1] == nil {
		return nil, false, nil
	}

	switch v := args[1].(type) {
	case float64:
		position := int(v)
		if position <= 0 {
			return nil, false, nil
		}
		return &position, true, nil
	case int:
		position := v
		if position <= 0 {
			return nil, false, nil
		}
		return &position, true, nil
	case int64:
		position := int(v)
		if position <= 0 {
			return nil, false, nil
		}
		return &position, true, nil
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil, false, nil
		}
		position, err := strconv.Atoi(trimmed)
		if err != nil || position <= 0 {
			return nil, false, nil
		}
		return &position, true, nil
	case bool:
		return nil, false, nil
	default:
		return nil, false, pkgerrors.ErrInvalidArgs
	}
}

func shouldResolveDefeatedPlayerBattle(battle *combatdomain.Battle, characterID int64) bool {
	if battle == nil || !battle.IsActive() {
		return false
	}

	player := battle.GetParticipant(fmt.Sprintf("%d", characterID))
	return player != nil && !player.IsAlive
}

func (h *Handler) BattleReplayEnd(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("Battle replay ended",
		zap.String("character_id", ctx.CharacterID))
	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) WatchBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var battleID string
	switch v := args[0].(type) {
	case string:
		battleID = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	if battleID == "" {
		return map[string]interface{}{
			"success": false,
			"error":   "missing_battle_id",
		}, nil
	}

	battle, err := h.combatService.GetBattle(battleID)
	if err != nil {
		h.logger.Warn("WatchBattle: battle not found",
			zap.String("battle_id", battleID),
			zap.String("character_id", ctx.CharacterID),
			zap.Error(err))
		return rtmp.ErrorToResponse(err), nil
	}

	battle.AddWatcher(ctx.Connection)

	h.logger.Info("WatchBattle: watcher added",
		zap.String("battle_id", battleID),
		zap.String("character_id", ctx.CharacterID))

	return map[string]interface{}{
		"success":    true,
		"battleId":   battleID,
		"battleData": battle.ToDTO(),
	}, nil
}
