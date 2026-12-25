// Items used in battle: they act on the chosen ally, the player or a pet, and on the user when no living ally was
// chosen. The owner of the bag is the player behind the actor, so a pet can be ordered to use an item too.
package combat

import (
	"strconv"

	"mcgame-server/internal/domain/stats"

	"go.uber.org/zap"
)

type ItemHandler interface {
	ExecuteItemUse(ownerID int64, target *Participant, itemID int) (hpRestored int, mpRestored int, spRestored int, consumed bool)
}

func itemOwnerID(actor *Participant) int64 {
	if actor.EntityType == ParticipantTypePet {
		return actor.OwnerID
	}
	if id, err := strconv.ParseInt(actor.ID, 10, 64); err == nil {
		return id
	}
	return actor.EntityID
}

func (tp *TurnProcessor) itemTarget(actor *Participant, targetID string) *Participant {
	target := chooseTargetCandidate(
		tp.battle.GetParticipant(targetID),
		participantByPositionString(tp.battle, targetID),
		func(p *Participant) bool { return p.Side == actor.Side },
		true,
	)
	if target == nil {
		return actor
	}
	return target
}

func (tp *TurnProcessor) executeItem(actor *Participant, cmd *BattleCommand) []*BattleAction {
	target := tp.itemTarget(actor, cmd.TargetID)
	action := &BattleAction{
		Round:          tp.battle.CurrentRound,
		ActorID:        actor.ID,
		ActorPosition:  actor.Position,
		TargetID:       target.ID,
		TargetPosition: target.Position,
		ActionType:     ActionTypeItem,
		SkillID:        cmd.ItemSlot,
	}
	if tp.itemHandler == nil {
		return []*BattleAction{action}
	}
	hpRestored, mpRestored, spRestored, consumed := tp.itemHandler.ExecuteItemUse(itemOwnerID(actor), target, cmd.ItemSlot)
	if !consumed {
		return []*BattleAction{action}
	}

	hpRestored = tp.heal(target, hpRestored)
	target.CurrentMP = min(target.CurrentMP+mpRestored, target.MaxMP)
	if spRestored > 0 {
		maxSP := target.MaxSP
		if maxSP <= 0 && target.EntityType == ParticipantTypeCharacter {
			maxSP = stats.FixedMaxSP
			target.MaxSP = maxSP
		}
		if maxSP > 0 {
			target.CurrentSP = min(target.CurrentSP+spRestored, maxSP)
		}
		if action.TargetState == nil {
			action.TargetState = map[string]interface{}{}
		}
		action.TargetState["rSp"] = target.CurrentSP
	}
	action.TargetNewHP = target.CurrentHP
	action.TargetNewMP = target.CurrentMP
	action.Damage = -hpRestored
	tp.logger.Debug("Item used",
		zap.String("actor_id", actor.ID),
		zap.String("target_id", target.ID),
		zap.Int("item_id", cmd.ItemSlot),
		zap.Int("hp_restored", hpRestored),
		zap.Int("mp_restored", mpRestored),
		zap.Int("sp_restored", spRestored))
	return []*BattleAction{action}
}
