// Turn start resolution for one actor: damage over time and control effects.
// Every action built here must end its own playback on the Flash and H5 clients, so control uses
// the idle behaviour and damage over time uses the hurt behaviour followed by the death behaviour.
package combat

var controlEffectLabels = map[StatusEffectType]string{
	StatusDizzy: "Choáng",
	StatusSleep: "Ngủ",
	StatusStone: "Hóa đá",
}

func (tp *TurnProcessor) beginActorTurn(actor *Participant) ([]*BattleAction, bool) {
	round := tp.battle.CurrentRound
	turnResult := tp.statusManager.ProcessTurnStart(actor.ID, actor)
	tp.accuracyModifiers[actor.ID] = turnResult.AccuracyModifier

	actions := make([]*BattleAction, 0, 3)
	if turnResult.DamageTaken > 0 {
		displayHP := actor.CurrentHP - turnResult.DamageTaken
		actor.TakeDamage(turnResult.DamageTaken)
		dotAction := selfAction(round, actor, ActionTypeHurt)
		dotAction.Damage = turnResult.DamageTaken
		dotAction.Effects = []string{"dot"}
		dotAction.SourceState = map[string]interface{}{"hHp": displayHP}
		actions = append(actions, dotAction)
		tp.battle.AddAction(dotAction)

		if !actor.IsAlive {
			dieAction := selfAction(round, actor, ActionTypeDie)
			dieAction.IsNPC = actor.IsNPC
			tp.battle.AddAction(dieAction)
			return append(actions, dieAction), false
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
	return actions, true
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
