// Passive pet skills that roll once every time the pet is about to act (Tịnh Hồn Sam, Tịnh Hồn Sam Ma). Their shield
// lasts until the pet's next turn or until it has taken its amount of damage.
package combat

import (
	"math/rand"
	"slices"
)

func (tp *TurnProcessor) turnProcs(actor *Participant) []*BattleAction {
	if actor.EntityType != ParticipantTypePet || tp.skillGetter == nil {
		return nil
	}
	known := make([]int, 0, len(actor.PetSkills))
	for _, id := range actor.PetSkills {
		if !slices.Contains(known, id) {
			known = append(known, id)
		}
	}
	slices.Sort(known)
	var actions []*BattleAction
	for _, id := range known {
		info := tp.skillGetter.GetSkillInfo(id)
		if info == nil || info.TurnProc == nil || rand.Float64()*100 >= info.TurnProc.Chance {
			continue
		}
		effect := newBuffEffect(info.TurnProc.Buff, 1, actor)
		effect.Duration = 0
		tp.statusManager.AddEffect(actor.ID, effect)
		if effect.Buff.HasIcon {
			action := tp.stateAction(actor, map[string]interface{}{"buffAdd": map[string]interface{}{"id": effect.Buff.ID}})
			tp.battle.AddAction(action)
			actions = append(actions, action)
		}
	}
	return actions
}

func (tp *TurnProcessor) drainPool(target *Participant, effect *StatusEffect, damage int) int {
	taken := min(damage, effect.ShieldPower)
	effect.ShieldPower -= taken
	if effect.ShieldPower <= 0 {
		tp.endBuff(target, effect)
	}
	return damage - taken
}
