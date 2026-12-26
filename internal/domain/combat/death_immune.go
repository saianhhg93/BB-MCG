// Miễn Tử (prop 34): a hit that would kill its bearer is taken for 0 damage instead, at most once per battle.
// The chance is the bearer's rate, buffs included, minus the attacker's Phá Kích (prop 72). Both clients show it through
// the "reborn" battle state, which prints "Miễn Tử" and sets the health bar; it must not share an action with "hHp"
// because the clients read the keys of one state in no fixed order.
package combat

func (tp *TurnProcessor) savedFromDeath(target, attacker *Participant, damage int) bool {
	if target == nil || !target.IsAlive || target.DeathImmuneUsed || damage < target.CurrentHP {
		return false
	}
	chance := tp.effective(target).RebornPct
	if attacker != nil {
		chance -= tp.effective(attacker).BreakRebornPct
	}
	if chance <= 0 || tp.roll100() >= chance {
		return false
	}
	target.DeathImmuneUsed = true
	return true
}

func deathSaveState(target *Participant) map[string]interface{} {
	return map[string]interface{}{"reborn": target.CurrentHP}
}

func (tp *TurnProcessor) afterHitIdle(target *Participant, saved bool) *BattleAction {
	idle := selfAction(tp.battle.CurrentRound, target, ActionTypeIdle)
	if saved {
		idle.SourceState = deathSaveState(target)
	}
	return idle
}
