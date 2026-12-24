// Round synchronisation primitives shared by every code path that resolves a battle round:
// the per-battle round lock, the activity clock read by the watchdog, and the estimate of how
// long the client needs to play a round back before its own command countdown starts.
package combat

import "time"

const (
	maxPlaybackEstimate = 90 * time.Second

	behaviorIdle     = 0
	behaviorTurnBack = 10100
	behaviorTurnTo   = 10110
	behaviorDie      = 10120
)

func (b *Battle) LockRound() func() {
	b.roundMu.Lock()
	return b.roundMu.Unlock
}

func (b *Battle) MarkRoundProcessed() {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	b.roundProcessedAt = now
	b.lastActivityAt = now
}

func (b *Battle) RoundProcessedAt() time.Time {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.roundProcessedAt
}

func (b *Battle) LastActivityAt() time.Time {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.lastActivityAt.IsZero() {
		return b.lastActivityAt
	}
	if b.StartedAt != nil {
		return *b.StartedAt
	}
	return b.CreatedAt
}

func (b *Battle) CommandActors() []*Participant {
	b.mu.RLock()
	defer b.mu.RUnlock()
	actors := make([]*Participant, 0, len(b.Participants))
	for _, participant := range b.Participants {
		if b.IsPlayerCommandActor(participant) {
			actors = append(actors, participant)
		}
	}
	return actors
}

func (b *Battle) NeedsTurnDeadline(participant *Participant) bool {
	if !b.IsPlayerCommandActor(participant) {
		return false
	}
	if participant.IsAlive {
		return true
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, other := range b.Participants {
		if other.EntityType == ParticipantTypePet && other.OwnerID == participant.EntityID && other.Side == participant.Side && other.IsAlive {
			return true
		}
	}
	return false
}

func EstimatePlaybackDuration(actions []*BattleAction) time.Duration {
	total := time.Duration(0)
	for _, step := range BuildPlaybackRounds(actions) {
		longest := time.Duration(0)
		for _, action := range step {
			bid, _ := action["bid"].(int)
			delay, _ := action["delay"].(int)
			length := behaviorPlaybackDuration(bid) + time.Duration(delay)*time.Millisecond
			if length > longest {
				longest = length
			}
		}
		total += longest
	}
	if total > maxPlaybackEstimate {
		return maxPlaybackEstimate
	}
	return total
}

func behaviorPlaybackDuration(bid int) time.Duration {
	switch bid {
	case behaviorIdle, behaviorTurnBack, behaviorTurnTo, behaviorDie:
		return 0
	case 1, 5, 6, 10080:
		return 500 * time.Millisecond
	default:
		return time.Second
	}
}
