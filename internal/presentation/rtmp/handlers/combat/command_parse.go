// Battle command parsing: turns the client command array into domain commands. A skill the character
// does not own becomes a basic attack, so the round never waits for a command that was dropped.
package combat

import (
	"context"
	"fmt"
	"strconv"

	combatdomain "mcgame-server/internal/domain/combat"
	pkgerrors "mcgame-server/pkg/errors"

	amf0 "github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

type skillOwnershipChecker interface {
	HasSkill(ctx context.Context, charID int64, skillID int) (bool, error)
}

func parseOwnerCharID(actorID string, characterID int64) (int64, bool) {
	parsed, err := strconv.ParseInt(actorID, 10, 64)
	if err != nil || parsed != characterID {
		return 0, false
	}
	return parsed, true
}

func (h *Handler) parseCommands(ctx context.Context, cmdArray []interface{}, characterID int64, battle *combatdomain.Battle) []*combatdomain.BattleCommand {
	commands := make([]*combatdomain.BattleCommand, 0, len(cmdArray))

	var petActorID string
	for _, p := range battle.Participants {
		if p.EntityType == combatdomain.ParticipantTypePet && p.OwnerID == characterID {
			petActorID = p.ID
			break
		}
	}

	for index, item := range cmdArray {
		var cmdMap map[string]interface{}
		switch v := item.(type) {
		case map[string]interface{}:
			cmdMap = v
		case amf0.ECMAArray:
			cmdMap = map[string]interface{}(v)
		default:
			h.logger.Debug("parseCommands skipping non-map item", zap.Int("index", index), zap.String("type", fmt.Sprintf("%T", item)))
			continue
		}

		command := &combatdomain.BattleCommand{}
		if index == 0 {
			command.ActorID = fmt.Sprintf("%d", characterID)
		} else {
			command.ActorID = petActorID
		}
		if command.ActorID == "" {
			continue
		}

		if tid, ok := cmdMap["tid"]; ok {
			command.TargetID = h.parseTargetID(tid)
		}

		if action, ok := cmdMap["action"]; ok {
			switch v := action.(type) {
			case float64:
				command.ActionType = int(v)
			case int:
				command.ActionType = v
			}
		}

		if id, ok := cmdMap["id"]; ok {
			switch v := id.(type) {
			case float64:
				command.SkillID = int(v)
				command.ItemSlot = int(v)
				command.SelectedPetID = int64(v)
			case int:
				command.SkillID = v
				command.ItemSlot = v
				command.SelectedPetID = int64(v)
			}
		}

		if level, ok := cmdMap["level"]; ok {
			switch v := level.(type) {
			case float64:
				command.SkillLevel = int(v)
			case int:
				command.SkillLevel = v
			}
		}

		h.logger.Debug("Parsed battle command",
			zap.String("actor_id", command.ActorID),
			zap.String("target_id", command.TargetID),
			zap.Int("action_type", command.ActionType),
			zap.Int("skill_id", command.SkillID),
			zap.Int("skill_level", command.SkillLevel))

		if command.ActionType == combatdomain.ClientActionPet && command.SelectedPetID > 0 && h.combatService != nil {
			petPosition := 15
			if currentPet := battle.GetOwnerPet(characterID); currentPet != nil {
				petPosition = currentPet.Position
			} else if actor := battle.GetParticipant(command.ActorID); actor != nil && actor.Position >= 10 && actor.Position <= 14 {
				petPosition = actor.Position + 5
			}
			replacementPet, resolveErr := h.combatService.ResolveBattlePetSelection(ctx, characterID, command.SelectedPetID, petPosition)
			if resolveErr != nil {
				h.logger.Warn("Rejected pet switch command",
					zap.Int64("character_id", characterID),
					zap.Int64("pet_id", command.SelectedPetID),
					zap.Error(resolveErr))
			} else {
				command.ReplacementPet = replacementPet
			}
		}

		if command.ActionType == combatdomain.ClientActionSkill && command.SkillID > 0 && h.skillOwnership != nil {
			if actorID, ok := parseOwnerCharID(command.ActorID, characterID); ok {
				hasSkill, err := h.skillOwnership.HasSkill(ctx, actorID, command.SkillID)
				if err != nil {
					h.logger.Warn("HasSkill ownership check failed",
						zap.Int64("character_id", actorID),
						zap.Int("skill_id", command.SkillID),
						zap.Error(err))
					fallbackToBasicAttack(command)
				} else if !hasSkill {
					h.logger.Warn("Rejected skill command: player does not know skill",
						zap.Int64("character_id", actorID),
						zap.Int("skill_id", command.SkillID))
					fallbackToBasicAttack(command)
				}
			}
		}

		commands = append(commands, command)
	}

	return commands
}

func fallbackToBasicAttack(command *combatdomain.BattleCommand) {
	command.ActionType = combatdomain.ClientActionAttack
	command.SkillID = 0
	command.SkillLevel = 0
	command.ItemSlot = 0
}

func extractBattleUpdateCmdArray(args []interface{}) ([]interface{}, bool, error) {
	if len(args) < 1 {
		return nil, false, nil
	}

	switch v := args[0].(type) {
	case []interface{}:
		return v, len(v) > 0, nil
	case amf0.ECMAArray:
		return indexedBattleUpdateCmdArray(map[string]interface{}(v)), len(v) > 0, nil
	case map[string]interface{}:
		return indexedBattleUpdateCmdArray(v), len(v) > 0, nil
	case nil:
		return nil, false, nil
	default:
		return nil, false, pkgerrors.ErrInvalidArgs
	}
}

func indexedBattleUpdateCmdArray(values map[string]interface{}) []interface{} {
	maxIdx := 0
	for key := range values {
		if idx, err := strconv.Atoi(key); err == nil && idx >= maxIdx {
			maxIdx = idx + 1
		}
	}

	cmdArray := make([]interface{}, maxIdx)
	for key, val := range values {
		if idx, err := strconv.Atoi(key); err == nil && idx >= 0 && idx < len(cmdArray) {
			cmdArray[idx] = val
		}
	}

	return cmdArray
}

func waitingBattleUpdateResponse(battle *combatdomain.Battle, missingActorIDs []string) map[string]interface{} {
	response := map[string]interface{}{
		"success":            true,
		"battleId":           battle.ID,
		"round":              battle.CurrentRound,
		"waitingForCommands": true,
	}

	if len(missingActorIDs) > 0 {
		response["missingActorIds"] = missingActorIDs
	}

	return response
}

func mergeBattleCommands(existing map[string]*combatdomain.BattleCommand, incoming []*combatdomain.BattleCommand) map[string]*combatdomain.BattleCommand {
	merged := make(map[string]*combatdomain.BattleCommand, len(existing)+len(incoming))
	for actorID, command := range existing {
		merged[actorID] = command
	}

	for _, command := range incoming {
		merged[command.ActorID] = command
	}

	return merged
}

func shouldAutoDefendEmptyPing(battle *combatdomain.Battle) bool {
	if battle == nil {
		return false
	}
	return battle.CurrentRound == 1 && !battle.BootstrapAutoDefendFired
}

func autoGenerateDefendCommands(battle *combatdomain.Battle) []*combatdomain.BattleCommand {
	target := combatdomain.SelectFrontlineTarget(battle, combatdomain.SideEnemy)
	if target == nil {
		target = combatdomain.SelectRandomTarget(battle, combatdomain.SideEnemy)
	}

	if target == nil {
		for _, p := range battle.Participants {
			if p.Side == combatdomain.SideEnemy && p.IsAlive {
				target = p
				break
			}
		}
	}

	commands := make([]*combatdomain.BattleCommand, 0)
	for _, p := range battle.Participants {
		if p.Side != combatdomain.SidePlayer || !p.IsAlive {
			continue
		}
		if target != nil {
			commands = append(commands, &combatdomain.BattleCommand{
				ActorID:    p.ID,
				TargetID:   target.ID,
				ActionType: combatdomain.ClientActionAttack,
			})
			continue
		}
		commands = append(commands, &combatdomain.BattleCommand{
			ActorID:    p.ID,
			ActionType: combatdomain.ClientActionDefend,
		})
	}
	return commands
}

func (h *Handler) parseTargetID(tid interface{}) string {
	switch v := tid.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%d", int(v))
	case int:
		return fmt.Sprintf("%d", v)
	default:
		return ""
	}
}
