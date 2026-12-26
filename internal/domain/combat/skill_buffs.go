// Buffs and debuffs left by the skills of characters and creatures, and the icons both clients draw for them.
//
// The clients only draw an icon when an action of the bearer carries buffAdd, and only remove it on buffDel, so every
// effect remembers the buff row it is shown as (IconID) and an effect that takes over another one's place reports the
// icon that has to go. Pet skills describe their buffs with a BuffSpec instead; both kinds share the same playback.
package combat

import "math/rand"

func (tp *TurnProcessor) applySkillBuff(actor *Participant, targets []*Participant, info *SkillInfo) []*BattleAction {
	if rand.Float64() >= info.BuffRate {
		return nil
	}

	effectType := info.BuffEffect
	if effectType == StatusNormal {
		effectType = mapBuffIDToStatusEffect(info.BuffID)
	}
	if effectType == StatusNormal {
		return nil
	}

	duration := info.BuffDuration
	if duration <= 0 {
		duration = 2
	}
	var actions []*BattleAction
	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		effect := NewStatusEffect(effectType, duration, 0, actor.ID)
		effect.IconID = info.BuffIconID
		effect.TickEffID = info.TickEffID
		if state := tp.addShownEffect(target.ID, effect, nil); len(state) > 0 {
			actions = append(actions, tp.stateAction(target, state))
		}
	}
	return actions
}

func (tp *TurnProcessor) addShownEffect(targetID string, effect *StatusEffect, state map[string]interface{}) map[string]interface{} {
	if state == nil {
		state = map[string]interface{}{}
	}
	if replaced := tp.statusManager.AddEffect(targetID, effect); replaced > 0 {
		addBuffRemoval(state, replaced)
	}
	if icon := effect.icon(); icon > 0 && tp.statusManager.shows(targetID, icon) {
		state["buffAdd"] = map[string]interface{}{"id": icon}
	}
	return state
}

func (m *StatusEffectManager) shows(participantID string, icon int) bool {
	for _, held := range m.effects[participantID] {
		if held.icon() == icon {
			return true
		}
	}
	return false
}

func addBuffRemoval(state map[string]interface{}, icon int) {
	switch current := state["buffDel"].(type) {
	case nil:
		state["buffDel"] = icon
	case int:
		if current != icon {
			state["buffDel"] = []interface{}{current, icon}
		}
	case []interface{}:
		state["buffDel"] = append(current, icon)
	}
}

func (e *StatusEffect) icon() int {
	if e.Buff == nil {
		return e.IconID
	}
	if e.Buff.HasIcon {
		return e.Buff.ID
	}
	return 0
}

func mapBuffIDToStatusEffect(buffID int) StatusEffectType {
	switch buffID {
	case 1:
		return StatusDizzy
	case 2:
		return StatusConfusion
	case 3:
		return StatusSleep
	case 4:
		return StatusPoison
	case 5:
		return StatusFire
	case 6:
		return StatusIce
	case 7:
		return StatusLight
	case 8:
		return StatusSilence
	case 9:
		return StatusRebellion
	case 10:
		return StatusStone
	default:
		return StatusNormal
	}
}
