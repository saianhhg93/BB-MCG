// Executes FIX_62 (C2/C3) character class damage, conditional damage, lifesteal, kill-heal, and healing skills.
package combat

import (
	"math"
	"slices"

	"mcgame-server/internal/domain/skill"
)

func (tp *TurnProcessor) executeClassDamage(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Class
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	preCostHP := actor.CurrentHP
	cost := profile.pay(actor)
	single := len(targets) == 1
	approach := single && skillRequiresApproach(info.Template)

	rampCount := 0
	if profile.RampBaseMult > 0 {
		if actor.SkillRampCounts == nil {
			actor.SkillRampCounts = map[int]int{}
		}
		rampCount = actor.SkillRampCounts[cmd.SkillID]
		actor.SkillRampCounts[cmd.SkillID] = rampCount + 1
	}

	origHit, origPra, origPraPct, origPraMag, origPraMagPct, origCritPct := actor.Hit, actor.PraDef, actor.PraDefPct, actor.PraMagDef, actor.PraMagDefPct, actor.CriticalPct
	chainMatched := false
	if profile.Element > 0 && actor.ElementChain != nil {
		if actor.ElementChain.ExpiresRound == tp.battle.CurrentRound && slices.Contains(actor.ElementChain.Elements, profile.Element) {
			chainMatched = true
		}
		actor.ElementChain = nil
	}
	if chainMatched {
		actor.CriticalPct = resolvePctStat(actor.CriticalPct, actor.Critical) + ClassSkillElementChainCritBonus
	}
	if profile.HitDelta != 0 {
		actor.Hit += profile.HitDelta
	}
	if profile.PenetrationDelta != 0 {
		newPhys := max(0.0, resolvePctStat(actor.PraDefPct, actor.PraDef)+profile.PenetrationDelta)
		actor.PraDefPct = newPhys
		actor.PraDef = int(math.Round(newPhys))
		newMag := max(0.0, resolvePctStat(actor.PraMagDefPct, actor.PraMagDef)+profile.PenetrationDelta)
		actor.PraMagDefPct = newMag
		actor.PraMagDef = int(math.Round(newMag))
	}
	if profile.DoublePenetration {
		newPhys := max(0.0, resolvePctStat(actor.PraDefPct, actor.PraDef)*2)
		actor.PraDefPct = newPhys
		actor.PraDef = int(math.Round(newPhys))
		newMag := max(0.0, resolvePctStat(actor.PraMagDefPct, actor.PraMagDef)*2)
		actor.PraMagDefPct = newMag
		actor.PraMagDef = int(math.Round(newMag))
	}
	defer func() {
		actor.Hit, actor.PraDef, actor.PraDefPct, actor.PraMagDef, actor.PraMagDefPct, actor.CriticalPct = origHit, origPra, origPraPct, origPraMag, origPraMagPct, origCritPct
	}()

	var actions, after []*BattleAction
	totalDealt := 0
	shouldHealActor := false

	for _, target := range targets {
		if !actor.IsAlive {
			break
		}
		if !target.IsAlive {
			continue
		}
		debuffs := tp.harmfulEffectCount(target.ID)
		if profile.RequireDefendOrDebuff && !tp.defendingIDs[target.ID] && debuffs == 0 {
			actions = append(actions, &BattleAction{
				Round:          tp.battle.CurrentRound,
				ActorID:        actor.ID,
				ActorPosition:  actor.Position,
				TargetID:       target.ID,
				TargetPosition: target.Position,
				ActionType:     ActionTypeSkill,
				BehaviorID:     resolveSkillBehaviorID(ActionTypeSkill, info.Template),
				SkillID:        cmd.SkillID,
				SkillType:      skillTypeOfTemplate(info.Template),
				SkillName:      info.Template.Name,
				IsMiss:         true,
			})
			continue
		}

		sk := *info.Template
		if profile.DamageMult > 0 {
			sk.Multiplier = profile.DamageMult
		}
		if profile.RampBaseMult > 0 {
			sk.Multiplier = profile.RampBaseMult + profile.RampStepMult*float64(rampCount)
		}
		if chainMatched {
			bonusPct := ClassSkillElementChainDamageBonusPct
			if actor.ElementChainDamageMult > 0 {
				bonusPct *= actor.ElementChainDamageMult
			}
			sk.Multiplier *= 1 + bonusPct/100
		}
		if profile.DebuffBonusPct > 0 && debuffs > 0 {
			bonus := min(float64(debuffs)*profile.DebuffBonusPct, profile.DebuffBonusCap)
			sk.Multiplier *= 1 + bonus/100
		}
		if profile.BleedBonusPct > 0 && tp.hasBleedEffect(target.ID) {
			sk.Multiplier *= 1 + profile.BleedBonusPct/100
		}
		if profile.LowHPMaxBonusPct > 0 && actor.MaxHP > 0 {
			missing := float64(max(actor.MaxHP-actor.CurrentHP, 0)) / float64(actor.MaxHP)
			sk.Multiplier *= 1 + profile.LowHPMaxBonusPct*missing/100
		}
		if profile.AgilityDamageMult > 0 && actor.Agility > 0 {
			sk.TrueDamage += int(math.Round(float64(actor.Agility) * profile.AgilityDamageMult))
		}
		if profile.TargetHPPctDamage > 0 {
			dmg := int(math.Round(float64(target.MaxHP) * profile.TargetHPPctDamage / 100))
			if profile.MaxAttackCapMult > 0 {
				capDmg := int(math.Round(float64(tp.effective(actor).Attack) * profile.MaxAttackCapMult))
				if capDmg > 0 && dmg > capDmg {
					dmg = capDmg
				}
			}
			sk.FixedDamage = true
			sk.TrueDamage = max(dmg, 1)
			if profile.IgnoreDefense {
				tp.ignoreDefend = true
			}
		} else if profile.CasterPreCostCurHPPct > 0 {
			dmg := int(math.Round(float64(preCostHP) * profile.CasterPreCostCurHPPct / 100))
			sk.FixedDamage = true
			sk.TrueDamage = max(dmg, 1)
		}

		beforeHP := target.CurrentHP
		dmgActions := tp.buildDamageActions(actor, target, &sk, ActionTypeSkill, cmd.SkillID, actor.CurrentMP, approach, single, single)
		tp.ignoreDefend = false
		actions = append(actions, dmgActions...)

		dealt := max(beforeHP-target.CurrentHP, 0)
		totalDealt += dealt
		missed := false
		for _, a := range dmgActions {
			if a.ActionType == ActionTypeSkill && a.IsMiss {
				missed = true
				break
			}
		}
		if profile.KillHealLostPct > 0 {
			nearDead := target.IsAlive && target.MaxHP > 0 && float64(target.CurrentHP)*100 <= float64(target.MaxHP)*ClassSkillNearDeathHPPct
			if !target.IsAlive || nearDead || (profile.HealOnMiss && missed) {
				shouldHealActor = true
			}
		}
		if profile.Buff != nil && target.IsAlive && !missed {
			if tp.classBuffLandsOn(actor, target, profile.BuffRate, profile.Buff.Harmful) {
				if state := tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, profile.BuffRounds, actor), nil); len(state) > 0 {
					after = append(after, tp.stateAction(target, state))
				}
			}
		}
		if profile.ExtraShotDamagePct > 0 && dealt > 0 && target.IsAlive && !missed && tp.roll100() < profile.ExtraShotChance {
			extraDmg := max(int(math.Round(float64(dealt)*profile.ExtraShotDamagePct/100)), 1)
			extraDmg = tp.buffedDamage(actor, target, &sk, extraDmg)
			if extraDmg > 0 {
				preExtraHP := target.CurrentHP
				if tp.savedFromDeath(target, actor, extraDmg) {
					extraDmg = 0
					after = append(after, tp.stateAction(target, deathSaveState(target)))
				}
				target.TakeDamage(extraDmg)
				totalDealt += max(preExtraHP-target.CurrentHP, 0)
				actions = append(actions, &BattleAction{
					Round:           tp.battle.CurrentRound,
					ActorID:         actor.ID,
					ActorPosition:   actor.Position,
					TargetID:        target.ID,
					TargetPosition:  target.Position,
					ActionType:      ActionTypeSkill,
					BehaviorID:      resolveSkillBehaviorID(ActionTypeSkill, &sk),
					SkillID:         cmd.SkillID,
					SkillType:       skillTypeOfTemplate(&sk),
					Damage:          extraDmg,
					TargetNewHP:     target.CurrentHP,
					TargetDisplayHP: preExtraHP - extraDmg,
					HasDisplayHP:    true,
					SkillEffID:      skillImpactEffect(&sk),
					BulletID:        skillBulletEffect(&sk),
					HitIndex:        max(resolveSkillAttackCount(&sk), 1),
				}, &BattleAction{
					Round:          tp.battle.CurrentRound,
					ActorID:        target.ID,
					ActorPosition:  target.Position,
					TargetID:       actor.ID,
					TargetPosition: actor.Position,
					ActionType:     ActionTypeHurt,
				})
				if !target.IsAlive {
					actions = append(actions, &BattleAction{
						Round:          tp.battle.CurrentRound,
						ActorID:        target.ID,
						ActorPosition:  target.Position,
						TargetID:       target.ID,
						TargetPosition: target.Position,
						ActionType:     ActionTypeDie,
						IsNPC:          target.IsNPC,
					})
					tp.triggerDeathBomb(target, actor)
				} else {
					actions = append(actions, &BattleAction{
						Round:          tp.battle.CurrentRound,
						ActorID:        target.ID,
						ActorPosition:  target.Position,
						TargetID:       target.ID,
						TargetPosition: target.Position,
						ActionType:     ActionTypeIdle,
					})
				}
			}
		}
	}

	if len(profile.NextElements) > 0 && actor.IsAlive && tp.roll100() < ClassSkillElementChainProcChance {
		actor.ElementChain = &ElementChainState{
			Elements:     append([]int(nil), profile.NextElements...),
			ExpiresRound: tp.battle.CurrentRound + 1,
		}
	}

	if len(actions) > 0 && len(cost) > 0 {
		if actions[0].SourceState == nil {
			actions[0].SourceState = map[string]interface{}{}
		}
		for k, v := range cost {
			actions[0].SourceState[k] = v
		}
	}
	actions = append(actions, after...)

	actorState := map[string]interface{}{}
	healTotal := 0
	if profile.LifestealPct > 0 && totalDealt > 0 {
		healTotal += int(math.Round(float64(totalDealt) * profile.LifestealPct / 100))
	}
	if shouldHealActor && actor.IsAlive && actor.MaxHP > actor.CurrentHP {
		healTotal += int(math.Round(float64(actor.MaxHP-actor.CurrentHP) * profile.KillHealLostPct / 100))
	}
	if healTotal > 0 && tp.heal(actor, healTotal) > 0 {
		actorState["rHp"] = actor.CurrentHP
	}
	if profile.SelfDebuffAfter != nil && actor.IsAlive {
		tp.addShownEffect(actor.ID, newBuffEffect(profile.SelfDebuffAfter, max(profile.SelfDebuffRounds, 1), actor), actorState)
	}
	if len(actorState) > 0 {
		actions = append(actions, tp.stateAction(actor, actorState))
	}
	if shouldTurnBackAfterStationarySkill(info.Template, approach) && info.Template.SkillType != skill.SkillTypePhysical {
		actions = append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
	}
	return actions
}

func (tp *TurnProcessor) executeClassHeal(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Class
	targets := tp.resolveClassTargets(actor, cmd, info)
	if len(targets) == 0 {
		targets = []*Participant{actor}
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	cost := profile.pay(actor)
	actions := []*BattleAction{tp.classSkillOpener(actor, targets[0], cmd, info, cost)}

	sk := *info.Template
	sk.SkillType = skill.SkillTypeHeal
	if profile.HealMult > 0 {
		sk.Multiplier = profile.HealMult
	}
	effActor := tp.effective(actor)
	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		amt := CalculateHealing(effActor, &sk)
		if profile.MissingHPMaxBonusPct > 0 && target.MaxHP > 0 {
			missing := float64(max(target.MaxHP-target.CurrentHP, 0)) / float64(target.MaxHP)
			amt = int(math.Round(float64(amt) * (1 + profile.MissingHPMaxBonusPct*missing/100)))
		}
		state := map[string]interface{}{}
		if tp.heal(target, amt) > 0 {
			state["rHp"] = target.CurrentHP
		}
		if profile.Buff != nil {
			tp.addShownEffect(target.ID, newBuffEffect(profile.Buff, max(profile.BuffRounds, 1), actor), state)
		}
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
	}
	return append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
}

func (tp *TurnProcessor) harmfulEffectCount(participantID string) int {
	count := 0
	for _, e := range tp.statusManager.GetEffects(participantID) {
		if e.harmful() {
			count++
		}
	}
	return count
}

func (tp *TurnProcessor) hasBleedEffect(participantID string) bool {
	for _, e := range tp.statusManager.GetEffects(participantID) {
		if e.Buff != nil && e.Buff.ID >= 317 && e.Buff.ID <= 326 {
			return true
		}
	}
	return false
}
