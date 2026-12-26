// Shared debuff landing check: the rate of the skill, plus the caster's Debuff Chính Xác (prop 32) and minus the target's
// Kháng Debuff (prop 58), each from the character or pet sheet and from active buffs (FIX_63 E, FIX_69).
package combat

func (tp *TurnProcessor) debuffLandsOn(caster, target *Participant, ratePct float64, harmful bool) bool {
	if harmful && target != nil {
		if caster != nil {
			ratePct += tp.statusManager.propTotal(caster.ID, propDebuffAccuracy) + caster.DebuffAccuracyPct
		}
		ratePct -= tp.statusManager.propTotal(target.ID, propResistDebuff) + target.DebuffResistPct
	}
	return tp.roll100() < ratePct
}
