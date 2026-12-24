// Target redirection of confused and rebelling participants.
package combat

import "math/rand"

func (m *StatusEffectManager) GetConfusionTarget(battle *Battle, actorID string, intendedTargetID string) string {
	if !m.HasEffect(actorID, StatusConfusion) {
		return intendedTargetID
	}

	if rand.Float64() < 0.5 {
		actor := battle.GetParticipant(actorID)
		if actor != nil {
			allies := battle.GetAliveParticipants(actor.Side)
			if len(allies) > 0 {
				return allies[rand.Intn(len(allies))].ID
			}
		}
	}

	return intendedTargetID
}

func (m *StatusEffectManager) GetRebellionTarget(battle *Battle, actorID string, intendedTargetID string) string {
	if !m.HasEffect(actorID, StatusRebellion) {
		return intendedTargetID
	}

	allAlive := make([]*Participant, 0)
	for _, p := range battle.Participants {
		if p.IsAlive && p.ID != actorID {
			allAlive = append(allAlive, p)
		}
	}

	if len(allAlive) > 0 {
		return allAlive[rand.Intn(len(allAlive))].ID
	}

	return intendedTargetID
}
