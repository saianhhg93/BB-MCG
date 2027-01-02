// FIX_118 Track B probe tests: fractional accumulation, combat crit damage, Effective() rounding, and pet crit >= 150.
package statfeature

import (
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
)

func TestFix118B_Probe_CharacterFractionalAccumulation(t *testing.T) {
	for _, c := range []struct {
		prop int
		v    float64
		n    int
		get  func(*domainchar.Character) float64
		name string
	}{
		{12, 0.06, 120, func(c *domainchar.Character) float64 { return float64(c.FinalCombo) }, "combo"},
		{10, 0.06, 120, func(c *domainchar.Character) float64 { return float64(c.FinalCounter) }, "counter"},
		{11, 0.4, 120, func(c *domainchar.Character) float64 { return float64(c.Speed) }, "speed"},
		{4, 0.4, 120, func(c *domainchar.Character) float64 { return float64(c.Attack) }, "attack"},
		{71, 0.06, 120, func(c *domainchar.Character) float64 { return c.FinalCriticalDamage }, "critdmg"},
	} {
		base := &domainchar.Character{Level: 100, CriticalDmg: 150}
		ch := &domainchar.Character{Level: 100, CriticalDmg: 150}
		b := domainchar.NewEquipmentStatBonuses()
		for i := 0; i < c.n; i++ {
			applyScaledFeaturePropBonus(&b, c.prop, c.v)
		}
		ch.ApplyEquipmentBonuses(b)
		want := float64(c.n) * c.v
		got := c.get(ch) - c.get(base)
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s: want %.2f got %.2f", c.name, want, got)
		}
	}
}

func TestFix118B_Probe_CharacterEffectiveCritAndRounding(t *testing.T) {
	ch := &domainchar.Character{Level: 100, CriticalDmg: 150}
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFloat(domainchar.PropCriticalDamage, 20)
	b.AddFloat(domainchar.PropDizzy, 0.29)
	b.AddFloat(domainchar.PropBreakReborn, 0.57)
	ch.ApplyEquipmentBonuses(b)
	e := ch.Effective()
	if got := e.Get(stats.PropCritDmgBonus); got != 200 {
		t.Errorf("crit dmg sheet=%.1f eff=%d, want 200", ch.FinalCriticalDamage, got)
	}
	if got := e.Get(stats.PropStunAcc); got != 3 {
		t.Errorf("stun eff=%d, want 3", got)
	}
	if got := e.Get(stats.PropBreakDeathImmune); got != 6 {
		t.Errorf("breakReborn eff=%d, want 6", got)
	}
}

func TestFix118B_Probe_PetEffectiveCritBonusOver150(t *testing.T) {
	p := &domainpet.Pet{Property: map[string]interface{}{"finalCriticalDamage": 160.0}}
	e := p.Effective()
	if got := e.Get(stats.PropCritDmgBonus); got != 1600 {
		t.Errorf("pet PropCritDmgBonus for bonus 160 = %d, want 1600", got)
	}
}
