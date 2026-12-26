// Active skills of the guarding fairy. The owner's list has five places; place n is used in rounds n, n+5, n+10 and so
// on, just before the owner acts, and an owner who cannot act does not get it. The skill puts its buff on the owner. The
// cast is made before the action, so the round it is cast in is already the first round of the buff.
//
// Some of these buffs do something when the owner's attack hits (OnHit). Of several targets one is picked at random and
// the chance is rolled once, on the first blow it took; a further blow, a combo or a counter does not roll again.
package combat

const fairySkillPlaces = 5

type OnHitEffect struct {
	Chance       float64
	Buff         *BuffSpec
	Rounds       int
	DamageTick   float64
	LifestealPct float64
}

type FairySkill struct {
	SkillID int
	Buff    *BuffSpec
	Rounds  int
	Chance  float64
}

func (tp *TurnProcessor) fairyTurn(owner *Participant) []*BattleAction {
	if len(owner.FairySkills) == 0 || tp.battle.CurrentRound < 1 {
		return nil
	}
	place := (tp.battle.CurrentRound - 1) % fairySkillPlaces
	if place >= len(owner.FairySkills) {
		return nil
	}
	cast := owner.FairySkills[place]
	if cast == nil || cast.Buff == nil || tp.roll100() >= cast.Chance {
		return nil
	}
	effect := newBuffEffect(cast.Buff, cast.Rounds, owner)
	effect.Duration = max(cast.Rounds-1, 0)
	firstHeal := effect.TickHP
	state := tp.addShownEffect(owner.ID, effect, nil)
	if firstHeal > 0 && tp.heal(owner, firstHeal) > 0 {
		state["rHp"] = owner.CurrentHP
	}
	if len(state) == 0 {
		return nil
	}
	action := tp.stateAction(owner, state)
	tp.battle.AddAction(action)
	return []*BattleAction{action}
}

func (tp *TurnProcessor) onHitEffects(owner *Participant, actions []*BattleAction) []*BattleAction {
	if owner == nil || !owner.IsAlive {
		return nil
	}
	var auras []*OnHitEffect
	for _, effect := range tp.statusManager.buffs(owner.ID) {
		if effect.Buff.OnHit != nil {
			auras = append(auras, effect.Buff.OnHit)
		}
	}
	if len(auras) == 0 {
		return nil
	}
	var struck []*Participant
	firstBlow := map[string]int{}
	total := 0
	for _, action := range actions {
		if action == nil || action.ActorID != owner.ID || action.IsMiss || action.Damage <= 0 ||
			(action.ActionType != ActionTypeAttack && action.ActionType != ActionTypeSkill) {
			continue
		}
		target := tp.battle.GetParticipant(action.TargetID)
		if target == nil || target.Side == owner.Side {
			continue
		}
		total += action.Damage
		if _, seen := firstBlow[target.ID]; !seen {
			firstBlow[target.ID] = action.Damage
			struck = append(struck, target)
		}
	}
	if len(struck) == 0 {
		return nil
	}
	var after []*BattleAction
	for _, aura := range auras {
		if aura.LifestealPct > 0 && tp.roll100() < aura.Chance &&
			tp.heal(owner, int(float64(total)*aura.LifestealPct/100)) > 0 {
			after = append(after, tp.stateAction(owner, map[string]interface{}{"rHp": owner.CurrentHP}))
		}
		if aura.Buff == nil {
			continue
		}
		target := struck[min(int(tp.roll100()*float64(len(struck))/100), len(struck)-1)]
		if !target.IsAlive || !tp.debuffLandsOn(owner, target, aura.Chance, true) {
			continue
		}
		effect := newBuffEffect(aura.Buff, aura.Rounds, owner)
		effect.TickHP -= int(float64(firstBlow[target.ID]) * aura.DamageTick / 100)
		if state := tp.addShownEffect(target.ID, effect, nil); len(state) > 0 {
			after = append(after, tp.stateAction(target, state))
		}
	}
	return after
}

func (p *Participant) addMissingHPAttack(base *Participant, spec *BuffSpec) {
	if spec.AttackPerLostHP <= 0 || spec.LostHPStep <= 0 || base.MaxHP <= 0 {
		return
	}
	lost := float64(max(base.MaxHP-base.CurrentHP, 0)) * 100 / float64(base.MaxHP)
	raise := float64(int(lost/spec.LostHPStep)) * spec.AttackPerLostHP / 100
	p.Attack += int(float64(base.Attack) * raise)
	p.MagicAttack += int(float64(base.MagicAttack) * raise)
}
