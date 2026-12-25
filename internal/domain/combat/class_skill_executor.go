// Executes FIX_62(C1) character class skills from their ClassSkillProfile.
// Keeps pet, creature, and divine artifact skill paths untouched and emits deterministic playback state keys.
package combat

import (
	"math"
	"math/rand"

	"mcgame-server/internal/domain/skill"
)

func (tp *TurnProcessor) roll100() float64 {
	if tp.rng != nil {
		return tp.rng.Float64() * 100
	}
	return rand.Float64() * 100
}

func (tp *TurnProcessor) executeClassSkill(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Class
	if tp.isSkillOnCooldown(actor.ID, cmd.SkillID) || !profile.canPay(actor) {
		return tp.executeAttack(actor, cmd)
	}
	switch profile.Mode {
	case ClassSkillDamageWithHPCost:
		return tp.executeClassDamageWithHPCost(actor, cmd, info)
	case ClassSkillRevive:
		return tp.executeClassRevive(actor, cmd, info)
	case ClassSkillCleanse:
		return tp.executeClassCleanse(actor, cmd, info)
	case ClassSkillHealCleanse:
		return tp.executeClassHealCleanse(actor, cmd, info)
	case ClassSkillBuff:
		return tp.executeClassBuff(actor, cmd, info)
	case ClassSkillDrainMP:
		return tp.executeClassDrainMP(actor, cmd, info)
	default:
		return tp.executeAttack(actor, cmd)
	}
}

func (tp *TurnProcessor) classSkillOpener(actor, first *Participant, cmd *BattleCommand, info *SkillInfo, cost map[string]interface{}) *BattleAction {
	sk := info.Template
	return &BattleAction{
		Round:          tp.battle.CurrentRound,
		ActorID:        actor.ID,
		ActorPosition:  actor.Position,
		TargetID:       first.ID,
		TargetPosition: first.Position,
		ActionType:     ActionTypeSkill,
		BehaviorID:     7,
		SkillID:        cmd.SkillID,
		SkillType:      skillTypeOfTemplate(sk),
		SkillName:      sk.Name,
		FrontEffID:     sk.FrontEffID,
		SkillEffID:     sk.SkillEffID,
		SourceState:    cost,
	}
}

func (tp *TurnProcessor) resolveClassTargets(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*Participant {
	profile := info.Class
	targetType := profile.Target
	if targetType == 0 {
		targetType = info.CombatTarget
	}
	area := profile.Area
	if area == AreaNone {
		area = info.AreaType
	}
	return NewTargetResolver(tp.battle).ResolveTargets(actor, cmd.TargetID, targetType, area, info.AreaSize)
}

func (tp *TurnProcessor) executeClassDamageWithHPCost(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	resolver := NewTargetResolver(tp.battle)
	targets := resolver.ResolveTargets(actor, cmd.TargetID, info.CombatTarget, info.AreaType, info.AreaSize)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	cost := info.Class.pay(actor)
	single := len(targets) == 1
	approach := single && skillRequiresApproach(info.Template)
	actions := make([]*BattleAction, 0, len(targets)+1)
	for _, target := range targets {
		if !actor.IsAlive {
			break
		}
		if !target.IsAlive {
			continue
		}
		actions = append(actions, tp.buildDamageActions(actor, target, info.Template, ActionTypeSkill, cmd.SkillID, actor.CurrentMP, approach, single, single)...)
	}
	if len(actions) > 0 && len(cost) > 0 {
		if actions[0].SourceState == nil {
			actions[0].SourceState = map[string]interface{}{}
		}
		for k, v := range cost {
			actions[0].SourceState[k] = v
		}
	}
	if shouldTurnBackAfterStationarySkill(info.Template, approach) && info.Template.SkillType != skill.SkillTypePhysical {
		actions = append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
	}
	return actions
}

func (tp *TurnProcessor) executeClassCleanse(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	profile := info.Class
	cost := profile.pay(actor)
	actions := []*BattleAction{tp.classSkillOpener(actor, targets[0], cmd, info, cost)}
	harmful := func(e *StatusEffect) bool { return e.harmful() }

	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		state := map[string]interface{}{}
		if profile.CleanseCountWeights != [3]float64{} {
			w := profile.CleanseCountWeights
			r := tp.roll100()
			limit := 0
			switch {
			case r < w[2]:
				limit = 3
			case r < w[2]+w[1]:
				limit = 2
			case r < w[2]+w[1]+w[0]:
				limit = 1
			}
			if limit > 0 {
				removed := tp.statusManager.removeWhere(target.ID, limit, harmful)
				for k, v := range buffRemovalState(removed) {
					state[k] = v
				}
			}
		} else if profile.CleanseChance > 0 && tp.roll100() < profile.CleanseChance {
			removed := tp.statusManager.removeWhere(target.ID, profile.CleanseLimit, harmful)
			for k, v := range buffRemovalState(removed) {
				state[k] = v
			}
		}
		if profile.Buff != nil && (profile.BuffRate <= 0 || tp.roll100() < profile.BuffRate) {
			tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), state)
		}
		if len(state) > 0 {
			actions = append(actions, tp.stateAction(target, state))
		}
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) executeClassRevive(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Class
	var target *Participant
	resolver := NewTargetResolver(tp.battle)
	if profile.Target == TargetSelfPet {
		pet := resolver.resolveSelfPet(actor)
		if pet != nil && !pet.IsAlive {
			target = pet
		}
	} else {
		if chosen := tp.battle.GetParticipant(cmd.TargetID); chosen != nil && chosen.Side == actor.Side && !chosen.IsAlive {
			target = chosen
		} else if dead := resolver.GetValidTargets(actor, TargetDeadTeam, false); len(dead) > 0 {
			target = dead[0]
		}
	}
	if target == nil {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	cost := profile.pay(actor)
	target.IsAlive = true
	target.CurrentHP = max(int(math.Round(float64(target.MaxHP)*profile.ReviveHPPct/100)), 1)
	tp.statusManager.ClearEffects(target.ID)

	state := map[string]interface{}{"reborn": target.CurrentHP}
	if profile.Buff != nil {
		tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), state)
	}
	return []*BattleAction{
		tp.classSkillOpener(actor, target, cmd, info, cost),
		tp.stateAction(target, state),
		buildTurnBackAction(tp.battle.CurrentRound, actor),
	}
}

func (tp *TurnProcessor) executeClassHealCleanse(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	profile := info.Class
	cost := profile.pay(actor)
	actions := []*BattleAction{tp.classSkillOpener(actor, targets[0], cmd, info, cost)}
	harmful := func(e *StatusEffect) bool { return e.harmful() }

	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		state := map[string]interface{}{}
		amount := int(math.Round(float64(target.MaxHP) * profile.HealMaxHPPct / 100))
		if tp.heal(target, amount) > 0 {
			state["rHp"] = target.CurrentHP
		}
		if profile.CleanseChance > 0 && tp.roll100() < profile.CleanseChance {
			limit := profile.CleanseLimit
			if limit <= 0 {
				limit = 1
			}
			removed := tp.statusManager.removeWhere(target.ID, limit, harmful)
			for k, v := range buffRemovalState(removed) {
				state[k] = v
			}
		}
		if len(state) > 0 {
			actions = append(actions, tp.stateAction(target, state))
		}
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) executeClassBuff(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	profile := info.Class
	if profile.TargetSacrificeMaxHPPct > 0 {
		t := targets[0]
		sac := int(math.Round(float64(t.MaxHP) * profile.TargetSacrificeMaxHPPct / 100))
		if !t.IsAlive || t.CurrentHP <= sac {
			return tp.executeAttack(actor, cmd)
		}
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	cost := profile.pay(actor)
	actions := []*BattleAction{tp.classSkillOpener(actor, targets[0], cmd, info, cost)}
	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		state := map[string]interface{}{}
		if profile.TargetSacrificeMaxHPPct > 0 {
			sac := int(math.Round(float64(target.MaxHP) * profile.TargetSacrificeMaxHPPct / 100))
			target.CurrentHP -= sac
			state["hHp"] = target.CurrentHP
		}
		if profile.Buff != nil && (profile.BuffRate <= 0 || tp.roll100() < profile.BuffRate) {
			tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), state)
		}
		if len(state) > 0 {
			actions = append(actions, tp.stateAction(target, state))
		}
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) executeClassDrainMP(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	profile := info.Class
	casterCurMP := actor.CurrentMP
	cost := profile.pay(actor)
	actions := []*BattleAction{tp.classSkillOpener(actor, targets[0], cmd, info, cost)}
	for _, target := range targets {
		if !target.IsAlive || target.CurrentMP <= 0 {
			continue
		}
		a := float64(target.CurrentMP) * profile.DrainTargetMPPct / 100
		b := float64(casterCurMP) * profile.DrainCasterMPPct / 100
		lo, hi := min(a, b), max(a, b)
		raw := lo + (hi-lo)*(tp.roll100()/100)
		minKeep := int(math.Ceil(float64(target.CurrentMP) * profile.DrainKeepTargetMPPct / 100))
		maxDrain := max(target.CurrentMP-minKeep, 0)
		drain := min(int(math.Round(raw)), maxDrain)
		if drain > 0 {
			target.CurrentMP -= drain
			actions = append(actions, tp.stateAction(target, map[string]interface{}{"hMp": target.CurrentMP}))
		}
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}
