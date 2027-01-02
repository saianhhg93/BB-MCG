// Buffs that change numbers, tick each turn or react to hits. They live in the same StatusEffectManager as the control
// states. A participant is never modified by a buff: effective() returns a copy with the active buffs applied, so an
// expired buff leaves nothing behind.
//
// A buff that changes numbers still counts on its last turn: it ends at the start of the turn after its round count.
package combat

import "math"

const (
	propMaxHP          = 1
	propAttack         = 4
	propMagicAttack    = 5
	propDefense        = 6
	propMagicDefense   = 7
	propHit            = 8
	propDodge          = 9
	propCounter        = 10
	propSpeed          = 11
	propCombo          = 12
	propCritical       = 13
	propPenetration    = 14
	propReducePhysical = 15
	propReduceMagic    = 16
	propDefenseUp      = 31
	propDebuffAccuracy = 32
	propReborn         = 34
	propCutPhysical    = 41
	propCutMagic       = 42
	propResistDebuff   = 58
	propMagicDefenseUp = 61

	immuneReducePct = 100
)

func (e *StatusEffect) sameKind(other *StatusEffect) bool {
	if e.Buff != nil && other.Buff != nil && (e.Buff.Status == StatusNormal || other.Buff.Status == StatusNormal) {
		return e.Buff.ID == other.Buff.ID
	}
	if e.Type == StatusDefence && other.Type == StatusDefence && e.Buff == nil && other.Buff == nil {
		return e.IconID == other.IconID
	}
	return e.Type == other.Type
}

func (e *StatusEffect) endsAfterTick() bool {
	e.Duration--
	if e.Buff != nil && e.Type == StatusNormal {
		return e.Duration < 0
	}
	return e.Duration <= 0
}

func newBuffEffect(spec *BuffSpec, rounds int, caster *Participant) *StatusEffect {
	effect := NewStatusEffect(spec.Status, max(rounds, 1), 0, caster.ID)
	effect.Buff = spec
	effect.TickEffID = spec.TickEffID
	if spec.StackingDamageDealtPct > 0 {
		effect.StackCount = 0
		effect.MaxStacks = max(rounds, 1)
	}
	effect.TickHP = int(spec.TickHP + spec.TickAttackMult*float64(caster.Attack) + spec.TickMagicMult*float64(caster.MagicAttack) + spec.TickSpiritMult*float64(caster.Spirit))
	if spec.TickPoisonCapAttackMult > 0 {
		effect.TickCap = int(spec.TickPoisonCapAttackMult * float64(caster.Attack))
	}
	effect.ShieldHits = spec.ShieldHits
	switch {
	case spec.ReflectPhysicalCap > 0:
		effect.ShieldPower = spec.ReflectPhysicalCap
	case spec.ReflectPhysicalCasterMPMult > 0:
		effect.ShieldPower = int(spec.ReflectPhysicalCasterMPMult * float64(caster.MaxMP))
	case spec.PhysicalHitHealCasterMPPct > 0:
		effect.ShieldPower = int(spec.PhysicalHitHealCasterMPPct * float64(caster.MaxMP) / 100)
	case spec.AbsorbPhysicalCasterMPPct > 0:
		effect.ShieldPower = int(spec.AbsorbPhysicalCasterMPPct * float64(caster.MaxMP) / 100)
	default:
		effect.ShieldPower = int((spec.ShieldMPPct + spec.PoolMPPct) * float64(caster.MaxMP) / 100)
	}
	return effect
}

func (e *StatusEffect) hpTick(p *Participant) int {
	spec := e.Buff
	if spec == nil || (e.Type == StatusNormal && e.Duration <= 0) {
		return 0
	}
	val := e.TickHP + int(spec.TickMaxHPPct*float64(p.MaxHP)/100) + int(spec.TickCurHPPct*float64(p.CurrentHP)/100)
	if val < 0 && e.TickCap > 0 && -val > e.TickCap {
		val = -e.TickCap
	}
	if val > 0 && spec.TickMissingHPBonusPct > 0 && p.MaxHP > 0 {
		missing := float64(max(p.MaxHP-p.CurrentHP, 0)) / float64(p.MaxHP)
		val = int(float64(val) * (1 + spec.TickMissingHPBonusPct*missing/100))
	}
	return val
}

func (e *StatusEffect) mpTick(p *Participant) int {
	spec := e.Buff
	if spec == nil || (e.Type == StatusNormal && e.Duration <= 0) {
		return 0
	}
	return int(spec.TickMP) + int(spec.TickMaxMPPct*float64(p.MaxMP)/100) + int(spec.TickCurMPPct*float64(p.CurrentMP)/100)
}

func (m *StatusEffectManager) buffs(participantID string) []*StatusEffect {
	var active []*StatusEffect
	for _, effect := range m.effects[participantID] {
		if effect.Buff != nil {
			active = append(active, effect)
		}
	}
	return active
}

func (m *StatusEffectManager) removeWhere(participantID string, limit int, match func(*StatusEffect) bool) []*StatusEffect {
	var removed []*StatusEffect
	kept := make([]*StatusEffect, 0, len(m.effects[participantID]))
	for _, effect := range m.effects[participantID] {
		if (limit <= 0 || len(removed) < limit) && match(effect) {
			removed = append(removed, effect)
			continue
		}
		kept = append(kept, effect)
	}
	if len(removed) > 0 {
		m.effects[participantID] = kept
	}
	return removed
}

func (e *StatusEffect) harmful() bool {
	if e.Buff != nil {
		return e.Buff.Harmful
	}
	return e.Type != StatusNormal && e.Type != StatusDefence
}

func (m *StatusEffectManager) propTotal(participantID string, propID int) float64 {
	total := 0.0
	for _, effect := range m.buffs(participantID) {
		for _, prop := range effect.Buff.Props {
			if prop.ID == propID {
				total += prop.Value
			}
		}
	}
	return total
}

func (tp *TurnProcessor) effective(p *Participant) *Participant {
	if p == nil {
		return nil
	}
	active := tp.statusManager.buffs(p.ID)
	if len(active) == 0 {
		return p
	}
	copied := *p
	for _, effect := range active {
		for _, prop := range effect.Buff.Props {
			copied.addBuffProp(p, prop, effect.Buff.Percent)
		}
		copied.addMissingHPAttack(p, effect.Buff)
		if effect.Buff.ResiDefyBonus != 0 {
			copied.ResiDefyPct = max(resolvePctStat(copied.ResiDefyPct, copied.ResiDefy)+effect.Buff.ResiDefyBonus, 0)
			copied.ResiDefy = int(math.Round(copied.ResiDefyPct))
		}
		if effect.Buff.ResiCritBonus != 0 {
			copied.ResiCriticalPct = max(resolvePctStat(copied.ResiCriticalPct, copied.ResiCritical)+effect.Buff.ResiCritBonus, 0)
			copied.ResiCritical = int(math.Round(copied.ResiCriticalPct))
		}
	}
	return &copied
}

func (p *Participant) addBuffProp(base *Participant, prop BuffProp, percent bool) {
	scaled := func(current, from int) int {
		if percent {
			return max(current+int(float64(from)*prop.Value/100), 0)
		}
		return max(current+int(prop.Value), 0)
	}
	share := func(current float64, fallback int) float64 {
		return max(resolvePctStat(current, fallback)+prop.Value, 0)
	}
	switch prop.ID {
	case propMaxHP:
		p.MaxHP = scaled(p.MaxHP, base.MaxHP)
	case propAttack:
		p.Attack = scaled(p.Attack, base.Attack)
	case propMagicAttack:
		p.MagicAttack = scaled(p.MagicAttack, base.MagicAttack)
	case propDefense, propDefenseUp:
		p.Defense = scaled(p.Defense, base.Defense)
	case propMagicDefense, propMagicDefenseUp:
		p.MagicDefense = scaled(p.MagicDefense, base.MagicDefense)
	case propSpeed:
		p.Speed = scaled(p.Speed, base.Speed)
	case propHit:
		p.Hit += int(prop.Value)
	case propDodge:
		p.Dodge = max(p.Dodge+int(prop.Value), 0)
	case propCounter:
		total := max(0, float64(p.Counter)+p.CounterFraction+prop.Value)
		whole := math.Floor(total)
		p.Counter = int(whole)
		p.CounterFraction = total - whole
	case propCombo:
		total := max(0, float64(p.Combo)+p.ComboFraction+prop.Value)
		whole := math.Floor(total)
		p.Combo = int(whole)
		p.ComboFraction = total - whole
	case propCritical:
		p.CriticalPct = share(p.CriticalPct, p.Critical)
		p.Critical = int(math.Round(p.CriticalPct))
	case propPenetration:
		p.PraDefPct = share(p.PraDefPct, p.PraDef)
		p.PraMagDefPct = share(p.PraMagDefPct, p.PraMagDef)
		p.PraDef = int(math.Round(p.PraDefPct))
		p.PraMagDef = int(math.Round(p.PraMagDefPct))
	case propReducePhysical, propCutPhysical:
		p.ReduceHurt1 += int(prop.Value)
	case propReduceMagic, propCutMagic:
		p.ReduceHurt2 += int(prop.Value)
	case propReborn:
		p.RebornPct = max(p.RebornPct+prop.Value, 0)
	}
}

func (tp *TurnProcessor) effectiveSpeed(p *Participant) float64 {
	return float64(tp.effective(p).Speed) * tp.statusManager.GetSpeedModifier(p.ID)
}

func (tp *TurnProcessor) healingBlocked(p *Participant) bool {
	for _, effect := range tp.statusManager.buffs(p.ID) {
		if effect.Buff.NoHeal {
			return true
		}
	}
	return false
}

func (tp *TurnProcessor) heal(p *Participant, amount int) int {
	if amount <= 0 || !p.IsAlive || tp.healingBlocked(p) {
		return 0
	}
	reduce := 0.0
	for _, effect := range tp.statusManager.buffs(p.ID) {
		reduce += effect.Buff.HealReducePct
	}
	if reduce > 0 {
		amount = int(float64(amount) * max(100-reduce, 0) / 100)
	}
	if amount <= 0 {
		return 0
	}
	before := p.CurrentHP
	p.Heal(amount)
	return p.CurrentHP - before
}

func (tp *TurnProcessor) spCostReducePct(p *Participant) float64 {
	if p == nil {
		return 0
	}
	total := 0.0
	for _, effect := range tp.statusManager.buffs(p.ID) {
		total += effect.Buff.SPCostReducePct
	}
	return min(max(total, 0), 100)
}

func (tp *TurnProcessor) hasDamageImmune(participantID string) bool {
	for _, effect := range tp.statusManager.buffs(participantID) {
		if effect.Buff.DamageImmune {
			return true
		}
	}
	return false
}

func (tp *TurnProcessor) landsOn(caster, target *Participant, ratePct float64, harmful bool) bool {
	return tp.debuffLandsOn(caster, target, ratePct, harmful)
}

func (tp *TurnProcessor) tauntedCommand(actor *Participant, cmd *BattleCommand) *BattleCommand {
	for _, effect := range tp.statusManager.buffs(actor.ID) {
		if effect.Buff.Taunt {
			if effect.Buff.TauntNPCOnly && !actor.IsNPC {
				continue
			}
			source := tp.battle.GetParticipant(effect.SourceID)
			if source != nil && source.IsAlive && source.Side != actor.Side {
				return &BattleCommand{ActorID: actor.ID, TargetID: source.ID, ActionType: ClientActionAttack}
			}
		}
	}
	return cmd
}

func (e *StatusEffect) refresh(newer *StatusEffect) {
	if newer.Buff == nil {
		if e.Buff == nil && newer.IconID > 0 {
			e.IconID = newer.IconID
		}
		return
	}
	e.Buff, e.SourceID, e.TickHP = newer.Buff, newer.SourceID, newer.TickHP
	e.TickCap, e.GuardTargetID, e.MaxStacks = newer.TickCap, newer.GuardTargetID, newer.MaxStacks
	e.ShieldHits, e.ShieldPower = newer.ShieldHits, newer.ShieldPower
}
