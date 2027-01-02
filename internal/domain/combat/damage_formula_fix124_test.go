// FIX_124 tests for the unified attack-minus-defense combat damage formula.
// Covers K1-K5 rules, additive crit, 98% damage reduction cap, penetration bypass, negative buffs, and ResolveHits parity.
package combat

import (
	"math"
	"math/rand"
	"testing"

	"mcgame-server/internal/domain/skill"
	"mcgame-server/internal/domain/stats"
)

func averageDamage(attacker, defender *Participant, sk *skill.SkillTemplate, samples int) (avgAll, avgPen, avgNormal float64, penCount, normCount int) {
	totalAll, totalPen, totalNorm := 0.0, 0.0, 0.0
	for range samples {
		res := CalculateDamage(attacker, defender, sk)
		if res.IsMiss {
			continue
		}
		totalAll += float64(res.Damage)
		if res.IsPenetrate {
			totalPen += float64(res.Damage)
			penCount++
		} else {
			totalNorm += float64(res.Damage)
			normCount++
		}
	}
	if samples > 0 {
		avgAll = totalAll / float64(samples)
	}
	if penCount > 0 {
		avgPen = totalPen / float64(penCount)
	}
	if normCount > 0 {
		avgNormal = totalNorm / float64(normCount)
	}
	return avgAll, avgPen, avgNormal, penCount, normCount
}

func makeSk(isMagic bool, mult float64) *skill.SkillTemplate {
	st := skill.SkillTypePhysical
	if isMagic {
		st = skill.SkillTypeMagic
	}
	return &skill.SkillTemplate{ID: 1001, SkillType: st, Multiplier: mult}
}

func TestFIX124_PureCoreExamplesAndRules(t *testing.T) {
	cases := []struct {
		name string
		in   CoreDamageInput
		want float64
	}{
		{"normal_50cut_20final", CoreDamageInput{Attack: 10000, Defense: 5000, SkillMultiplier: 1, ReduceHurtPct: 50, FinalCutPct: 20}, 2000},
		{"pen_50cut_20final", CoreDamageInput{Attack: 10000, Defense: 5000, SkillMultiplier: 1, ReduceHurtPct: 50, FinalCutPct: 20, IsPenetrate: true}, 8000},
		{"pen_crit150_50final", CoreDamageInput{Attack: 10000, Defense: 5000, SkillMultiplier: 1, ReduceHurtPct: 50, FinalCutPct: 50, IsPenetrate: true, IsCritical: true}, 7500},
		{"crit_plus10_additive", CoreDamageInput{Attack: 10000, Defense: 0, SkillMultiplier: 1, CritDmgBonusPct: 10, IsCritical: true}, 16000},
		{"reduce_98_cap", CoreDamageInput{Attack: 10000, Defense: 0, SkillMultiplier: 1, ReduceHurtPct: 98}, 200},
		{"reduce_120_clamped_98", CoreDamageInput{Attack: 10000, Defense: 0, SkillMultiplier: 1, ReduceHurtPct: 120}, 200},
		{"neg_reduce_clamped_75", CoreDamageInput{Attack: 10000, Defense: 0, SkillMultiplier: 1, ReduceHurtPct: -100}, 17500},
		{"pen_skips_neg_reduce", CoreDamageInput{Attack: 10000, Defense: 0, SkillMultiplier: 1, ReduceHurtPct: -50, IsPenetrate: true}, 10000},
		{"mult_after_subtract_combo", CoreDamageInput{Attack: 10000, Defense: 8000, SkillMultiplier: 0.6}, 1200},
		{"mult_after_subtract_counter", CoreDamageInput{Attack: 10000, Defense: 8000, SkillMultiplier: 0.5, SkillBaseDamage: 5}, 1005},
		{"final_cut_capped_75", CoreDamageInput{Attack: 10000, Defense: 0, SkillMultiplier: 1, FinalCutPct: 95}, 2500},
		{"def_gte_atk_normal_20pct_floor", CoreDamageInput{Attack: 5000, Defense: 5000, SkillMultiplier: 1}, 1000},
		{"def_gt_atk_normal_20pct_floor", CoreDamageInput{Attack: 5000, Defense: 9000, SkillMultiplier: 1}, 1000},
		{"zero_atk_normal_zero", CoreDamageInput{Attack: 0, Defense: 9000, SkillMultiplier: 1}, 0},
		{"def_gte_atk_pen_full", CoreDamageInput{Attack: 5000, Defense: 9000, SkillMultiplier: 1, IsPenetrate: true}, 5000},
	}
	for _, tc := range cases {
		if got := ComputeCoreDamage(tc.in); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%s: ComputeCoreDamage = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFIX124_Red_SubtractDefenseAndPenetrationBypass(t *testing.T) {
	for _, isMagic := range []bool{false, true} {
		sk := makeSk(isMagic, 1.0)
		atk := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, Hit: 200, CriticalDmg: 150}
		def := &Participant{Level: 150, Defense: 5000, MagicDefense: 5000, ReduceHurt1: 50, ReduceHurt2: 50, FinalCutPhyPct: 20, FinalCutMagPct: 20, MaxHP: 1 << 30, CurrentHP: 1 << 30}
		_, _, avgNorm, _, _ := averageDamage(atk, def, sk, 2000)
		if math.Abs(avgNorm-2000) > 60 {
			t.Errorf("magic=%v normal hit avg = %.1f, want ~2000", isMagic, avgNorm)
		}

		atkPen := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, PraDefPct: 100, PraMagDefPct: 100, PraDef: 100, PraMagDef: 100, Hit: 200, CriticalDmg: 150}
		_, avgPen, _, penCount, _ := averageDamage(atkPen, def, sk, 2000)
		if penCount == 0 || math.Abs(avgPen-8000) > 150 {
			t.Errorf("magic=%v pen hit avg = %.1f (count=%d), want ~8000", isMagic, avgPen, penCount)
		}

		defCrit := &Participant{Level: 150, Defense: 5000, MagicDefense: 5000, ReduceHurt1: 50, ReduceHurt2: 50, FinalCutPhyPct: 50, FinalCutMagPct: 50, MaxHP: 1 << 30, CurrentHP: 1 << 30}
		atkCrit := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, PraDefPct: 100, PraMagDefPct: 100, CriticalPct: 100, CriticalDmg: 150, Hit: 200}
		aStats := shimEffStats(atkCrit)
		dStats := shimEffStats(defCrit)
		rng := rand.New(rand.NewSource(124))
		found := false
		var got int64
		for range 200 {
			hits := resolveHitsWithStats(atkCrit, defCrit, &aStats, &dStats, &SkillInfo{Template: sk}, rng)
			if len(hits) == 1 && hits[0].IsDefBypass && hits[0].IsCrit {
				got = hits[0].Damage
				found = true
				break
			}
		}
		if !found || got != 7500 {
			t.Errorf("magic=%v ResolveHits pen+crit dmg = %d (found=%v), want 7500", isMagic, got, found)
		}
	}
}

func TestFIX124_Red_AdditiveCritAnd98ReduceCap(t *testing.T) {
	if got := criticalDamageMultiplier(10); math.Abs(got-1.60) > 1e-9 {
		t.Errorf("criticalDamageMultiplier(10) = %v, want 1.60", got)
	}
	if got := criticalDamageMultiplier(160); math.Abs(got-1.60) > 1e-9 {
		t.Errorf("criticalDamageMultiplier(160) = %v, want 1.60", got)
	}
	for _, isMagic := range []bool{false, true} {
		sk := makeSk(isMagic, 1.0)
		atk := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, Hit: 200, CriticalDmg: 150}
		for _, cut := range []int{98, 120} {
			def := &Participant{Level: 150, ReduceHurt1: cut, ReduceHurt2: cut, MaxHP: 1 << 30, CurrentHP: 1 << 30}
			avg, _, _, _, _ := averageDamage(atk, def, sk, 2000)
			if math.Abs(avg-200) > 15 {
				t.Errorf("magic=%v ReduceHurt=%d avg = %.1f, want ~200", isMagic, cut, avg)
			}
		}
	}
}

func TestFIX124_F2_Min20PctBaseFloor(t *testing.T) {
	rows := []struct {
		atk, def, want float64
	}{
		{10000, 5000, 5000},
		{10000, 8000, 2000},
		{10000, 9000, 2000},
		{10000, 20000, 2000},
	}
	for _, r := range rows {
		if got := ComputeCoreDamage(CoreDamageInput{Attack: r.atk, Defense: r.def, SkillMultiplier: 1}); math.Abs(got-r.want) > 1e-6 {
			t.Errorf("core atk=%v def=%v: got %v, want %v", r.atk, r.def, got, r.want)
		}
		for _, isMagic := range []bool{false, true} {
			sk := makeSk(isMagic, 1.0)
			atk := &Participant{Level: 150, Attack: int(r.atk), MagicAttack: int(r.atk), Hit: 200, CriticalDmg: 150}
			def := &Participant{Level: 150, Defense: int(r.def), MagicDefense: int(r.def), MaxHP: 1 << 30, CurrentHP: 1 << 30}
			_, _, avgNorm, _, _ := averageDamage(atk, def, sk, 2000)
			if math.Abs(avgNorm-r.want) > r.want*0.03 {
				t.Errorf("CalculateDamage magic=%v atk=%v def=%v: avg=%.1f, want ~%.0f", isMagic, r.atk, r.def, avgNorm, r.want)
			}
			aStats := shimEffStats(atk)
			dStats := shimEffStats(def)
			hits := resolveHitsWithStats(atk, def, &aStats, &dStats, &SkillInfo{Template: sk}, rand.New(rand.NewSource(124)))
			if len(hits) != 1 || hits[0].Damage != int64(r.want) {
				t.Errorf("ResolveHits magic=%v atk=%v def=%v: got %+v, want %d", isMagic, r.atk, r.def, hits, int64(r.want))
			}
		}
	}

	if got := ComputeCoreDamage(CoreDamageInput{Attack: 10000, Defense: 20000, SkillMultiplier: 1, ReduceHurtPct: 98}); math.Abs(got-40) > 1e-6 {
		t.Errorf("20%% floor with 98%% reduce: got %v, want 40", got)
	}
	if got := ComputeCoreDamage(CoreDamageInput{Attack: 10000, Defense: 20000, SkillMultiplier: 1, IsPenetrate: true}); math.Abs(got-10000) > 1e-6 {
		t.Errorf("penetrating 10000 vs 20000: got %v, want 10000", got)
	}
}

func TestFIX124_Red_AttackLessOrEqualDefenseFloorOne(t *testing.T) {
	for _, isMagic := range []bool{false, true} {
		sk := makeSk(isMagic, 1.0)
		atk := &Participant{Level: 150, Attack: 5000, MagicAttack: 5000, Hit: 200, CriticalDmg: 150}
		for _, d := range []int{5000, 9000} {
			def := &Participant{Level: 150, Defense: d, MagicDefense: d, MaxHP: 1 << 30, CurrentHP: 1 << 30}
			_, _, avgNorm, _, _ := averageDamage(atk, def, sk, 1000)
			if math.Abs(avgNorm-1000) > 40 {
				t.Errorf("magic=%v atk 5000 vs def %d: avg=%.1f, want ~1000 (20%% floor)", isMagic, d, avgNorm)
			}
		}
		atkZero := &Participant{Level: 150, Attack: 0, MagicAttack: 0, Hit: 200, CriticalDmg: 150}
		defHigh := &Participant{Level: 150, Defense: 9000, MagicDefense: 9000, MaxHP: 1 << 30, CurrentHP: 1 << 30}
		if res := CalculateDamage(atkZero, defHigh, sk); res.Damage != 1 {
			t.Errorf("magic=%v atk 0 vs def 9000: got %d, want 1", isMagic, res.Damage)
		}
		atkPen := &Participant{Level: 150, Attack: 5000, MagicAttack: 5000, PraDefPct: 100, PraMagDefPct: 100, Hit: 200, CriticalDmg: 150}
		_, avgPen, _, penCount, _ := averageDamage(atkPen, defHigh, sk, 1000)
		if penCount == 0 || math.Abs(avgPen-5000) > 100 {
			t.Errorf("magic=%v atk 5000 vs def 9000 pen avg = %.1f (count=%d), want ~5000", isMagic, avgPen, penCount)
		}
		atkElem := &Participant{Level: 150, Attack: 5000, MagicAttack: 5000, Hit: 200, CriticalDmg: 150, Element: 2}
		defElem := &Participant{Level: 150, Defense: 9000, MagicDefense: 9000, MaxHP: 1 << 30, CurrentHP: 1 << 30, Element: 6}
		_, _, avgElem, _, _ := averageDamage(atkElem, defElem, sk, 1000)
		if math.Abs(avgElem-1100) > 50 {
			t.Errorf("magic=%v atk 5000 vs def 9000 with element advantage: avg=%.1f, want ~1100", isMagic, avgElem)
		}
	}
}

func TestFIX124_FinalCutAllFourCombosAndParity(t *testing.T) {
	for _, isMagic := range []bool{false, true} {
		sk := makeSk(isMagic, 1.0)
		for _, tc := range []struct {
			name        string
			pen, crit   bool
			wantNoCut   int64
			wantWithCut int64
		}{
			{"normal", false, false, 2500, 1750},
			{"pen", true, false, 10000, 7000},
			{"crit", false, true, 4000, 2800},
			{"pen_crit", true, true, 16000, 11200},
		} {
			penVal, critVal := 0.0, 0.0
			if tc.pen {
				penVal = 90
			}
			if tc.crit {
				critVal = 50
			}
			atk := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, PraDefPct: penVal, PraMagDefPct: penVal, CriticalPct: critVal, CriticalDmg: 160, Hit: 200}
			defNo := &Participant{Level: 150, Defense: 5000, MagicDefense: 5000, ReduceHurt1: 50, ReduceHurt2: 50, MaxHP: 1 << 30, CurrentHP: 1 << 30}
			defCut := &Participant{Level: 150, Defense: 5000, MagicDefense: 5000, ReduceHurt1: 50, ReduceHurt2: 50, FinalCutPhyPct: 30, FinalCutMagPct: 30, MaxHP: 1 << 30, CurrentHP: 1 << 30}
			aStats := shimEffStats(atk)
			dNoStats := shimEffStats(defNo)
			dCutStats := shimEffStats(defCut)
			rng := rand.New(rand.NewSource(7))
			check := func(def *Participant, ds *stats.EffectiveStats, want int64) {
				for range 500 {
					hits := resolveHitsWithStats(atk, def, &aStats, ds, &SkillInfo{Template: sk}, rng)
					if len(hits) == 1 && hits[0].IsDefBypass == tc.pen && hits[0].IsCrit == tc.crit {
						if hits[0].Damage != want {
							t.Errorf("magic=%v %s: ResolveHits = %d, want %d", isMagic, tc.name, hits[0].Damage, want)
						}
						return
					}
				}
				t.Errorf("magic=%v %s: did not roll target combo", isMagic, tc.name)
			}
			check(defNo, &dNoStats, tc.wantNoCut)
			check(defCut, &dCutStats, tc.wantWithCut)
		}
	}
}

func TestFIX124_PenAndCritRollRatesAndNegativeBuffs(t *testing.T) {
	const rolls = 20000
	for _, isMagic := range []bool{false, true} {
		sk := makeSk(isMagic, 1.0)
		for _, c := range []struct {
			name           string
			pen, res, want float64
		}{
			{"cap_90", 120, 0, 0.90},
			{"partial_30", 50, 20, 0.30},
			{"resisted_zero", 30, 40, 0.00},
		} {
			atk := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, PraDefPct: c.pen, PraMagDefPct: c.pen, Hit: 200}
			def := &Participant{Level: 150, Defense: 5000, MagicDefense: 5000, ResiDefyPct: c.res, MaxHP: 1 << 30, CurrentHP: 1 << 30}
			gotPen := 0
			for range rolls {
				if CalculateDamage(atk, def, sk).IsPenetrate {
					gotPen++
				}
			}
			rate := float64(gotPen) / rolls
			if math.Abs(rate-c.want) > 0.02 {
				t.Errorf("magic=%v %s pen rate = %.4f, want %.2f", isMagic, c.name, rate, c.want)
			}
		}

		for _, c := range []struct {
			name            string
			crit, res, want float64
		}{
			{"crit_cap_50", 90, 0, 0.50},
			{"crit_partial_25", 45, 20, 0.25},
			{"crit_resisted_zero", 30, 35, 0.00},
		} {
			atk := &Participant{Level: 150, Attack: 10000, MagicAttack: 10000, CriticalPct: c.crit, Hit: 200}
			def := &Participant{Level: 150, Defense: 5000, MagicDefense: 5000, ResiCriticalPct: c.res, MaxHP: 1 << 30, CurrentHP: 1 << 30}
			gotCrit := 0
			for range rolls {
				if CalculateDamage(atk, def, sk).IsCritical {
					gotCrit++
				}
			}
			rate := float64(gotCrit) / rolls
			if math.Abs(rate-c.want) > 0.02 {
				t.Errorf("magic=%v %s crit rate = %.4f, want %.2f", isMagic, c.name, rate, c.want)
			}
		}
	}

	p := &Participant{ID: "a", PraDef: 10, PraMagDef: 10, PraDefPct: 10, PraMagDefPct: 10, Critical: 15, CriticalPct: 15}
	p.addBuffProp(p, BuffProp{ID: propPenetration, Value: -25}, false)
	if p.PraDefPct != 0 || p.PraDef != 0 || p.PraMagDefPct != 0 || p.PraMagDef != 0 {
		t.Errorf("negative pen buff leaked stale int: %+v", p)
	}
	p.addBuffProp(p, BuffProp{ID: propCritical, Value: -30}, false)
	if p.CriticalPct != 0 || p.Critical != 0 {
		t.Errorf("negative crit buff leaked stale int: %+v", p)
	}
}
