// Per-mille damage pipeline.
// Active in tests unconditionally; in production gated by UsePermilleV2().
package combat

import (
	"math"
	"math/rand"
	"os"

	"mcgame-server/internal/domain/skill"
	"mcgame-server/internal/domain/stats"
)

var usePermilleV2 = os.Getenv("COMBAT_PERMILLE_V2") == "1"

func UsePermilleV2() bool { return usePermilleV2 }

const (
	maxComboHits = 11
)

type HitFlags struct {
	Counter bool
	Stun    bool
	Confuse bool
}

type HitResult struct {
	Damage      int64
	IsCrit      bool
	IsMiss      bool
	IsDeathSave bool
	IsDefBypass bool
	Flags       HitFlags
}

func ResolveHits(atk, def *Participant, sk *SkillInfo, rng *rand.Rand) []HitResult {
	aStats := effectiveStatsFor(atk)
	dStats := effectiveStatsFor(def)
	return resolveHitsWithStats(atk, def, &aStats, &dStats, sk, rng)
}

func effectiveStatsFor(p *Participant) stats.EffectiveStats {
	if p.EffStats.Get(stats.PropHP) > 0 {
		return p.EffStats
	}
	return shimEffStats(p)
}

func resolveHitsWithStats(atk *Participant, def *Participant, aStats, dStats *stats.EffectiveStats, sk *SkillInfo, rng *rand.Rand) []HitResult {
	isMagic := sk != nil && sk.Template.SkillType == skill.SkillTypeMagic
	isBasicPhys := sk == nil

	hitCount := computeHitCount(aStats, sk, isBasicPhys, rng)

	results := make([]HitResult, 0, hitCount)
	for range hitCount {
		r := resolveOneHit(atk, def, aStats, dStats, sk, isBasicPhys, isMagic, rng)
		results = append(results, r)
		if r.IsDeathSave {
			break
		}
	}
	return results
}

func computeHitCount(aStats *stats.EffectiveStats, sk *SkillInfo, isBasicPhys bool, rng *rand.Rand) int {
	if isBasicPhys {
		combo := aStats.Get(stats.PropCombo)
		if combo >= stats.PerMille {
			return maxComboHits
		}
		count := 1
		for range maxComboHits - 1 {
			if stats.RollPerMille(rng, combo) {
				count++
			} else {
				break
			}
		}
		return count
	}
	if sk != nil && sk.Template.AttackCount > 1 {
		return sk.Template.AttackCount
	}
	return 1
}

func resolveOneHit(atk, def *Participant, aStats, dStats *stats.EffectiveStats, sk *SkillInfo, isBasicPhys, isMagic bool, rng *rand.Rand) HitResult {
	r := HitResult{}

	dodgeChancePM := stats.ClampPM(dStats.Get(stats.PropDodge) - aStats.Get(stats.PropAccuracy))
	if stats.RollPerMille(rng, dodgeChancePM) {
		r.IsMiss = true
		return r
	}

	var baseAtk, baseDef int64
	var finalDmgUp, finalDmgDown, dmgCut stats.PropID
	if isMagic {
		baseAtk = aStats.Get(stats.PropMagAtk)
		baseDef = dStats.Get(stats.PropMagDef)
		finalDmgUp = stats.PropFinalMagDmgUp
		finalDmgDown = stats.PropFinalMagDmgDown
		dmgCut = stats.PropMagDmgCut
	} else {
		baseAtk = aStats.Get(stats.PropPhysAtk)
		baseDef = dStats.Get(stats.PropPhysDef)
		finalDmgUp = stats.PropFinalPhysDmgUp
		finalDmgDown = stats.PropFinalPhysDmgDown
		dmgCut = stats.PropPhysDmgCut
	}

	var defPropPen stats.PropID
	if isMagic {
		defPropPen = stats.PropMagDefy
	} else {
		defPropPen = stats.PropDefy
	}

	skillMul := 1.0
	skillBase := 0.0
	var skTpl *skill.SkillTemplate
	if sk != nil && sk.Template != nil {
		skTpl = sk.Template
		if skTpl.Multiplier > 0 {
			skillMul = skTpl.Multiplier
		}
		skillBase = float64(skTpl.BaseDamage)
	}

	penChance := EffectivePenetrationChance(float64(aStats.Get(defPropPen))/10.0, float64(dStats.Get(stats.PropResistDefy))/10.0)
	bypassDef := rng.Float64() < penChance
	r.IsDefBypass = bypassDef

	critChance := EffectiveCritChance(float64(aStats.Get(stats.PropCritRate))/10.0, float64(dStats.Get(stats.PropResistCrit))/10.0)
	isCrit := rng.Float64() < critChance
	r.IsCrit = isCrit

	enhPct := 0.0
	if rawUp := aStats.Get(finalDmgUp); rawUp > 0 {
		enhPct = float64(rawUp-stats.PerMille) / 10.0
	}

	coreDmg := ComputeCoreDamage(CoreDamageInput{
		Attack:          float64(baseAtk),
		Defense:         float64(baseDef),
		SkillMultiplier: skillMul,
		SkillBaseDamage: skillBase,
		ReduceHurtPct:   float64(dStats.Get(dmgCut)) / 10.0,
		CritDmgBonusPct: float64(aStats.Get(stats.PropCritDmgBonus)) / 10.0,
		EnhHurtPct:      enhPct,
		FinalCutPct:     float64(dStats.Get(finalDmgDown)) / 10.0,
		IsPenetrate:     bypassDef,
		IsCritical:      isCrit,
	})
	elemMod := ComputeCombatElementMultiplier(atk, def, skTpl)
	dmg := int64(math.Round(coreDmg * elemMod))
	if dmg < 1 {
		dmg = 1
	}

	if dmg >= int64(def.CurrentHP) && !def.DeathImmuneUsed {
		saveChance := stats.ClampPM(dStats.Get(stats.PropDeathImmune) - aStats.Get(stats.PropBreakDeathImmune))
		if stats.RollPerMille(rng, saveChance) {
			def.DeathImmuneUsed = true
			r.IsDeathSave = true
			r.Damage = 0
			return r
		}
	}

	r.Damage = dmg

	if isBasicPhys {
		ctrChance := stats.ClampPM(dStats.Get(stats.PropCounter))
		r.Flags.Counter = stats.RollPerMille(rng, ctrChance)
	}

	stunChance := stats.ClampPM(aStats.Get(stats.PropStunAcc) - dStats.Get(stats.PropResistStun))
	r.Flags.Stun = stats.RollPerMille(rng, stunChance)

	confuseChance := stats.ClampPM(aStats.Get(stats.PropConfuseAcc) - dStats.Get(stats.PropResistConfuse))
	r.Flags.Confuse = stats.RollPerMille(rng, confuseChance)

	return r
}

func shimEffStats(p *Participant) stats.EffectiveStats {
	es := stats.NewEffectiveStats()

	es.Set(stats.PropHP, int64(p.MaxHP))
	es.Set(stats.PropMP, int64(p.MaxMP))
	es.Set(stats.PropPhysAtk, int64(p.Attack))
	es.Set(stats.PropMagAtk, int64(p.MagicAttack))
	es.Set(stats.PropPhysDef, int64(p.Defense))
	es.Set(stats.PropMagDef, int64(p.MagicDefense))
	es.Set(stats.PropAccuracy, int64(p.Hit))
	es.Set(stats.PropDodge, int64(p.Dodge))
	es.Set(stats.PropSpeed, int64(p.Speed))

	es.Set(stats.PropCritRate, int64(math.Round(resolvePctStat(p.CriticalPct, p.Critical)*10)))
	critBonus := max(0.0, float64(criticalDamageBonus(p.CriticalDmg))+p.CriticalDmgFraction)
	es.Set(stats.PropCritDmgBonus, int64(math.Round(critBonus*10)))

	es.Set(stats.PropCounter, int64(p.Counter)*10)
	es.Set(stats.PropCombo, int64(p.Combo)*10)

	es.Set(stats.PropDefy, int64(math.Round(resolvePctStat(p.PraDefPct, p.PraDef)*10)))
	es.Set(stats.PropMagDefy, int64(math.Round(resolvePctStat(p.PraMagDefPct, p.PraMagDef)*10)))
	es.Set(stats.PropResistDefy, int64(math.Round(resolvePctStat(p.ResiDefyPct, p.ResiDefy)*10)))
	es.Set(stats.PropResistCrit, int64(math.Round(resolvePctStat(p.ResiCriticalPct, p.ResiCritical)*10)))

	es.Set(stats.PropFinalPhysDmgUp, stats.PerMille+int64(math.Round(resolvePctStat(p.EnhPhyHurtPct, p.EnhPhyHurt)*10)))
	es.Set(stats.PropFinalMagDmgUp, stats.PerMille+int64(math.Round(resolvePctStat(p.EnhMagicHurtPct, p.EnhMagicHurt)*10)))
	es.Set(stats.PropFinalPhysDmgDown, stats.FromPercent(p.FinalCutPhyPct))
	es.Set(stats.PropFinalMagDmgDown, stats.FromPercent(p.FinalCutMagPct))

	es.Set(stats.PropPhysDmgCut, int64(math.Round((float64(p.ReduceHurt1)+p.Reduce1Fraction)*10)))
	es.Set(stats.PropMagDmgCut, int64(math.Round((float64(p.ReduceHurt2)+p.Reduce2Fraction)*10)))
	es.Set(stats.PropDeathImmune, stats.FromPercent(p.RebornPct))
	es.Set(stats.PropBreakDeathImmune, stats.FromPercent(p.BreakRebornPct))

	return es
}
