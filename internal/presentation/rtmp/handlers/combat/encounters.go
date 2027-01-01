// Random encounter detection and creature selection for map movement.
package combat

import (
	"context"
	"math/rand"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appfestival "mcgame-server/internal/application/festival"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	defaultRandomEncounterRate = 0.3
	maxRandomEncounterRate     = 0.75
	meetBattleOnStillBuffID    = 1203
	noEncounterBuffID          = 313
)

func (h *Handler) hasActiveBuff(ctx context.Context, characterID int64, buffID int) bool {
	if h.buffService == nil || characterID <= 0 {
		return false
	}
	buffs, err := h.buffService.ListActive(ctx, characterID)
	if err != nil {
		return false
	}
	for _, b := range buffs {
		if b != nil && b.BuffID == buffID {
			return true
		}
	}
	return false
}

func (h *Handler) CheckBattle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || h.charService == nil || h.combatService == nil {
		return nil, nil
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if (err != nil || characterID <= 0) && ctx.Connection != nil {
		characterID = ctx.Connection.GetCharacterID()
	}
	if characterID <= 0 {
		return nil, nil
	}

	if !h.hasActiveBuff(ctx.Context, characterID, meetBattleOnStillBuffID) {
		return nil, nil
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		return nil, nil
	}

	posX, posY := char.PosX, char.PosY
	if len(args) >= 2 {
		if x, ok := parseIntCoord(args[0]); ok {
			posX = x
		}
		if y, ok := parseIntCoord(args[1]); ok {
			posY = y
		}
	}

	_ = h.runRandomEncounterCheck(ctx, char, characterID, posX, posY)
	return nil, nil
}

func parseIntCoord(v interface{}) (int, bool) {
	switch val := v.(type) {
	case float64:
		return int(val), true
	case int:
		return val, true
	case int64:
		return int(val), true
	default:
		return 0, false
	}
}

func (h *Handler) CheckBattleOnMove(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	posX, ok := parseIntCoord(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	posY, ok := parseIntCoord(args[1])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return nil, err
	}

	return h.runRandomEncounterCheck(ctx, char, characterID, posX, posY), nil
}

func (h *Handler) runRandomEncounterCheck(
	ctx *rtmp.RPCContext,
	char *domainchar.Character,
	characterID int64,
	posX, posY int,
) map[string]interface{} {
	existingBattle, _ := h.combatService.GetPlayerBattle(characterID)
	if existingBattle != nil && existingBattle.IsActive() {
		if shouldResolveDefeatedPlayerBattle(existingBattle, characterID) {
			h.combatService.EndBattle(ctx.Context, existingBattle, combatdomain.SideEnemy)
			if h.battleService != nil {
				h.battleService.ClearBattleDeadlines(existingBattle.ID)
			}
			ctx.Connection.ClearBattle()
		} else {
			return map[string]interface{}{
				"success":  true,
				"inBattle": true,
			}
		}
	}

	currentMapID, _ := ctx.Connection.GetSceneInfo()
	if currentMapID == 0 {
		currentMapID = char.MapID
	}

	isSafeMap := false
	if h.gameData != nil {
		mapTemplate := h.gameData.GetMap(currentMapID)
		if mapTemplate != nil {
			isSafeMap = mapTemplate.SafeFlag > 0
		}
	}

	if isSafeMap {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}
	}

	flying := h.effectiveFlyingState(ctx.Context, ctx.Connection, characterID)
	if (currentMapID == skyEncounterMapID && !flying) || (currentMapID != skyEncounterMapID && flying) {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}
	}

	constantEncounter := h.hasActiveBuff(ctx.Context, characterID, domainbuff.ConstantEncounterID)
	if !constantEncounter && h.hasActiveBuff(ctx.Context, characterID, noEncounterBuffID) {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}
	}

	if ctx.Connection.IsRandomEncounterOnCooldown(ctx.Timestamp) {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}
	}

	encounterRate := defaultRandomEncounterRate
	if h.gameData != nil {
		mapTemplate := h.gameData.GetMap(currentMapID)
		if mapTemplate != nil {
			mult := 1.0
			maxCap := maxRandomEncounterRate
			if h.configStore != nil {
				rt := h.configStore.RateTuning()
				mult = rt.EncounterRateMultiplier
				maxCap = rt.EncounterMaxRate
			}
			encounterRate = normalizeEncounterRateWithBounds(mapTemplate.BasicBattleRate, mult, maxCap)
		}
	}
	if encounterRate <= 0 {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}
	}

	if constantEncounter {
		encounterRate = 1
	}

	roll := rand.Float64()

	h.logger.Debug("CheckBattleOnMove",
		zap.Int64("character_id", characterID),
		zap.Int("map_id", currentMapID),
		zap.Int("pos_x", posX),
		zap.Int("pos_y", posY),
		zap.Float64("encounter_rate", encounterRate),
		zap.Float64("roll", roll))

	if roll < encounterRate && h.gameData != nil {
		mapCreatures := h.gameData.GetMapCreaturesByMapID(currentMapID)
		normalCreatures := filterRandomEncounterCreatures(currentMapID, mapCreatures)

		if len(normalCreatures) > 0 {
			battleRoster := h.eligibleBattleRoster(ctx.Context, characterID, currentMapID)
			playerCount := len(battleRoster)
			if playerCount <= 0 {
				playerCount = 1
			}
			enemyCount := h.getEnemyCountForPlayers(playerCount)
			if enemyCount > len(normalCreatures) {
				enemyCount = len(normalCreatures)
			}
			if h.hasActiveBuff(ctx.Context, characterID, domainbuff.FullEnemyFieldBuffID) {
				enemyCount = len(combatdomain.EnemyCharPositions) + len(combatdomain.EnemyPetPositions)
			}

			selectedMapCreatures := h.selectRandomMapCreatures(normalCreatures, enemyCount)
			mapLevel := 0
			if mt := h.gameData.GetMap(currentMapID); mt != nil {
				mapLevel = int(mt.Level)
				if mapLevel <= 0 {
					mapLevel = int(mt.Lv)
				}
			}
			scaledLevel, useScaled := h.encounterScaledLevel(ctx.Context, currentMapID, battleRoster, char.Level)
			creatureTemplates := make([]appcombat.NPCTemplateData, 0, len(selectedMapCreatures))
			for _, mc := range selectedMapCreatures {
				creature := h.gameData.GetCreature(int(mc.Cid))
				if creature == nil {
					continue
				}
				template := buildEncounterTemplate(creature, mc, mapLevel, char.Level, scaledLevel, useScaled)
				creatureTemplates = append(creatureTemplates, template)
			}

			if len(creatureTemplates) == 0 {
				h.logger.Warn("No valid creatures found for map", zap.Int("map_id", currentMapID))
				return map[string]interface{}{
					"success":     true,
					"inBattle":    false,
					"encountered": false,
				}
			}

			h.logger.Info("Random encounter triggered",
				zap.Int64("character_id", characterID),
				zap.Int("map_id", currentMapID),
				zap.Int("player_count", playerCount),
				zap.Int("enemy_count", len(creatureTemplates)))

			playerInFront := ctx.Connection == nil || ctx.Connection.IsPlayerInFront()

			channelID := 0
			if ctx.Connection != nil {
				channelID = ctx.Connection.GetChannelID()
			}
			battle, err := h.combatService.StartPVEBattleWithRoster(ctx.Context, battleRoster, currentMapID, channelID, creatureTemplates, playerInFront)
			if err != nil {
				h.logger.Warn("Failed to start random encounter battle",
					zap.Int64("character_id", characterID),
					zap.Bool("player_in_front", playerInFront),
					zap.Error(err))
				return map[string]interface{}{
					"success":     true,
					"inBattle":    false,
					"encountered": false,
				}
			}
			battle.IsWildEncounter = isWildEncounterEligibleMap(h.gameData, currentMapID)

			h.setRandomEncounterCooldownForParticipants(battle, ctx.Timestamp.Add(randomEncounterCooldown))

			firstNPCID := 0
			if len(creatureTemplates) > 0 {
				firstNPCID = creatureTemplates[0].ID
			}

			battleData := h.notifyBattleStarted(battle)

			h.logger.Info("Sending onBattleStart",
				zap.String("battle_field_id", battle.BattleFieldID),
				zap.Bool("player_in_front", playerInFront),
				zap.Any("onBattleStartData", battleData))

			return map[string]interface{}{
				"success":     true,
				"inBattle":    true,
				"encountered": true,
				"battleId":    battle.ID,
				"npcId":       firstNPCID,
			}
		}
	}

	return map[string]interface{}{
		"success":     true,
		"inBattle":    false,
		"encountered": false,
	}
}

func normalizeEncounterRate(raw float64) float64 {
	return normalizeEncounterRateWithBounds(raw, 1.0, maxRandomEncounterRate)
}

func normalizeEncounterRateWithBounds(raw, mult, maxCap float64) float64 {
	if raw <= 0 {
		return 0
	}
	if raw > 1 {
		raw = raw / 1000.0
	}
	if raw < defaultRandomEncounterRate {
		raw = defaultRandomEncounterRate
	}
	if mult >= 0 {
		raw = raw * mult
	}
	if maxCap <= 0 || maxCap > 1 {
		maxCap = maxRandomEncounterRate
	}
	if raw > maxCap {
		return maxCap
	}
	return raw
}

func (h *Handler) getEnemyCountForPlayers(playerCount int) int {
	var minEnemies int
	var maxEnemies int
	switch playerCount {
	case 1:
		minEnemies, maxEnemies = 1, 2
	case 2:
		minEnemies, maxEnemies = 2, 4
	case 3:
		minEnemies, maxEnemies = 3, 5
	case 4, 5:
		minEnemies, maxEnemies = 4, 5
	default:
		minEnemies, maxEnemies = 1, 2
	}
	return minEnemies + rand.Intn(maxEnemies-minEnemies+1)
}

func (h *Handler) selectRandomMapCreatures(entries []*models.MapCreatureTemplate, count int) []*models.MapCreatureTemplate {
	return selectRandomMapCreaturesWithRoll(entries, count, nil, nil)
}

const skyEncounterMapID = 71

func (h *Handler) effectiveFlyingState(ctx context.Context, conn *rtmp.Connection, characterID int64) bool {
	if h != nil && h.groupService != nil && h.rtmpServer != nil {
		if grp, err := h.groupService.GetGroupByMember(ctx, characterID); err == nil && grp != nil && grp.LeaderID != characterID {
			isAFK := false
			for _, m := range grp.Members {
				if m.CharID == characterID {
					isAFK = m.AFK
					break
				}
			}
			if !isAFK {
				if leaderConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(grp.LeaderID, 10)); leaderConn != nil {
					return leaderConn.IsFlying()
				}
			}
		}
	}
	return conn.IsFlying()
}

func isWildEncounterEligibleMap(gameData *gamedata.Manager, mapID int) bool {
	if gameData == nil || mapID == appfestival.TetSunkenCityMapID || dungeonrun.IsDungeonMap(mapID) {
		return false
	}
	mt := gameData.GetMap(mapID)
	return mt != nil && int(mt.T) == 1
}
