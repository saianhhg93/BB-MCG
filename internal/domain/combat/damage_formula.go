// Pure, RNG-free unified combat damage core (FIX_124 K1-K5).
// Shared by CalculateDamageWithAccuracy and ResolveHits so both paths produce identical core damage.
package combat

const (
	MaxReduceHurtPercent = 0.98
	MaxReduceHurtPenalty = 0.75
	MaxFinalCutPercent   = 0.75
	MaxSublimeElemReduce = 0.75
	MinBaseDamageRatio   = 0.20
)

type CoreDamageInput struct {
	Attack          float64
	Defense         float64
	SkillMultiplier float64
	SkillBaseDamage float64
	ReduceHurtPct   float64
	CritDmgBonusPct float64
	EnhHurtPct      float64
	FinalCutPct     float64
	IsPenetrate     bool
	IsCritical      bool
}

func EffectivePenetrationChance(penPct, resistPenPct float64) float64 {
	return clampFloat((penPct-resistPenPct)/100.0, 0, MaxEffectivePenetration)
}

func EffectiveCritChance(critPct, resistCritPct float64) float64 {
	return clampFloat((critPct-resistCritPct)/100.0, 0, MaxCritChance)
}

func ComputeCoreDamage(in CoreDamageInput) float64 {
	atk := max(0.0, in.Attack)
	base := atk
	if !in.IsPenetrate {
		base = max(atk-in.Defense, atk*MinBaseDamageRatio)
	}

	mult := in.SkillMultiplier
	if mult <= 0 {
		mult = 1.0
	}
	damage := base*mult + in.SkillBaseDamage

	if !in.IsPenetrate {
		redPct := clampFloat(in.ReduceHurtPct/100.0, -MaxReduceHurtPenalty, MaxReduceHurtPercent)
		damage *= 1.0 - redPct
	}

	if in.IsCritical {
		bonus := max(0.0, in.CritDmgBonusPct)
		damage *= (float64(BaseCriticalDamage) + bonus) / 100.0
	}

	damage *= 1.0 + in.EnhHurtPct/100.0
	finalCut := clampFloat(in.FinalCutPct/100.0, 0, MaxFinalCutPercent)
	damage *= 1.0 - finalCut

	if damage < 0 {
		return 0
	}
	return damage
}
