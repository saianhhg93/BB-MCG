// In-battle catch item request/result types, buff extraction (max per property), and inventory change tracking.
package combat

import "strconv"

const (
	propCatchPoints  = 27
	propCatchRatePct = 39
)

type ItemUseRequest struct {
	OwnerID      int64
	OwnerAlive   bool
	BattleActive bool
	Target       *Participant
	ItemID       int
}

type ItemInventoryChange struct {
	OwnerID    int64
	ItemID     int64
	SID        int
	SlotType   int
	SlotIndex  int
	StackCount int
	Deleted    bool
}

type ItemUseResult struct {
	HPRestored      int
	MPRestored      int
	SPRestored      int
	Buff            *BuffSpec
	BuffRounds      int
	ApplyToOwner    bool
	Consumed        bool
	InventoryChange *ItemInventoryChange
}

func (tp *TurnProcessor) ownerParticipant(ownerID int64) *Participant {
	if ownerID <= 0 {
		return nil
	}
	return tp.battle.GetParticipant(strconv.FormatInt(ownerID, 10))
}

func (tp *TurnProcessor) catchBuffBonuses(actorID string) (catchPoints int, rateBonusPct int) {
	for _, effect := range tp.statusManager.buffs(actorID) {
		for _, prop := range effect.Buff.Props {
			switch prop.ID {
			case propCatchPoints:
				if int(prop.Value) > catchPoints {
					catchPoints = int(prop.Value)
				}
			case propCatchRatePct:
				if int(prop.Value) > rateBonusPct {
					rateBonusPct = int(prop.Value)
				}
			}
		}
	}
	return catchPoints, rateBonusPct
}

func (tp *TurnProcessor) applyCatchItemBuff(actor *Participant, recipient *Participant, res ItemUseResult, action *BattleAction) {
	action.TargetID = recipient.ID
	action.TargetPosition = recipient.Position
	action.TargetState = tp.addShownEffect(recipient.ID, newBuffEffect(res.Buff, res.BuffRounds, actor), action.TargetState)
}

func (tp *TurnProcessor) recordItemChange(change *ItemInventoryChange) {
	if change == nil {
		return
	}
	tp.itemChanges = append(tp.itemChanges, *change)
}
