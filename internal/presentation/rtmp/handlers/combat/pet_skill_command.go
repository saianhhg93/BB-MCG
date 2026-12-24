// Turns the skill id a client sends for its pet into the skill the pet really casts.
//
// The clients send the id they display: the gear-enhanced version, or on Flash an id its older skill table knows. An id
// the pet has not learned becomes a basic attack, so the round goes on.
package combat

import (
	"strconv"

	combatdomain "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func (h *Handler) resolvePetSkillCommand(battle *combatdomain.Battle, command *combatdomain.BattleCommand) {
	if command.ActionType != combatdomain.ClientActionSkill {
		return
	}
	actor := battle.GetParticipant(command.ActorID)
	if actor == nil || actor.EntityType != combatdomain.ParticipantTypePet || actor.PetSkills == nil {
		return
	}
	if effective := actor.PetSkills[command.SkillID]; effective > 0 {
		command.SkillID = effective
		return
	}
	h.logger.Warn("Rejected skill command: pet does not know skill",
		zap.String("actor_id", command.ActorID),
		zap.Int("skill_id", command.SkillID))
	fallbackToBasicAttack(command)
}

func commandNumber(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}
