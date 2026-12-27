// Executes a character's active divine artifact skill (use_env = 5) from its ArtifactSkillProfile.
// Keeps pet/creature/class skill paths untouched and emits uSp/hMp/rMp/hSp/buffAdd/buffDel once per action group.
package combat

import (
	"mcgame-server/internal/domain/skill"
)

func (tp *TurnProcessor) executeArtifactSkill(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Artifact
	reducePct := tp.spCostReducePct(actor)
	if tp.isSkillOnCooldown(actor.ID, cmd.SkillID) || !profile.canPay(actor, reducePct) {
		return tp.executeAttack(actor, cmd)
	}

	resolver := NewTargetResolver(tp.battle)
	var targets []*Participant
	if profile.SingleChosenTarget {
		targets = resolver.ResolveTargets(actor, cmd.TargetID, TargetEnemy, AreaNone, 1)
	} else {
		targets = resolver.ResolveTargets(actor, cmd.TargetID, profile.Target, profile.Area, info.AreaSize)
	}
	if len(targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}

	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	cost := profile.pay(actor, reducePct)

	if profile.Class == ArtifactSkillDamage {
		return tp.executeArtifactDamage(actor, cmd, info, targets, cost)
	}
	return tp.executeArtifactSupport(actor, cmd, info, targets, cost)
}

func (tp *TurnProcessor) executeArtifactDamage(
	actor *Participant,
	cmd *BattleCommand,
	info *SkillInfo,
	targets []*Participant,
	cost map[string]interface{},
) []*BattleAction {
	profile := info.Artifact
	single := len(targets) == 1
	approach := single && skillRequiresApproach(info.Template)
	mult := 1.0
	if profile.MaxMult > profile.MinMult && profile.MinMult > 0 {
		mult = profile.MinMult + tp.rng.Float64()*(profile.MaxMult-profile.MinMult)
	} else if profile.MinMult > 0 {
		mult = profile.MinMult
	}

	var actions, after []*BattleAction
	totalMPDrained := 0
	for _, target := range targets {
		if !actor.IsAlive {
			break
		}
		if !target.IsAlive {
			continue
		}
		sk := *info.Template
		sk.Multiplier = mult
		execute := profile.ExecuteBelowPct > 0 && target.BossFlag <= 0 && target.MaxHP > 0 &&
			float64(target.CurrentHP)*100 < float64(target.MaxHP)*profile.ExecuteBelowPct
		if execute {
			sk.FixedDamage = true
			sk.TrueDamage = target.CurrentHP
			tp.ignoreDefend = true
		}
		dmgActions := tp.buildDamageActions(actor, target, &sk, ActionTypeSkill, cmd.SkillID, actor.CurrentMP, approach, single, single)
		tp.ignoreDefend = false
		actions = append(actions, dmgActions...)

		hit := artifactDamageHitTarget(dmgActions, actor.ID, target.ID)
		if hit && profile.DrainMaxMPPct > 0 && target.IsAlive && target.MaxMP > 0 && target.CurrentMP > 0 {
			pct := profile.DrainMaxMPPct
			if profile.BossHalf && target.BossFlag > 0 {
				pct *= 0.5
			}
			want := int(float64(target.MaxMP) * pct / 100)
			taken := min(want, target.CurrentMP)
			if taken > 0 {
				target.CurrentMP -= taken
				totalMPDrained += taken
				after = append(after, tp.stateAction(target, map[string]interface{}{"hMp": target.CurrentMP}))
			}
		}

		if hit && profile.DrainSPFlat > 0 && target.IsAlive {
			nextSP := max(target.CurrentSP-profile.DrainSPFlat, 0)
			if nextSP != target.CurrentSP {
				target.CurrentSP = nextSP
				after = append(after, tp.stateAction(target, map[string]interface{}{"hSp": target.CurrentSP}))
			}
		}
	}

	if len(actions) > 0 && len(cost) > 0 {
		if actions[0].SourceState == nil {
			actions[0].SourceState = map[string]interface{}{}
		}
		for key, value := range cost {
			actions[0].SourceState[key] = value
		}
	}

	actions = append(actions, after...)
	if totalMPDrained > 0 && actor.IsAlive && actor.CurrentMP < actor.MaxMP {
		gained := min(totalMPDrained, actor.MaxMP-actor.CurrentMP)
		if gained > 0 {
			actor.CurrentMP += gained
			actions = append(actions, tp.stateAction(actor, map[string]interface{}{"rMp": actor.CurrentMP}))
		}
	}

	if !approach || info.Template.SkillType != skill.SkillTypePhysical {
		actions = append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
	}
	return actions
}

func (tp *TurnProcessor) executeArtifactSupport(
	actor *Participant,
	cmd *BattleCommand,
	info *SkillInfo,
	targets []*Participant,
	cost map[string]interface{},
) []*BattleAction {
	profile := info.Artifact
	sk := info.Template
	globalEffID, globalEffMS := skillGlobalEffect(sk)
	opener := &BattleAction{
		Round:            tp.battle.CurrentRound,
		ActorID:          actor.ID,
		ActorPosition:    actor.Position,
		TargetID:         targets[0].ID,
		TargetPosition:   targets[0].Position,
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
	actions := []*BattleAction{opener}

	for _, target := range targets {
		if !target.IsAlive {
			continue
		}
		state := map[string]interface{}{}
		if profile.DispelHelpful {
			removed := tp.statusManager.removeWhere(target.ID, 0, func(e *StatusEffect) bool { return !e.harmful() })
			for key, value := range buffRemovalState(removed) {
				state[key] = value
			}
		}
		if profile.Buff != nil {
			rate := profile.BuffRate
			if profile.BossHalfRate && target.BossFlag > 0 {
				rate *= 0.5
			}
			if tp.artifactLandsOn(actor, target, rate, profile.Buff.Harmful) {
				spec := profile.Buff
				if profile.BossHalf && target.BossFlag > 0 {
					spec = cloneBuffHalved(spec)
				}
				tp.addShownEffect(target.ID, newBuffEffect(spec, profile.BuffRounds, actor), state)
			}
		}
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
	}

	actions = append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
	return actions
}

func (tp *TurnProcessor) artifactLandsOn(caster, target *Participant, ratePct float64, harmful bool) bool {
	return tp.debuffLandsOn(caster, target, ratePct, harmful)
}

func artifactDamageHitTarget(actions []*BattleAction, actorID, targetID string) bool {
	for _, a := range actions {
		if a == nil {
			continue
		}
		if a.ActionType == ActionTypeSkill && a.ActorID == actorID && a.TargetID == targetID && !a.IsMiss {
			return true
		}
	}
	return false
}
