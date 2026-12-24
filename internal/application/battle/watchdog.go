// Battle watchdog. Every active battle must have an armed deadline; one that has none and shows no
// activity for longer than its turn is resolved here, so no code path can leave a battle frozen.
// A battle that is idle past the stale limit is closed and its clients are told to leave the stage.
package battle

import (
	"context"
	"time"

	"mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func (s *Service) recoverStuckBattles(ctx context.Context) {
	if s.timeoutHandler == nil {
		return
	}
	now := time.Now()
	for _, battle := range s.battleRepo.GetAllActive() {
		lastActivity := battle.LastActivityAt()
		if s.hasDeadline(battle.ID) || now.Sub(lastActivity) <= s.turnDuration(battle) {
			continue
		}
		s.logger.Warn("Battle has no armed deadline, watchdog resolves the round",
			zap.String("battle_id", battle.ID),
			zap.Int("round", battle.CurrentRound),
			zap.Duration("idle", now.Sub(lastActivity)))
		s.processTimedOutTurn(ctx, battle, expiredTurn{
			battleID:      battle.ID,
			participantID: watchdogParticipant(battle),
			armedAt:       now,
		})
	}
}

func watchdogParticipant(battle *combat.Battle) string {
	for _, participant := range battle.CommandActors() {
		return participant.ID
	}
	return "watchdog"
}

func (s *Service) cleanupStaleBattles(_ context.Context) {
	now := time.Now()
	cleanedUp := 0
	for _, battle := range s.battleRepo.GetAllActive() {
		if now.Sub(battle.LastActivityAt()) <= s.config.StaleTimeout {
			continue
		}
		if s.closeStaleBattle(battle, now) {
			cleanedUp++
		}
	}
	if cleanedUp > 0 {
		s.mu.Lock()
		s.stats.CleanedUpCount += cleanedUp
		s.mu.Unlock()
	}
}

func (s *Service) closeStaleBattle(battle *combat.Battle, now time.Time) bool {
	defer battle.LockRound()()
	if !battle.IsActive() || now.Sub(battle.LastActivityAt()) <= s.config.StaleTimeout {
		return false
	}
	s.abortBattle(battle, nil)
	s.logger.Info("Stale battle cleaned up",
		zap.String("battle_id", battle.ID),
		zap.Int("round", battle.CurrentRound))
	return true
}

func (s *Service) abortBattle(battle *combat.Battle, conn ConnectionSender) {
	battle.Cancel()
	if err := s.battleRepo.Remove(battle.ID); err != nil {
		s.logger.Warn("Failed to remove aborted battle",
			zap.String("battle_id", battle.ID), zap.Error(err))
	}
	s.ClearBattleDeadlines(battle.ID)
	s.clearRoundFailures(battle.ID)
	s.attachWatchers(battle)
	s.sendIdleState(conn, battle)
	s.sendPlayback(conn, battle, [][]map[string]interface{}{endPlayback(0)})
}

func (s *Service) recordRoundFailure(battleID string) int {
	s.failureMu.Lock()
	defer s.failureMu.Unlock()
	s.roundFailures[battleID]++
	return s.roundFailures[battleID]
}

func (s *Service) clearRoundFailures(battleID string) {
	s.failureMu.Lock()
	defer s.failureMu.Unlock()
	delete(s.roundFailures, battleID)
}
