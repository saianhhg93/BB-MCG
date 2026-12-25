// Shared debuff landing check combining active buff resistance and participant DebuffResistPct (FIX_63 E).
package combat

func (tp *TurnProcessor) debuffLandsOn(target *Participant, ratePct float64, harmful bool) bool {
	if harmful && target != nil {
		ratePct -= tp.statusManager.propTotal(target.ID, propResistDebuff) + target.DebuffResistPct
	}
	return tp.roll100() < ratePct
}
