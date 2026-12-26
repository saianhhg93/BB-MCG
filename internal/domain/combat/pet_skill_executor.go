// Runs a pet's active skill from its PetSkillProfile.
//
// Playback order both clients accept: the cast (or the attack group built by buildDamageActions), then one idle action
// per participant whose numbers or buffs changed, then the turn back. Several values can travel in one idle action.
package combat

import (
	"math"
	"math/rand"
	"strconv"

	"mcgame-server/internal/domain/skill"
)

const bossPercentHPAttackCap = 5

type petSkillCast struct {
	actor     *Participant
	cmd       *BattleCommand
	info      *SkillInfo
	profile   *PetSkillProfile
	targets   []*Participant
	cost      map[string]interface{}
	swallowed float64
}

func (tp *TurnProcessor) executePetSkill(actor *Participant, cmd *BattleCommand, info *SkillInfo) []*BattleAction {
	profile := info.Pet
	if tp.isSkillOnCooldown(actor.ID, cmd.SkillID) || !profile.canPay(actor) {
		return tp.executeAttack(actor, cmd)
	}
	cast := &petSkillCast{actor: actor, cmd: cmd, info: info, profile: profile}
	if profile.Class == PetSkillRevive {
		cast.targets = tp.reviveTargets(actor, info)
	} else {
		side := profile.Target
		if side == TargetAll {
			side = TargetTeam
			if chosen := tp.battle.GetParticipant(cmd.TargetID); chosen != nil && chosen.Side != actor.Side {
				side = TargetEnemy
			}
		}
		cast.targets = NewTargetResolver(tp.battle).ResolveTargets(actor, cmd.TargetID, side, profile.Area, info.AreaSize)
	}
	if len(cast.targets) == 0 {
		return tp.executeAttack(actor, cmd)
	}
	if info.Template.Cooldown > 0 {
		tp.startSkillCooldown(actor.ID, cmd.SkillID, info.Template.Cooldown)
	}
	cast.cost = profile.pay(actor)
	if profile.Class == PetSkillDamage {
		return tp.petDamage(cast)
	}
	actions := []*BattleAction{tp.petSkillOpener(cast)}
	for _, target := range cast.targets {
		state := tp.petSupport(cast, target)
		actions = tp.appendSupportStateAction(actions, actor, target, info.Template, state)
	}
	if cast.swallowed > 0 {
		state := map[string]interface{}{}
		if tp.heal(actor, int(cast.swallowed*float64(actor.MaxHP))) > 0 {
			state["rHp"] = actor.CurrentHP
		}
		actor.CurrentMP = min(actor.CurrentMP+int(cast.swallowed*float64(actor.MaxMP)), actor.MaxMP)
		state["rMp"] = actor.CurrentMP
		actions = append(actions, tp.stateAction(actor, state))
	}
	return append(actions, tp.casterActions(cast, false)...)
}

func (tp *TurnProcessor) petSkillOpener(c *petSkillCast) *BattleAction {
	sk := c.info.Template
	first := c.targets[0]
	globalEffID, globalEffMS := skillGlobalEffect(sk)
	return &BattleAction{
		Round:            tp.battle.CurrentRound,
		ActorID:          c.actor.ID,
		ActorPosition:    c.actor.Position,
		TargetID:         first.ID,
		TargetPosition:   first.Position,
		ActionType:       ActionTypeSkill,
		BehaviorID:       7,
		SkillID:          c.cmd.SkillID,
		SkillType:        skillTypeOfTemplate(sk),
		SkillName:        sk.Name,
		FrontEffID:       sk.FrontEffID,
		GlobalFrontEffID: globalEffID,
		GlobalEffMS:      globalEffMS,
		SourceState:      c.cost,
	}
}

func (tp *TurnProcessor) petDamage(cast *petSkillCast) []*BattleAction {
	actions := tp.petDamagePass(cast)
	if cast.profile.RepeatChance > 0 && rand.Float64()*100 < cast.profile.RepeatChance {
		alive := cast.targets[:0:0]
		for _, target := range cast.targets {
			if target.IsAlive {
				alive = append(alive, target)
			}
		}
		if len(alive) > 0 {
			again := *cast
			again.targets, again.cost = alive, nil
			actions = append(actions, tp.petDamagePass(&again)...)
		}
	}
	return actions
}

func (tp *TurnProcessor) petDamagePass(cast *petSkillCast) []*BattleAction {
	actor, profile := cast.actor, cast.profile
	single := len(cast.targets) == 1
	approach := single && skillRequiresApproach(cast.info.Template)
	multiplier := profile.multiplierFor(actor, rand.Float64())
	var actions, after []*BattleAction
	dealt, kills := 0, 0
	for _, target := range cast.targets {
		if !actor.IsAlive {
			break
		}
		if !target.IsAlive {
			continue
		}
		before := target.CurrentHP
		sk := tp.petDamageTemplate(cast, target, multiplier)
		actions = append(actions, tp.buildDamageActions(actor, target, sk, ActionTypeSkill, cast.cmd.SkillID, actor.CurrentMP, approach, single, single)...)
		lost := before - target.CurrentHP
		dealt += max(lost, 0)
		if !target.IsAlive {
			kills++
			continue
		}
		if lost > 0 {
			if state := tp.petHitEffects(cast, target); len(state) > 0 {
				after = append(after, tp.stateAction(target, state))
			}
		}
	}
	if len(actions) > 0 && cast.cost != nil {
		if actions[0].SourceState == nil {
			actions[0].SourceState = map[string]interface{}{}
		}
		for key, value := range cast.cost {
			actions[0].SourceState[key] = value
		}
	}
	actions = append(actions, after...)
	state := map[string]interface{}{}
	recovery := float64(dealt)*profile.LifestealPct/100 + float64(actor.MaxHP)*profile.SelfHealMaxPct/100
	if kills > 0 {
		recovery += float64(actor.MaxHP-actor.CurrentHP) * profile.KillHealLostPct / 100
	}
	healed := tp.heal(actor, int(recovery))
	if healed > 0 {
		state["rHp"] = actor.CurrentHP
	}
	if profile.BuffOnCaster && dealt > 0 {
		tp.addPetBuffs(cast, actor, state)
	}
	if len(state) > 0 {
		actions = append(actions, tp.stateAction(actor, state))
	}
	return append(actions, tp.casterActions(cast, approach || kills > 0 && profile.SelfStun == SelfStunUnlessKill)...)
}

func (tp *TurnProcessor) casterActions(cast *petSkillCast, killed bool) []*BattleAction {
	var actions []*BattleAction
	rule, actor := cast.profile.SelfStun, cast.actor
	if actor.IsAlive && (rule == SelfStunAlways || rule == SelfStunUnlessKill && !killed) {
		tp.statusManager.AddEffect(actor.ID, newBuffEffect(selfStunBuff, 1, actor))
		actions = append(actions, tp.stateAction(actor, map[string]interface{}{"buffAdd": map[string]interface{}{"id": selfStunBuff.ID}}))
	}
	if cast.info.Template.SkillType != skill.SkillTypePhysical || cast.profile.Class != PetSkillDamage {
		actions = append(actions, buildTurnBackAction(tp.battle.CurrentRound, actor))
	}
	return actions
}

var selfStunBuff = &BuffSpec{ID: 14, Name: "Thất Hồn", Status: StatusDizzy, Harmful: true, HasIcon: true}

func (tp *TurnProcessor) petDamageTemplate(cast *petSkillCast, target *Participant, multiplier float64) *skill.SkillTemplate {
	sk, profile, actor := *cast.info.Template, cast.profile, tp.effective(cast.actor)
	sk.Multiplier = multiplier
	if profile.MaxMarks > 0 {
		marks := tp.statusManager.removeWhere(target.ID, 0, func(e *StatusEffect) bool { return e.Buff != nil && e.Buff.Mark })
		for _, mark := range marks {
			sk.Multiplier *= float64(1 + min(mark.StackCount, profile.MaxMarks))
		}
	}
	attack := float64(max(actor.Attack, actor.MagicAttack))
	if profile.Fixed {
		sk.FixedDamage = true
		sk.TrueDamage = int(math.Round(attack * sk.Multiplier))
	}
	bonus := profile.BonusChance <= 0 || rand.Float64()*100 < profile.BonusChance
	if bonus {
		percent := profile.TargetMaxHPPct*float64(target.MaxHP)/100 + profile.TargetCurHPPct*float64(target.CurrentHP)/100
		percent = max(percent, float64(profile.TargetMinDamage))
		if target.BossFlag > 0 {
			percent = min(percent, attack*bossPercentHPAttackCap)
		}
		percent += attack*profile.BonusAttackMult + profile.SelfMaxHPPct*float64(actor.MaxHP)/100 + profile.TargetDefensePct*float64(target.Defense)/100
		sk.TrueDamage += int(percent)
	}
	if target.BossFlag <= 0 && (profile.ExecuteWounded && target.CurrentHP < target.MaxHP || profile.ExecuteChance > 0 && rand.Float64()*100 < profile.ExecuteChance) {
		sk.FixedDamage = true
		sk.TrueDamage = target.CurrentHP
	}
	return &sk
}

func (tp *TurnProcessor) petHitEffects(cast *petSkillCast, target *Participant) map[string]interface{} {
	state := map[string]interface{}{}
	profile := cast.profile
	if profile.DrainMPPct > 0 && target.CurrentMP > 0 {
		taken := int(float64(target.CurrentMP) * profile.DrainMPPct / 100)
		target.CurrentMP -= taken
		cast.actor.CurrentMP = min(cast.actor.CurrentMP+taken, cast.actor.MaxMP)
		state["hMp"] = target.CurrentMP
	}
	tp.dispel(cast, target, false, profile.DispelChance, state)
	if !profile.BuffOnCaster {
		tp.addPetBuffs(cast, target, state)
	}
	return state
}

func (tp *TurnProcessor) dispel(cast *petSkillCast, target *Participant, harmful bool, chance float64, state map[string]interface{}) {
	if chance <= 0 || rand.Float64()*100 >= chance {
		return
	}
	limit := 1
	if cast.profile.Class == PetSkillCleanse || cast.profile.DispelAll {
		limit = 0
	}
	removed := tp.statusManager.removeWhere(target.ID, limit, func(e *StatusEffect) bool { return e.harmful() == harmful })
	for key, value := range buffRemovalState(removed) {
		state[key] = value
	}
	if cast.profile.Class == PetSkillCleanse && cast.profile.SelfHealMaxPct > 0 {
		share := cast.profile.SelfHealMaxPct * float64(len(removed)) / 100
		cast.swallowed += share
	}
}

func (tp *TurnProcessor) petSupport(cast *petSkillCast, target *Participant) map[string]interface{} {
	state, profile, actor := map[string]interface{}{}, cast.profile, cast.actor
	if profile.Class == PetSkillRevive {
		target.IsAlive = true
		target.CurrentHP = max(int(float64(target.MaxHP)*max(profile.HealTargetMaxPct, 1)/100), 1)
		tp.statusManager.ClearEffects(target.ID)
		state["reborn"] = target.CurrentHP
		return state
	}
	ally := target.Side == actor.Side
	if ally {
		tp.dispel(cast, target, true, profile.CleanseChance, state)
	} else {
		tp.dispel(cast, target, false, max(profile.CleanseChance, profile.DispelChance), state)
	}
	if profile.Class == PetSkillHeal {
		amount := int(profile.HealTargetMaxPct*float64(target.MaxHP)/100 + profile.HealCasterMPPct*float64(actor.MaxMP)/100 + profile.HealFlat)
		if amount == 0 && profile.RestoreMPPct == 0 && profile.RestoreMPFlat == 0 {
			sk := *cast.info.Template
			sk.SkillType, sk.Multiplier = skill.SkillTypeHeal, profile.Multiplier
			amount = CalculateHealing(tp.effective(actor), &sk)
		}
		if tp.heal(target, amount) > 0 {
			state["rHp"] = target.CurrentHP
		}
	}
	if profile.RestoreMPPct+profile.RestoreMPFlat > 0 && target.CurrentMP < target.MaxMP {
		target.CurrentMP = min(target.CurrentMP+int(profile.RestoreMPPct*float64(target.MaxMP)/100+profile.RestoreMPFlat), target.MaxMP)
		state["rMp"] = target.CurrentMP
	}
	tp.addPetBuffs(cast, target, state)
	return state
}

func (tp *TurnProcessor) addPetBuffs(cast *petSkillCast, target *Participant, state map[string]interface{}) {
	profile := cast.profile
	buffs := profile.Buffs
	if len(buffs) == 0 || !target.IsAlive || profile.NoBoss && target.BossFlag > 0 {
		return
	}
	if profile.PickOneBuff {
		buffs = []*BuffSpec{buffs[rand.Intn(len(buffs))]}
	}
	for _, spec := range buffs {
		if !tp.landsOn(cast.actor, target, profile.BuffRate, spec.Harmful) {
			continue
		}
		tp.addShownEffect(target.ID, newBuffEffect(spec, profile.BuffRounds, cast.actor), state)
	}
}

func (tp *TurnProcessor) reviveTargets(actor *Participant, info *SkillInfo) []*Participant {
	resolver := NewTargetResolver(tp.battle)
	fallen := resolver.ResolveTargets(actor, "", TargetDeadTeam, AreaNone, 1)
	if owner := tp.battle.GetParticipant(strconv.FormatInt(actor.OwnerID, 10)); owner != nil && !owner.IsAlive {
		return []*Participant{owner}
	}
	if info.Pet.Target == TargetSelfPlayer || len(fallen) == 0 {
		return nil
	}
	return fallen[:1]
}
