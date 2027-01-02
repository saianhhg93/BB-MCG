// Character → EffectiveStats projection for the per-mille combat pipeline.
package character

import (
	"math"

	"mcgame-server/internal/domain/stats"
)

func (c *Character) Effective() stats.EffectiveStats {
	es := stats.NewEffectiveStats()

	es.Set(stats.PropHP, int64(c.MaxHP))
	es.Set(stats.PropMP, int64(c.MaxMP))
	es.Set(stats.PropPhysAtk, int64(c.Attack))
	es.Set(stats.PropMagAtk, int64(c.MagicAttack))
	es.Set(stats.PropPhysDef, int64(c.Defense))
	es.Set(stats.PropMagDef, int64(c.MagicDefense))
	es.Set(stats.PropAccuracy, int64(math.Round(c.ExactHit())))
	es.Set(stats.PropDodge, int64(math.Round(c.ExactDodge())))
	es.Set(stats.PropSpeed, int64(c.Speed))

	crit := c.FinalCritical
	if crit == 0 {
		crit = float64(c.Critical)
	}
	es.Set(stats.PropCritRate, int64(math.Round(crit*10)))
	critBonus := c.FinalCriticalDamage
	if critBonus == 0 && c.CriticalDmg > BaseCriticalDamagePercent {
		critBonus = float64(c.CriticalDmg - BaseCriticalDamagePercent)
	}
	es.Set(stats.PropCritDmgBonus, int64(math.Round(max(0, critBonus)*10)))

	es.Set(stats.PropCounter, int64(math.Round(c.FinalCounter*10)))
	es.Set(stats.PropCombo, int64(math.Round(c.FinalCombo*10)))

	es.Set(stats.PropDefy, int64(math.Round(c.FinalDefy*10)))
	es.Set(stats.PropMagDefy, int64(math.Round(c.FinalDefy*10)))
	es.Set(stats.PropResistDefy, int64(math.Round(c.FinalResiDefy*10)))
	es.Set(stats.PropResistCrit, int64(math.Round(c.FinalResiCritical*10)))

	es.Set(stats.PropFinalPhysDmgUp, stats.PerMille+int64(math.Round(c.FinalEnhPhyHurt*10)))
	es.Set(stats.PropFinalMagDmgUp, stats.PerMille+int64(math.Round(c.FinalEnhMagicHurt*10)))
	es.Set(stats.PropFinalPhysDmgDown, int64(math.Round(c.FinalPraDef*10)))
	es.Set(stats.PropFinalMagDmgDown, int64(math.Round(c.FinalPraMagDef*10)))

	es.Set(stats.PropPhysDmgCut, int64(math.Round(c.FinalReduceHurt1*10)))
	es.Set(stats.PropMagDmgCut, int64(math.Round(c.FinalReduceHurt2*10)))

	es.Set(stats.PropDeathImmune, stats.FromPercent(c.FinalRebornRate))
	es.Set(stats.PropBreakDeathImmune, int64(math.Round(c.FinalBreakReborn*10)))

	es.Set(stats.PropDebuffHit, int64(math.Round(c.FinalDebuffSuccRate*10)))
	es.Set(stats.PropResistDebuff, int64(math.Round(c.FinalDebuffResiRate*10)))
	es.Set(stats.PropStunAcc, int64(math.Round(c.FinalDizzy*10)))
	es.Set(stats.PropConfuseAcc, int64(math.Round(c.FinalConfusion*10)))
	es.Set(stats.PropResistStun, int64(math.Round(c.FinalResiDizzy*10)))
	es.Set(stats.PropResistConfuse, int64(math.Round(c.FinalResiConfusion*10)))

	return es
}

func (c *Character) ExactHit() float64 {
	return max(c.FinalHit, float64(c.Hit))
}

func (c *Character) ExactDodge() float64 {
	return max(c.FinalDodge, float64(c.Dodge))
}
