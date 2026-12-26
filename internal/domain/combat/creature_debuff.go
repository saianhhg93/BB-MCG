// FIX_75 Part E (D1 = a): applies pure creature debuff skills built from data_tbl_buff.
// Character and pet actors never enter this path.
package combat

func (p *Participant) isCreatureActor() bool {
	if p == nil {
		return false
	}
	return p.EntityType == ParticipantTypeCreature || (p.IsNPC && p.EntityType == 0)
}

func (tp *TurnProcessor) applyCreatureDebuff(actor *Participant, targets []*Participant, info *SkillInfo) []*BattleAction {
	spec := info.CreatureDebuff
	if spec == nil {
		return nil
	}
	ratePct := info.BuffRate * 100
	if ratePct <= 0 {
		ratePct = 100
	}
	duration := info.BuffDuration
	if duration <= 0 {
		duration = 2
	}
	var actions []*BattleAction
	for _, target := range targets {
		if target == nil || !target.IsAlive {
			continue
		}
		if !tp.debuffLandsOn(actor, target, ratePct, spec.Harmful) {
			continue
		}
		if state := tp.addShownEffect(target.ID, newBuffEffect(spec, duration, actor), nil); len(state) > 0 {
			actions = append(actions, tp.stateAction(target, state))
		}
	}
	return actions
}
