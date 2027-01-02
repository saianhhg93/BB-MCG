// FIX_69: what the rune stats do in a fight. Kháng Debuff lowers and Debuff Chính Xác raises the landing chance, decimals
// count, XPN works on both damage types, Giảm ST Cuối cuts damage, and Miễn Tử saves its bearer once.
package combat

import (
	"math/rand"
	"testing"

	"mcgame-server/internal/domain/skill"
)

func fix69Pair() (*Participant, *Participant) {
	a := newC1Unit("a", 1, SidePlayer, 10, ParticipantTypeCharacter)
	d := newC1Unit("d", 2, SideEnemy, 0, ParticipantTypePet)
	return a, d
}

func fix69LandingRate(accuracy, resist float64) float64 {
	a, d := fix69Pair()
	a.DebuffAccuracyPct, d.DebuffResistPct = accuracy, resist
	_, tp := newC1Fight(c1SkillGetter{}, a, d)
	tp.rng = rand.New(rand.NewSource(69))
	const rolls = 200_000
	landed := 0
	for range rolls {
		if tp.debuffLandsOn(a, d, 50, true) {
			landed++
		}
	}
	return float64(landed) * 100 / rolls
}

func TestFIX69_DebuffResistLowersAndAccuracyRaisesTheLandingRate(t *testing.T) {
	for _, c := range []struct{ accuracy, resist, want float64 }{
		{0, 0, 50}, {0, 0.6, 49.4}, {0, 3, 47}, {0, 30, 20}, {3, 0, 53}, {3, 3, 50}, {0, 60, 0},
	} {
		if got := fix69LandingRate(c.accuracy, c.resist); got < c.want-0.4 || got > c.want+0.4 {
			t.Errorf("accuracy %v resist %v: %.2f%% landed, want %v%%", c.accuracy, c.resist, got, c.want)
		}
	}
}

func TestFIX69_OneOrangeRuneDecidesACloseRoll(t *testing.T) {
	a, d := fix69Pair()
	b, _ := newC1Fight(c1SkillGetter{}, a, d)
	lands := func(roll float64) bool { return newFixedTP(b, nil, roll).debuffLandsOn(a, d, 50, true) }
	if !lands(0.498) {
		t.Fatal("rate 50 must land on a roll of 49.8")
	}
	d.DebuffResistPct = 0.3
	if lands(0.498) || !lands(0.496) {
		t.Fatal("0.3 Kháng Debuff must move the limit from 50 to 49.7")
	}
	a.DebuffAccuracyPct = 0.3
	if !lands(0.498) {
		t.Fatal("0.3 Debuff Chính Xác must cancel 0.3 Kháng Debuff")
	}
	tp := newFixedTP(b, nil, 0.51)
	tp.ApplyStatusEffect(a.ID, newBuffEffect(&BuffSpec{ID: 1906, Props: []BuffProp{{ID: propDebuffAccuracy, Value: 5}}}, 2, a))
	if !tp.debuffLandsOn(a, d, 50, true) || tp.debuffLandsOn(a, d, 50, false) {
		t.Fatal("an accuracy buff must help harmful effects only")
	}
}

func fix69Damage(magic bool, setup func(a, d *Participant)) float64 {
	a, d := fix69Pair()
	a.Attack, a.MagicAttack = 1000, 1000
	d.Defense, d.MagicDefense = 400, 400
	setup(a, d)
	sk := &skill.SkillTemplate{SkillType: skill.SkillTypePhysical, Multiplier: 10}
	if magic {
		sk.SkillType = skill.SkillTypeMagic
	}
	total := 0
	const hits = 4000
	for range hits {
		total += CalculateDamage(a, d, sk).Damage
	}
	return float64(total) / hits
}

func TestFIX69_PenetrationAndFinalCutsWorkOnTheirDamageType(t *testing.T) {
	for _, magic := range []bool{false, true} {
		base := fix69Damage(magic, func(a, d *Participant) {})
		pen := fix69Damage(magic, func(a, d *Participant) { a.PraDefPct, a.PraMagDefPct = 50, 50 })
		cut := fix69Damage(magic, func(a, d *Participant) {
			if magic {
				d.FinalCutMagPct = 40
			} else {
				d.FinalCutPhyPct = 40
			}
		})
		other := fix69Damage(magic, func(a, d *Participant) {
			if magic {
				d.FinalCutPhyPct = 40
			} else {
				d.FinalCutMagPct = 40
			}
		})
		if pen < base*1.1 || cut < base*0.58 || cut > base*0.62 || other < base*0.97 || other > base*1.03 {
			t.Errorf("magic %v: base %.0f, XPN %.0f, cut %.0f, other type's cut %.0f", magic, base, pen, cut, other)
		}
	}
}

func TestFIX69_DodgeAndCutDecimalsCount(t *testing.T) {
	misses := func(dodge, hit float64) int {
		a, d := fix69Pair()
		a.Hit, d.Dodge, d.DodgeFraction, a.HitFraction = 100, 100, dodge, hit
		sk, n := &skill.SkillTemplate{SkillType: skill.SkillTypePhysical, Multiplier: 1}, 0
		for range 50_000 {
			if CalculateDamage(a, d, sk).IsMiss {
				n++
			}
		}
		return n
	}
	if got := misses(0.6, 0); got < 200 || got > 420 {
		t.Fatalf("0.6%% dodge missed %d of 50000, want about 300", got)
	}
	if got := misses(0.6, 0.6); got != 0 {
		t.Fatalf("0.6 hit must cancel 0.6 dodge, missed %d", got)
	}
}

func TestFIX69_DeathImmuneSavesOncePerBattle(t *testing.T) {
	attack := func(rate, breakRate float64) (*Participant, *TurnProcessor, *Participant) {
		a, d := fix69Pair()
		a.Attack, d.CurrentHP, d.RebornPct, a.BreakRebornPct = 50_000, 700, rate, breakRate
		_, tp := newC1Fight(c1SkillGetter{1001: {Template: &skill.SkillTemplate{ID: 1001, SkillType: skill.SkillTypePhysical, Multiplier: 1}}}, a, d)
		return a, tp, d
	}
	a, tp, d := attack(100, 0)
	actions := tp.executeCommand(a, &BattleCommand{ActorID: a.ID, TargetID: d.ID, ActionType: ClientActionAttack})
	shown := 0
	for _, action := range actions {
		if action.SourceState["reborn"] == 700 && action.ActorID == d.ID && action.ActionType == ActionTypeIdle {
			shown++
		}
		if action.ActionType == ActionTypeDie {
			t.Fatal("saved target must not play its death")
		}
	}
	if !d.IsAlive || d.CurrentHP != 700 || !d.DeathImmuneUsed || shown != 1 {
		t.Fatalf("saved: alive %v hp %d used %v shown %d", d.IsAlive, d.CurrentHP, d.DeathImmuneUsed, shown)
	}
	tp.executeCommand(a, &BattleCommand{ActorID: a.ID, TargetID: d.ID, ActionType: ClientActionAttack})
	if d.IsAlive {
		t.Fatal("Miễn Tử must work only once per battle")
	}

	for name, c := range map[string][2]float64{"no rate": {0, 0}, "fully broken": {60, 60}} {
		a, tp, d := attack(c[0], c[1])
		tp.executeCommand(a, &BattleCommand{ActorID: a.ID, TargetID: d.ID, ActionType: ClientActionAttack})
		if d.IsAlive {
			t.Errorf("%s: target survived", name)
		}
	}

	_, tp, d = attack(100, 0)
	if tp.savedFromDeath(d, nil, 699) || d.DeathImmuneUsed {
		t.Fatal("a hit that does not kill must not spend Miễn Tử")
	}
	tp.reflectDamage(d, tp.battle.GetParticipant("a"), 5000)
	if !d.IsAlive || d.CurrentHP != 700 || len(tp.takeReactions()) != 1 {
		t.Fatalf("reflected damage killed a saved target: hp %d", d.CurrentHP)
	}
}

func TestFIX69_DeathImmuneStopsDamageOverTime(t *testing.T) {
	_, d := fix69Pair()
	d.RebornPct, d.CurrentHP = 100, 5
	_, tp := newC1Fight(c1SkillGetter{}, d)
	poison := &StatusEffect{Type: StatusPoison, Duration: 3, TickHP: -50, Buff: &BuffSpec{ID: 77, Harmful: true}, SourceID: "x"}
	tp.ApplyStatusEffect(d.ID, poison)
	actions, _ := tp.beginActorTurn(d)
	if !d.IsAlive || d.CurrentHP != 5 || !d.DeathImmuneUsed {
		t.Fatalf("hp %d alive %v used %v", d.CurrentHP, d.IsAlive, d.DeathImmuneUsed)
	}
	for _, action := range actions {
		if _, hurt := action.SourceState["hHp"]; hurt || action.ActionType == ActionTypeDie {
			t.Fatalf("saved tick still plays damage: %+v", action)
		}
	}
	tp.beginActorTurn(d)
	if d.IsAlive {
		t.Fatal("second lethal tick must kill")
	}
}
