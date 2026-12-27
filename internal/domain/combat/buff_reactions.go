// What active buffs and the block chance of worn artifacts (Chiến Phách, Ảo Linh) do when their bearer is hit: shields, immunity, damage sharing and reflection.
// The numbers change at once; the actions that show them are queued and played after the attacker's own actions, because
// both clients play one attack as an unbroken group.
package combat

import (
	"math/rand"

	"mcgame-server/internal/domain/skill"
)

const maxSharedTargets = 3

var shareStateKeys = [maxSharedTargets]string{"hSh", "hSh2", "hSh3"}

func (tp *TurnProcessor) queueReaction(actions ...*BattleAction) {
	tp.reactions = append(tp.reactions, actions...)
}

func (tp *TurnProcessor) takeReactions() []*BattleAction {
	queued := tp.reactions
	tp.reactions = nil
	return queued
}

func (tp *TurnProcessor) stateAction(p *Participant, state map[string]interface{}) *BattleAction {
	action := selfAction(tp.battle.CurrentRound, p, ActionTypeIdle)
	action.SourceState = state
	return action
}

func (tp *TurnProcessor) buffedDamage(attacker, target *Participant, sk *skill.SkillTemplate, damage int) int {
	if damage <= 0 {
		return damage
	}
	if attacker != nil {
		dealtPct := 0.0
		for _, effect := range tp.statusManager.buffs(attacker.ID) {
			dealtPct += effect.Buff.DamageDealtPct
			if effect.Buff.StackingDamageDealtPct > 0 && effect.StackCount > 0 {
				dealtPct += effect.Buff.StackingDamageDealtPct * float64(effect.StackCount)
			}
		}
		if dealtPct != 0 {
			damage = max(int(float64(damage)*max(100+dealtPct, 0)/100), 1)
		}
	}
	if target.blocks(sk != nil && sk.SkillType == skill.SkillTypeMagic) {
		return 0
	}
	if target.ReflectPct > 0 {
		tp.reflectDamage(attacker, target, damage*target.ReflectPct/100)
	}
	active := tp.statusManager.buffs(target.ID)
	if len(active) == 0 {
		return damage
	}
	for _, effect := range active {
		if effect.Buff.DamageImmune {
			return 0
		}
	}
	takenPct := 0.0
	for _, effect := range active {
		takenPct += effect.Buff.DamageTakenPct
	}
	if takenPct != 0 {
		damage = max(int(float64(damage)*max(100+takenPct, 0)/100), 1)
	}
	magic := sk != nil && sk.SkillType == skill.SkillTypeMagic
	reduceProp, reflected := propReducePhysical, 0
	if magic {
		reduceProp = propReduceMagic
	}
	original := damage
	if tp.statusManager.propTotal(target.ID, reduceProp) >= immuneReducePct {
		damage = 1
	}
	if raise := tp.statusManager.propTotal(target.ID, propMaxHP); raise > 0 {
		damage = int(float64(damage) * 100 / (100 + raise))
	}
	for _, effect := range active {
		spec := effect.Buff
		if (magic && spec.AbsorbMagic) || (!magic && spec.AbsorbPhysical) {
			damage = 0
		}
		if effect.Type == StatusSleep && damage > 0 {
			tp.endBuff(target, effect)
		}
		if spec.CutPct > 0 {
			damage = int(float64(damage) * max(100-spec.CutPct, 0) / 100)
		}
		if spec.ShieldHits > 0 && effect.ShieldHits > 0 && damage > 0 {
			damage = max(damage-effect.ShieldPower, 0)
			effect.ShieldHits--
			if effect.ShieldHits == 0 {
				tp.endBuff(target, effect)
			}
		}
		if spec.PoolMPPct > 0 && spec.PoolMagic == magic && damage > 0 {
			damage = tp.drainPool(target, effect, damage)
		}
		if spec.SharePct > 0 && damage > 1 {
			damage -= tp.shareDamage(target, effect, int(float64(damage)*spec.SharePct/100))
		}
		if !magic && spec.AbsorbPhysicalCasterMPPct > 0 && effect.ShieldPower > 0 && damage > 0 {
			absorbed := min(damage, effect.ShieldPower)
			damage -= absorbed
			if healed := tp.heal(target, absorbed); healed > 0 {
				tp.queueReaction(tp.stateAction(target, map[string]interface{}{"rHp": target.CurrentHP}))
			}
		}
		if !magic && spec.PhysicalHitHealCasterMPPct > 0 && effect.ShieldHits > 0 && original > 0 {
			if healed := tp.heal(target, effect.ShieldPower); healed > 0 {
				tp.queueReaction(tp.stateAction(target, map[string]interface{}{"rHp": target.CurrentHP}))
			}
			effect.ShieldHits--
			if effect.ShieldHits == 0 {
				tp.endBuff(target, effect)
			}
		}
		if magic && spec.MagicHealMPPct > 0 {
			if healed := tp.heal(target, int(spec.MagicHealMPPct*float64(target.MaxMP)/100)); healed > 0 {
				tp.queueReaction(tp.stateAction(target, map[string]interface{}{"rHp": target.CurrentHP}))
			}
		}
		if !magic && (spec.ReflectPhysicalCap > 0 || spec.ReflectPhysicalCasterMPMult > 0) && effect.ShieldPower > 0 {
			reflected += min(original, effect.ShieldPower)
		}
		reflect := spec.ReflectPhysical
		if magic {
			reflect = spec.ReflectMagic
		}
		reflected += int(float64(original) * reflect / 100)
	}
	tp.reflectDamage(attacker, target, reflected)
	return damage
}

func (p *Participant) blocks(magic bool) bool {
	chance := p.BlockPhysicalPct
	if magic {
		chance = p.BlockMagicPct
	}
	return chance > 0 && rand.Float64()*100 < chance
}

func (tp *TurnProcessor) reflectDamage(attacker, target *Participant, amount int) {
	if amount <= 0 || attacker == nil || !attacker.IsAlive || attacker.Side == target.Side {
		return
	}
	if tp.savedFromDeath(attacker, target, amount) {
		tp.queueReaction(tp.stateAction(attacker, deathSaveState(attacker)))
		return
	}
	shown := attacker.CurrentHP - amount
	attacker.TakeDamage(amount)
	hurt := selfAction(tp.battle.CurrentRound, attacker, ActionTypeHurt)
	hurt.Damage = amount
	hurt.Effects = []string{"dot"}
	hurt.SourceState = map[string]interface{}{"hHp": shown}
	tp.queueReaction(hurt, tp.afterHurt(attacker))
	if !attacker.IsAlive {
		tp.triggerDeathBomb(attacker, target)
	}
}

func (tp *TurnProcessor) afterHurt(p *Participant) *BattleAction {
	if p.IsAlive {
		return selfAction(tp.battle.CurrentRound, p, ActionTypeIdle)
	}
	die := selfAction(tp.battle.CurrentRound, p, ActionTypeDie)
	die.IsNPC = p.IsNPC
	return die
}

func (tp *TurnProcessor) shareDamage(target *Participant, link *StatusEffect, amount int) int {
	linked := make([]*Participant, 0, maxSharedTargets)
	for _, ally := range tp.battle.GetAliveParticipants(target.Side) {
		if ally.ID == target.ID || ally.CurrentHP <= 1 || len(linked) >= maxSharedTargets {
			continue
		}
		if link.Buff.ShareOwnerPetOnly {
			ownerToPet := target.EntityType == ParticipantTypeCharacter && ally.EntityType == ParticipantTypePet && ally.OwnerID == target.EntityID
			petToOwner := target.EntityType == ParticipantTypePet && ally.EntityType == ParticipantTypeCharacter && ally.EntityID == target.OwnerID
			if !ownerToPet && !petToOwner {
				continue
			}
		} else if !tp.hasBuff(ally, link.Buff.ID) {
			continue
		}
		linked = append(linked, ally)
	}
	if len(linked) == 0 || amount < len(linked) {
		return 0
	}
	part, taken := amount/len(linked), 0
	state := map[string]interface{}{}
	for i, ally := range linked {
		loss := min(part, ally.CurrentHP-1)
		ally.TakeDamage(loss)
		taken += loss
		state[shareStateKeys[i]] = map[string]interface{}{"sid": ally.Position, "hp": ally.CurrentHP}
	}
	tp.queueReaction(tp.stateAction(target, state))
	return taken
}

func (tp *TurnProcessor) hasBuff(p *Participant, buffID int) bool {
	for _, effect := range tp.statusManager.buffs(p.ID) {
		if effect.Buff.ID == buffID {
			return true
		}
	}
	return false
}

func (tp *TurnProcessor) endBuff(p *Participant, effect *StatusEffect) {
	removed := tp.statusManager.removeWhere(p.ID, 1, func(e *StatusEffect) bool { return e == effect })
	if state := buffRemovalState(removed); state != nil {
		tp.queueReaction(tp.stateAction(p, state))
	}
}

func buffRemovalState(removed []*StatusEffect) map[string]interface{} {
	ids := make([]interface{}, 0, len(removed))
	for _, effect := range removed {
		if icon := effect.icon(); icon > 0 {
			ids = append(ids, icon)
		}
	}
	switch len(ids) {
	case 0:
		return nil
	case 1:
		return map[string]interface{}{"buffDel": ids[0]}
	default:
		return map[string]interface{}{"buffDel": ids}
	}
}

func (tp *TurnProcessor) resolveGuardTarget(target *Participant, sk *skill.SkillTemplate) *Participant {
	if target == nil || (sk != nil && sk.SkillType != skill.SkillTypePhysical) {
		return target
	}
	for _, ally := range tp.battle.GetAliveParticipants(target.Side) {
		if ally.ID == target.ID {
			continue
		}
		for _, effect := range tp.statusManager.buffs(ally.ID) {
			if effect.Buff.GuardAlly && effect.GuardTargetID == target.ID {
				return ally
			}
		}
	}
	return target
}

func (tp *TurnProcessor) triggerDeathBomb(dead, killer *Participant) {
	if dead == nil || dead.IsAlive || dead.DeathBombUsed {
		return
	}
	pct := 0.0
	for _, effect := range tp.statusManager.buffs(dead.ID) {
		if effect.Buff.DeathBombMaxHPPct > pct {
			pct = effect.Buff.DeathBombMaxHPPct
		}
	}
	if pct <= 0 {
		return
	}
	dead.DeathBombUsed = true
	victim := killer
	if victim == nil || !victim.IsAlive || victim.Side == dead.Side {
		victim = SelectRandomTarget(tp.battle, getOppositeSide(dead.Side))
	}
	if victim == nil || !victim.IsAlive {
		return
	}
	dmg := int(float64(dead.MaxHP) * pct / 100)
	if dmg > 0 {
		tp.reflectDamage(victim, dead, dmg)
	}
}

func (tp *TurnProcessor) counterStunChance(p *Participant) float64 {
	if p == nil {
		return 0
	}
	best := 0.0
	for _, effect := range tp.statusManager.buffs(p.ID) {
		if effect.Buff.CounterStunChance > best {
			best = effect.Buff.CounterStunChance
		}
	}
	return best
}
