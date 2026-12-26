// Executes FIX_62 (C1, C2, C3) character class support, cleanse, revive, guard, buff, berserk, random-strike,
// and MP-drain skills from their ClassSkillProfile. Pet, creature, and artifact paths stay untouched.
package combat

import (
	"math"
	"math/rand"
)

func (tp *TurnProcessor) roll100() float64 {
	if tp.rng != nil {
		return tp.rng.Float64() * 100
	}
	return rand.Float64() * 100
}

func (tp *TurnProcessor) classBuffLandsOn(caster, target *Participant, ratePct float64, harmful bool) bool {
	return tp.debuffLandsOn(caster, target, ratePct, harmful)
}

func (tp *TurnProcessor) executeClassSkill(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Class
	if tp.isSkillOnCooldown(actor.ID, cmd.SkillID) || !profile.canPay(actor) {
		return tp.executeAttack(actor, cmd)
	}
	switch profile.Mode {
	case ClassSkillDamageWithHPCost, ClassSkillDamage:
		return tp.executeClassDamage(actor, cmd, info)
	case ClassSkillHeal:
		return tp.executeClassHeal(actor, cmd, info)
	case ClassSkillRevive:
		return tp.executeClassRevive(actor, cmd, info)
	case ClassSkillCleanse:
		return tp.executeClassCleanse(actor, cmd, info)
	case ClassSkillHealCleanse:
		return tp.executeClassHealCleanse(actor, cmd, info)
	case ClassSkillBuff:
		return tp.executeClassBuff(actor, cmd, info)
	case ClassSkillGuard:
		return tp.executeClassGuard(actor, cmd, info)
	case ClassSkillBerserkSoul:
		return tp.executeClassBerserkSoul(actor, cmd, info)
	case ClassSkillRandomStrike:
		return tp.executeClassRandomStrike(actor, cmd, info)
	case ClassSkillDrainMP:
		return tp.executeClassDrainMP(actor, cmd, info)
	default:
		return tp.executeAttack(actor, cmd)
	}
}

func (tp *TurnProcessor) classSkillOpener(actor, first *Participant, cmd *BattleCommand, info *SkillInfo, cost map[string]interface{}) *BattleAction {
	sk := info.Template
	globalEffID, globalEffMS := skillGlobalEffect(sk)
	return &BattleAction{
		Round:            tp.battle.CurrentRound,
		ActorID:          actor.ID,
		ActorPosition:    actor.Position,
		TargetID:         first.ID,
		TargetPosition:   first.Position,
		ActionType:       ActionTypeSkill,
		BehaviorID:       7,
		SkillID:          cmd.SkillID,
		SkillType:        skillTypeOfTemplate(sk),
		SkillName:        sk.Name,
		FrontEffID:       sk.FrontEffID,
		GlobalFrontEffID: globalEffID,
		GlobalEffMS:      globalEffMS,
		SourceState:      cost,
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
		if profile.Buff != nil && (profile.BuffRate <= 0 || tp.classBuffLandsOn(actor, target, profile.BuffRate, profile.Buff.Harmful)) {
			tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), state)
		}
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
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
	actions := []*BattleAction{tp.classSkillOpener(actor, target, cmd, info, cost)}
	actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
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
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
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
		if profile.Buff != nil && profile.Buff.TauntNPCOnly && !target.IsNPC {
			continue
		}
		state := map[string]interface{}{}
		if profile.TargetSacrificeMaxHPPct > 0 {
			sac := int(math.Round(float64(target.MaxHP) * profile.TargetSacrificeMaxHPPct / 100))
			target.CurrentHP -= sac
			state["hHp"] = target.CurrentHP
		}
		if profile.Buff != nil && (profile.BuffRate <= 0 || tp.classBuffLandsOn(actor, target, profile.BuffRate, profile.Buff.Harmful)) {
			tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), state)
		}
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) executeClassGuard(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	guarded := targets[0]
	if guarded.ID == actor.ID {
		for _, ally := range tp.battle.GetAliveParticipants(actor.Side) {
			if ally.ID != actor.ID {
				guarded = ally
				break
			}
		}
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	profile := info.Class
	cost := profile.pay(actor)
	eff := newBuffEffect(profile.Buff, max(profile.BuffRounds, 1), actor)
	eff.GuardTargetID = guarded.ID
	state := tp.addShownEffect(actor.ID, eff, nil)
	actions := []*BattleAction{tp.classSkillOpener(actor, guarded, cmd, info, cost)}
	if guarded.ID == actor.ID {
		actions = tp.appendSupportStateAction(actions, actor, actor, info.Template, state)
	} else {
		if len(state) > 0 {
			actions = append(actions, tp.stateAction(actor, state))
		}
		actions = tp.appendSupportStateAction(actions, actor, guarded, info.Template, nil)
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) executeClassBerserkSoul(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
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
	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		state := tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), nil)
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
	}
	alive := float64(len(tp.battle.GetAliveParticipants(actor.Side)))
	if alive > 0 {
		selfSpec := &BuffSpec{
			ID:             profile.Buff.ID + 100000,
			Name:           profile.Buff.Name,
			Status:         StatusNormal,
			Percent:        true,
			HasIcon:        false,
			Props:          []BuffProp{{ID: propPenetration, Value: profile.BerserkPerAllyPen * alive}},
			ResiDefyBonus:  profile.BerserkPerAllyResiDefy * alive,
			ResiCritBonus:  profile.BerserkPerAllyResiCrit * alive,
			DamageDealtPct: profile.BerserkPerAllyDmgPct * alive,
		}
		tp.statusManager.AddEffect(actor.ID, newBuffEffect(selfSpec, profile.BuffRounds, actor))
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) executeClassRandomStrike(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Class
	cost := profile.pay(actor)
	actions := []*BattleAction{tp.classSkillOpener(actor, actor, cmd, info, cost)}
	var selfState map[string]interface{}
	if profile.Buff != nil {
		selfState = tp.addShownEffect(actor.ID, newBuffEffect(profile.Buff, max(profile.BuffRounds, 1), actor), nil)
	}
	actions = tp.appendSupportStateAction(actions, actor, actor, info.Template, selfState)
	if tp.roll100() < profile.RandomStrikeChance {
		var choices []int
		for _, sid := range actor.LearnedSkillIDs {
			if sid == cmd.SkillID || sid <= 0 {
				continue
			}
			si := tp.getSkillInfo(sid)
			if si == nil || si.Kind == 2 || si.Artifact != nil || si.Template == nil {
				continue
			}
			if si.Template.SkillType == 1 || si.Template.SkillType == 2 {
				choices = append(choices, sid)
			}
		}
		if len(choices) > 0 {
			chosen := choices[int(tp.roll100())%len(choices)]
			subCmd := &BattleCommand{ActorID: actor.ID, TargetID: cmd.TargetID, ActionType: ClientActionSkill, SkillID: chosen}
			return append(actions, tp.executeSkill(actor, subCmd)...)
		}
		return append(actions, tp.executeAttack(actor, cmd)...)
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
			actions = tp.appendSupportStateAction(actions, actor, target, info.Template, map[string]interface{}{"hMp": target.CurrentMP})
		}
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}
