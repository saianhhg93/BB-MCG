// Timed out rounds: resolves the round under the battle round lock, re-arms or finalizes the battle
// and pushes the playback. A failing or panicking round never leaves a battle without a deadline.
package battle

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	maxRoundFailures = 3
	clientStateIdle  = 1
)

func (s *Service) checkTurnTimeouts(ctx context.Context) {
	var wg sync.WaitGroup
	for _, turn := range s.takeExpiredTurns(time.Now()) {
		battle, err := s.battleRepo.GetByID(turn.battleID)
		if err != nil || battle == nil || !battle.IsActive() {
			continue
		}
		wg.Add(1)
		go func(turn expiredTurn, battle *combat.Battle) {
			defer wg.Done()
			guard.Do(s.logger, "timed out turn", func() { s.processTimedOutTurn(ctx, battle, turn) })
		}(turn, battle)
	}
	wg.Wait()
}

func (s *Service) processTimedOutTurn(ctx context.Context, battle *combat.Battle, turn expiredTurn) {
	defer battle.LockRound()()
	if !battle.IsActive() || s.timeoutHandler == nil {
		return
	}
	if battle.RoundProcessedAt().After(turn.armedAt) {
		return
	}
	if err := s.resolveRound(ctx, battle, turn.participantID, turn.conn); err != nil {
		s.logger.Warn("Failed to handle turn timeout",
			zap.String("battle_id", battle.ID),
			zap.String("participant_id", turn.participantID),
			zap.Error(err))
		return
	}
	s.incrementTimeoutCount()
}

func (s *Service) ProcessPendingRound(ctx context.Context, battle *combat.Battle, participantID string) error {
	if battle == nil || s.timeoutHandler == nil {
		return nil
	}
	defer battle.LockRound()()
	if !battle.IsActive() {
		return nil
	}
	return s.resolveRound(ctx, battle, participantID, nil)
}

func (s *Service) resolveRound(ctx context.Context, battle *combat.Battle, participantID string, conn ConnectionSender) error {
	result, err := s.runTimeoutHandler(ctx, battle, participantID)
	if err != nil {
		if s.recordRoundFailure(battle.ID) >= maxRoundFailures {
			s.abortBattle(battle, conn)
			return fmt.Errorf("battle aborted after repeated failures: %w", err)
		}
		s.ArmRound(battle, 0, conn)
		return err
	}
	s.clearRoundFailures(battle.ID)
	if result == nil {
		s.ArmRound(battle, 0, conn)
		return nil
	}

	if result.BattleEnded {
		s.finalizeTimedOutBattle(ctx, battle, result)
	} else if battle.IsActive() {
		s.ArmRound(battle, combat.EstimatePlaybackDuration(result.Actions), conn)
		s.OnRoundProcessed()
	}
	s.sendTimeoutBattlePlayList(conn, battle, participantID, result)
	return nil
}

func (s *Service) runTimeoutHandler(ctx context.Context, battle *combat.Battle, participantID string) (result *combat.RoundResult, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			s.logger.Error("Battle round panicked",
				zap.String("battle_id", battle.ID),
				zap.Any("cause", cause),
				zap.Stack("stack"))
			result, err = nil, fmt.Errorf("battle round panicked: %v", cause)
		}
	}()
	return s.timeoutHandler.HandleTurnTimeout(ctx, battle, participantID)
}

func (s *Service) finalizeTimedOutBattle(ctx context.Context, battle *combat.Battle, result *combat.RoundResult) {
	if battle == nil || result == nil || !result.BattleEnded {
		return
	}
	if s.battleFinisher != nil {
		s.battleFinisher.EndBattle(ctx, battle, result.Winner)
	} else if battle.Result == nil {
		battle.End(&combat.BattleResult{
			WinnerSide:       result.Winner,
			ItemRewards:      []combat.ItemDrop{},
			PetRewards:       []combat.PetReward{},
			CharacterRewards: map[int64]*combat.CharacterReward{},
		})
	}
	battle.SetRoundComplete()
	s.ClearBattleDeadlines(battle.ID)
}

func (s *Service) sendTimeoutBattlePlayList(conn ConnectionSender, battle *combat.Battle, participantID string, result *combat.RoundResult) {
	rounds := combat.BuildPlaybackRounds(result.Actions)
	if result.BattleEnded {
		rounds = append(rounds, endPlaybackForBattle(battle, battlePlaybackResult(result)))
	}
	s.attachWatchers(battle)
	if result.BattleEnded {
		s.sendIdleState(conn, battle)
	}
	s.sendPlayback(conn, battle, rounds)
	s.sendRoundSideEffects(conn, participantID, result)
}

func (s *Service) sendRoundSideEffects(conn ConnectionSender, participantID string, result *combat.RoundResult) {
	if result == nil {
		return
	}
	for _, ch := range result.ItemChanges {
		ownerKey := strconv.FormatInt(ch.OwnerID, 10)
		sender := s.resolveSideEffectConn(ownerKey, participantID, conn)
		if sender == nil {
			continue
		}
		if ch.Deleted || ch.StackCount <= 0 {
			_ = sender.SendCallback("onDelCharactorSlot", float64(ch.ItemID), float64(ch.SID))
			continue
		}
		_ = sender.SendCallback("onUpChaSlotStackNum", float64(ch.ItemID), float64(ch.StackCount), float64(ch.SID))
	}
	for _, notice := range result.CatchNotices {
		if notice.Message == "" {
			continue
		}
		ownerKey := strconv.FormatInt(notice.CharacterID, 10)
		if sender := s.resolveSideEffectConn(ownerKey, participantID, conn); sender != nil {
			_ = sender.SendCallback("onSystemMidMsg", notice.Message)
		}
	}
}

func (s *Service) resolveSideEffectConn(ownerKey string, participantID string, fallback ConnectionSender) ConnectionSender {
	if resolved := s.resolveConnection(ownerKey); resolved != nil {
		return resolved
	}
	if s.connResolver == nil || ownerKey == participantID {
		return fallback
	}
	return nil
}

func (s *Service) attachWatchers(battle *combat.Battle) {
	for _, participant := range battle.CommandActors() {
		if conn := s.resolveConnection(participant.ID); conn != nil {
			battle.AddWatcher(conn)
		}
	}
}

func (s *Service) sendIdleState(conn ConnectionSender, battle *combat.Battle) {
	for _, participant := range battle.CommandActors() {
		state := map[string]interface{}{"cid": participant.ID, "state": clientStateIdle}
		if battle.WatcherCount() > 0 {
			battle.BroadcastToWatchers("onSetCharState", state)
			continue
		}
		if conn == nil {
			return
		}
		if err := conn.SendCallback("onSetCharState", state); err != nil {
			s.logger.Warn("Failed to send idle state after battle end",
				zap.String("battle_id", battle.ID), zap.Error(err))
		}
		return
	}
}

func (s *Service) sendPlayback(conn ConnectionSender, battle *combat.Battle, rounds [][]map[string]interface{}) {
	payload := make([]interface{}, 0, len(rounds))
	for _, round := range rounds {
		payload = append(payload, round)
	}
	if battle.WatcherCount() > 0 {
		battle.BroadcastToWatchers("onBattlePlayList", payload)
	} else if conn != nil {
		if err := conn.SendCallback("onBattlePlayList", payload); err != nil {
			s.logger.Error("Failed to send onBattlePlayList after timeout",
				zap.String("battle_id", battle.ID), zap.Error(err))
		}
	}
	s.logger.Info("Sent onBattlePlayList after timeout",
		zap.String("battle_id", battle.ID),
		zap.Int("actions", len(payload)))
}

func battlePlaybackResult(result *combat.RoundResult) int {
	switch {
	case result.PlayerFled:
		return 2
	case result.Winner == combat.SidePlayer:
		return 1
	default:
		return 0
	}
}

func endPlayback(result int) []map[string]interface{} {
	return []map[string]interface{}{{"end": true, "type": 0, "result": result}}
}

func endPlaybackForBattle(battle *combat.Battle, result int) []map[string]interface{} {
	return []map[string]interface{}{{"end": true, "type": battle.EndMarkerType(result), "result": result}}
}
