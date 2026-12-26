// Round support shared by the battleUpdateCmd path and the turn timeout path: processor wiring,
// pet state sync, panic recovery, and releasing a client whose battle no longer exists.
package combat

import (
	"context"
	"strconv"
	"time"

	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const endedBattlePlaybackGrace = 90 * time.Second

func (h *Handler) ConfigureTurnProcessor(ctx context.Context, _ *combatdomain.Battle, processor *combatdomain.TurnProcessor) {
	if h.itemService != nil {
		processor.SetItemHandler(newBattleItemHandler(ctx, 0, h.itemService, h.gameData, h.logger))
	}
	if h.combatService != nil {
		if catchHandler := h.combatService.GetCatchHandler(); catchHandler != nil {
			processor.SetCatchHandler(catchHandler)
		}
	}
}

func (h *Handler) SyncRoundPetStates(ctx context.Context, battle *combatdomain.Battle, result *combatdomain.RoundResult) {
	if result == nil || len(result.PetStateOwners) == 0 || h.combatService == nil {
		return
	}
	stateChanges, err := h.combatService.SyncBattlePetStates(ctx, battle, result.PetStateOwners)
	if err != nil {
		h.logger.Error("Failed to sync battle pet states",
			zap.String("battle_id", battle.ID),
			zap.Int64s("owner_ids", result.PetStateOwners),
			zap.Error(err))
		return
	}
	if h.rtmpServer == nil {
		return
	}
	for _, ownerID := range result.PetStateOwners {
		ownerKey := strconv.FormatInt(ownerID, 10)
		conn := h.rtmpServer.GetConnectionByCharacterID(ownerKey)
		if conn == nil {
			continue
		}
		sendBattlePetStateCallbacks(conn, ownerKey, stateChanges, h.logger)
		h.refreshSwappedPetProps(ctx, conn, ownerID, stateChanges)
	}
}

func (h *Handler) SendRoundSideEffects(_ *combatdomain.Battle, result *combatdomain.RoundResult, callerID string, callerConn *rtmp.Connection) {
	if result == nil {
		return
	}
	if len(result.ItemChanges) > 0 {
		byOwner := make(map[int64][]combatdomain.ItemInventoryChange)
		for _, ch := range result.ItemChanges {
			byOwner[ch.OwnerID] = append(byOwner[ch.OwnerID], ch)
		}
		for ownerID, changes := range byOwner {
			ownerKey := strconv.FormatInt(ownerID, 10)
			conn := h.resolveCharacterConn(ownerKey, callerID, callerConn)
			sendRoundItemChanges(conn, changes)
		}
	}
	for _, notice := range result.CatchNotices {
		if notice.Message == "" {
			continue
		}
		ownerKey := strconv.FormatInt(notice.CharacterID, 10)
		if conn := h.resolveCharacterConn(ownerKey, callerID, callerConn); conn != nil {
			_ = conn.SendCallback("onSystemMidMsg", notice.Message)
		}
	}
}

func (h *Handler) resolveCharacterConn(ownerKey string, callerID string, callerConn *rtmp.Connection) *rtmp.Connection {
	if h.rtmpServer != nil {
		if conn := h.rtmpServer.GetConnectionByCharacterID(ownerKey); conn != nil {
			return conn
		}
	}
	if callerID == ownerKey {
		return callerConn
	}
	return nil
}

func (h *Handler) recoverBattleRound(battle *combatdomain.Battle) {
	cause := recover()
	if cause == nil {
		return
	}
	h.logger.Error("Battle round panicked, turn deadline will resolve the round",
		zap.String("battle_id", battle.ID),
		zap.Int("round", battle.CurrentRound),
		zap.Any("cause", cause),
		zap.Stack("stack"))
	if h.battleService != nil {
		h.battleService.ArmRound(battle, 0, nil)
	}
}

func (h *Handler) releaseOrphanedBattleClient(ctx *rtmp.RPCContext) bool {
	if ctx == nil || ctx.Connection == nil {
		return false
	}
	battleID := ctx.Connection.GetBattleID()
	if battleID == "" {
		return false
	}
	ended, err := h.combatService.GetBattleForCleanup(battleID)
	if err == nil && ended != nil && endedBattleStillPlaying(ended, time.Now()) {
		return false
	}
	h.logger.Warn("battleUpdateCmd without a live battle, releasing the client",
		zap.String("battle_id", battleID),
		zap.String("character_id", ctx.CharacterID))
	res := orphanedBattleResult(ended)
	return ctx.Connection.SendCallback("onBattlePlayList", []interface{}{
		[]map[string]interface{}{{"end": true, "type": ended.EndMarkerType(res), "result": res}},
	}) == nil
}

func endedBattleStillPlaying(battle *combatdomain.Battle, now time.Time) bool {
	return battle.EndedAt != nil && now.Sub(*battle.EndedAt) < endedBattlePlaybackGrace
}

func orphanedBattleResult(battle *combatdomain.Battle) int {
	if battle != nil && battle.Result != nil && battle.Result.WinnerSide == combatdomain.SidePlayer {
		return 1
	}
	return 0
}

func (h *Handler) closeActiveBattle(ctx context.Context, battle *combatdomain.Battle, callerID int64) {
	defer battle.LockRound()()
	if !battle.IsActive() {
		return
	}
	ended, winner := battle.CheckVictory()
	if !ended {
		winner = combatdomain.SideEnemy
		if callerID > 0 {
			if side, ok := battle.ParticipantSide(callerID); ok && side == combatdomain.SideEnemy {
				winner = combatdomain.SidePlayer
			}
		}
	}
	h.combatService.EndBattle(ctx, battle, winner)
}
