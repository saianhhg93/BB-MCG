// Turn start resolution for one actor: damage over time and control effects.
// Every action built here must end its own playback on the Flash and H5 clients, so control uses
// the idle behaviour and damage over time uses the hurt behaviour followed by the death behaviour.
package combat

var controlEffectLabels = map[StatusEffectType]string{
	StatusDizzy: "Choáng",
	StatusSleep: "Ngủ",
	StatusStone: "Hóa đá",
	StatusBind:  "Trói",
}

func (tp *TurnProcessor) beginActorTurn(actor *Participant) ([]*BattleAction, bool) {
	round := tp.battle.CurrentRound
	damageImmune := tp.hasDamageImmune(actor.ID)
	turnResult := tp.statusManager.ProcessTurnStart(actor.ID, actor)
	turnResult.DamageTaken += tp.battle.supportDamage(actor)
	if damageImmune {
		turnResult.DamageTaken = 0
		if turnResult.HPChange < 0 {
			turnResult.HPChange = 0
		}
	}
	tp.accuracyModifiers[actor.ID] = turnResult.AccuracyModifier

	actions := tp.applyTurnTicks(actor, turnResult)
	if tp.savedFromDeath(actor, nil, turnResult.DamageTaken) {
		turnResult.DamageTaken = 0
		save := tp.stateAction(actor, deathSaveState(actor))
		tp.battle.AddAction(save)
		actions = append(actions, save)
	}
	if turnResult.DamageTaken > 0 {
		displayHP := actor.CurrentHP - turnResult.DamageTaken
		actor.TakeDamage(turnResult.DamageTaken)
		dotAction := selfAction(round, actor, ActionTypeHurt)
		dotAction.Damage = turnResult.DamageTaken
		dotAction.Effects = []string{"dot"}
		dotAction.SourceState = map[string]interface{}{"hHp": displayHP}
		if turnResult.TickEffID > 0 {
			dotAction.SourceState["skillEff"] = turnResult.TickEffID
		}
		actions = append(actions, dotAction)
		tp.battle.AddAction(dotAction)

		if !actor.IsAlive {
			dieAction := selfAction(round, actor, ActionTypeDie)
			dieAction.IsNPC = actor.IsNPC
			tp.battle.AddAction(dieAction)
			actions = append(actions, dieAction)
			tp.triggerDeathBomb(actor, nil)
			for _, react := range tp.takeReactions() {
				tp.battle.AddAction(react)
				actions = append(actions, react)
			}
			return actions, false
		}
		actions = append(actions, selfAction(round, actor, ActionTypeIdle))
	}

	if !turnResult.CanAct {
		blocked := selfAction(round, actor, ActionTypeIdle)
		blocked.Effects = []string{GetStatusEffectName(turnResult.BlockingEffect)}
		if label := controlEffectLabels[turnResult.BlockingEffect]; label != "" {
			blocked.SourceState = map[string]interface{}{"status": label}
		}
		return append(actions, blocked), false
	}
	actions = append(actions, tp.turnProcs(actor)...)
	return append(actions, tp.fairyTurn(actor)...), true
}

func selfAction(round int, actor *Participant, actionType ActionType) *BattleAction {
	return &BattleAction{
		Round:          round,
		ActorID:        actor.ID,
		ActorPosition:  actor.Position,
		TargetID:       actor.ID,
		TargetPosition: actor.Position,
		ActionType:     actionType,
	}
}

func isDamageOverTimeAction(action *BattleAction) bool {
	return action != nil && len(action.Effects) > 0 && action.Effects[0] == "dot"
}

func (tp *TurnProcessor) applyTurnTicks(actor *Participant, turn *TurnStartResult) []*BattleAction {
	actions := make([]*BattleAction, 0, 3)
	if turn.HPChange < 0 {
		turn.DamageTaken -= turn.HPChange
	}
	state := map[string]interface{}{}
	ended := turn.Ended
	if turn.Cleanse {
		harmful := func(e *StatusEffect) bool { return e.harmful() }
		ended = append(ended, tp.statusManager.removeWhere(actor.ID, 1, harmful)...)
	}
	for key, value := range buffRemovalState(ended) {
		state[key] = value
	}
	if tp.heal(actor, turn.HPChange) > 0 {
		state["rHp"] = actor.CurrentHP
	}
	if mp := min(max(actor.CurrentMP+turn.MPChange, 0), actor.MaxMP); turn.MPChange != 0 && mp != actor.CurrentMP {
		key := "rMp"
		if mp < actor.CurrentMP {
			key = "hMp"
		}
		actor.CurrentMP = mp
		state[key] = mp
	}
	if sp := min(actor.CurrentSP+actor.TurnSP, actor.MaxSP); actor.TurnSP > 0 && sp > actor.CurrentSP {
		actor.CurrentSP = sp
		state["rSp"] = sp
	}
	if len(state) > 0 {
		action := tp.stateAction(actor, state)
		tp.battle.AddAction(action)
		actions = append(actions, action)
	}
	return actions
}
