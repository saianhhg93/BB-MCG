// Turn deadline bookkeeping. A deadline is armed per commanding character and always includes the
// time the client needs to play the previous round back, because its countdown starts after that.
package battle

import (
	"strings"
	"time"

	"mcgame-server/internal/domain/combat"
)

func (s *Service) SetTurnDeadline(battleID string, participantID string, conn ...ConnectionSender) {
	s.SetTurnDeadlineWithDuration(battleID, participantID, s.config.TurnTimeout, conn...)
}

func (s *Service) SetTurnDeadlineWithDuration(battleID string, participantID string, duration time.Duration, conn ...ConnectionSender) {
	s.deadlineMu.Lock()
	defer s.deadlineMu.Unlock()

	now := time.Now()
	entry := deadlineEntry{deadline: now.Add(duration), armedAt: now}
	if len(conn) > 0 {
		entry.conn = conn[0]
	}
	s.turnDeadlines[battleID+":"+participantID] = entry
}

func (s *Service) ClearTurnDeadline(battleID string, participantID string) {
	s.deadlineMu.Lock()
	defer s.deadlineMu.Unlock()
	delete(s.turnDeadlines, battleID+":"+participantID)
}

func (s *Service) ClearBattleDeadlines(battleID string) {
	s.deadlineMu.Lock()
	defer s.deadlineMu.Unlock()
	for key := range s.turnDeadlines {
		if strings.HasPrefix(key, battleID+":") {
			delete(s.turnDeadlines, key)
		}
	}
}

func (s *Service) GetRemainingTime(battleID string, participantID string) time.Duration {
	s.deadlineMu.RLock()
	defer s.deadlineMu.RUnlock()

	entry, exists := s.turnDeadlines[battleID+":"+participantID]
	if !exists {
		return 0
	}
	if remaining := time.Until(entry.deadline); remaining > 0 {
		return remaining
	}
	return 0
}

func (s *Service) ArmRound(battle *combat.Battle, playback time.Duration, fallbackConn ConnectionSender) {
	if battle == nil {
		return
	}
	s.ClearBattleDeadlines(battle.ID)
	if !battle.IsActive() {
		return
	}
	duration := s.turnDuration(battle) + playback
	for _, participant := range battle.CommandActors() {
		if !battle.NeedsTurnDeadline(participant) {
			continue
		}
		conn := s.resolveConnection(participant.ID)
		if conn == nil {
			conn = fallbackConn
		}
		s.SetTurnDeadlineWithDuration(battle.ID, participant.ID, duration, conn)
	}
}

func (s *Service) turnDuration(battle *combat.Battle) time.Duration {
	if battle.BattleType == combat.BattleTypePVP {
		return DefaultPVPTurnTimeout
	}
	return s.config.TurnTimeout
}

func (s *Service) resolveConnection(characterID string) ConnectionSender {
	if s.connResolver == nil {
		return nil
	}
	return s.connResolver(characterID)
}

func (s *Service) hasDeadline(battleID string) bool {
	s.deadlineMu.RLock()
	defer s.deadlineMu.RUnlock()
	for key := range s.turnDeadlines {
		if strings.HasPrefix(key, battleID+":") {
			return true
		}
	}
	return false
}

type expiredTurn struct {
	battleID      string
	participantID string
	armedAt       time.Time
	conn          ConnectionSender
}

func (s *Service) takeExpiredTurns(now time.Time) []expiredTurn {
	s.deadlineMu.Lock()
	defer s.deadlineMu.Unlock()

	seen := make(map[string]struct{})
	expired := make([]expiredTurn, 0)
	for key, entry := range s.turnDeadlines {
		if !now.After(entry.deadline) {
			continue
		}
		delete(s.turnDeadlines, key)
		parts := splitKey(key)
		if len(parts) != 2 {
			continue
		}
		battleID := parts[0]
		if _, exists := seen[battleID]; exists {
			continue
		}
		seen[battleID] = struct{}{}
		expired = append(expired, expiredTurn{
			battleID:      battleID,
			participantID: parts[1],
			armedAt:       entry.armedAt,
			conn:          entry.conn,
		})
	}
	return expired
}

func splitKey(key string) []string {
	split := strings.LastIndex(key, ":")
	if split < 0 {
		return []string{key}
	}
	return []string{key[:split], key[split+1:]}
}
