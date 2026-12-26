// FIX_63(E) domain tests: shared debuffLandsOn (landsOn, classBuffLandsOn, artifactLandsOn),
// 3423 elemental chain 1.5x damage bonus (keeping 50% proc and +20 crit), and MaxComboChance=0.30.
package combat

import (
	"math/rand"
	"testing"

	"mcgame-server/internal/domain/skill"
)

type staticRollSource struct {
	val float64
}

func (s *staticRollSource) Int63() int64   { return int64(s.val * float64(int64(1)<<62) * 2) }
func (s *staticRollSource) Seed(int64)     {}
func (s *staticRollSource) Uint64() uint64 { return uint64(s.val * float64(uint64(1)<<63) * 2) }

func newFixedTP(b *Battle, getter SkillGetter, roll01 float64) *TurnProcessor {
	tp := NewTurnProcessor(b, getter)
	tp.rng = rand.New(&staticRollSource{val: roll01})
	return tp
}

func TestFIX63E_DebuffResistAllThreePathsHitAndMiss(t *testing.T) {
	checks := []struct {
		name string
		fn   func(*TurnProcessor, *Participant, *Participant, float64, bool) bool
	}{
		{"landsOn", (*TurnProcessor).landsOn},
		{"classBuffLandsOn", (*TurnProcessor).classBuffLandsOn},
		{"artifactLandsOn", (*TurnProcessor).artifactLandsOn},
	}

	for _, c := range checks {
		newCase := func() (*Battle, *Participant) {
			b := NewBattle(BattleTypePVE, 1)
			target := NewParticipant("t", "Target", SideEnemy, false)
			target.IsAlive = true
			target.DebuffResistPct = 20
			b.AddParticipant(target)
			return b, target
		}

		b1, t1 := newCase()
		tpHit := newFixedTP(b1, nil, 0.29)
		if !c.fn(tpHit, nil, t1, 50, true) {
			t.Fatalf("%s: expected hit at roll=29 vs effective rate=30", c.name)
		}

		b2, t2 := newCase()
		tpMiss := newFixedTP(b2, nil, 0.30)
		if c.fn(tpMiss, nil, t2, 50, true) {
			t.Fatalf("%s: expected miss at roll=30 vs effective rate=30", c.name)
		}

		b3, t3 := newCase()
		tpBuff := newFixedTP(b3, nil, 0.45)
		if !c.fn(tpBuff, nil, t3, 50, false) {
			t.Fatalf("%s: non-harmful buff must ignore DebuffResistPct", c.name)
		}

		b4, t4 := newCase()
		tpStack := newFixedTP(b4, nil, 0.20)
		tpStack.ApplyStatusEffect(t4.ID, newBuffEffect(&BuffSpec{ID: 9001, Props: []BuffProp{{ID: propResistDebuff, Value: 10}}}, 2, t4))
		if c.fn(tpStack, nil, t4, 50, true) {
			t.Fatalf("%s: expected miss when DebuffResistPct=20 stacks with buff resist=10 (effective 20)", c.name)
		}
	}
}

func TestFIX63E_ElementChain3423BoostsDamageBy1_5x(t *testing.T) {
	if ClassSkillElementChainProcChance != 50.0 || ClassSkillElementChainCritBonus != 20.0 {
		t.Fatalf("chain proc/crit changed: proc=%v crit=%v", ClassSkillElementChainProcChance, ClassSkillElementChainCritBonus)
	}

	run := func(mult float64) int {
		b := NewBattle(BattleTypePVE, 1)
		actor := newC1Unit("a", 1, SidePlayer, 10, ParticipantTypeCharacter)
		actor.Level = 50
		actor.MaxHP, actor.CurrentHP = 5000, 5000
		actor.MaxMP, actor.CurrentMP = 1000, 1000
		actor.MagicAttack = 1000
		actor.Hit = 500
		actor.Critical = 0
		actor.CriticalPct = 0
		actor.ElementChainDamageMult = mult
		actor.ElementChain = &ElementChainState{Elements: []int{2}, ExpiresRound: 2}
		target := newC1Unit("e", 100, SideEnemy, 0, ParticipantTypeCreature)
		target.Level = 50
		target.MaxHP, target.CurrentHP = 100000, 100000
		target.MagicDefense = 0
		target.Dodge = 0
		target.ResiCritical = 100
		target.ResiCriticalPct = 100
		b.AddParticipant(actor)
		b.AddParticipant(target)
		b.Start()
		b.CurrentRound = 2

		getter := artSkillGetter{
			1800: {
				Template: &skill.SkillTemplate{ID: 1800, Name: "ChainSkill", SkillType: skill.SkillTypeMagic, Multiplier: 1.0, Range: 1},
				AreaSize: 1,
				Class: &ClassSkillProfile{
					Mode:       ClassSkillDamage,
					Target:     TargetEnemy,
					DamageMult: 1.0,
					Element:    2,
				},
			},
		}
		tp := newFixedTP(b, getter, 0.99)
		actions := tp.executeSkill(actor, &BattleCommand{ActorID: actor.ID, TargetID: target.ID, ActionType: ClientActionSkill, SkillID: 1800})
		for _, a := range actions {
			if a.Damage > 0 {
				return a.Damage
			}
		}
		return 100000 - target.CurrentHP
	}

	avg := func(mult float64) float64 {
		sum := 0
		const trials = 2000
		for range trials {
			sum += run(mult)
		}
		return float64(sum) / float64(trials)
	}
	baseDmg := avg(0)
	boostedDmg := avg(1.5)
	if baseDmg <= 0 || boostedDmg <= baseDmg {
		t.Fatalf("expected boostedDmg > baseDmg > 0, got base=%.2f boosted=%.2f", baseDmg, boostedDmg)
	}
	ratio := boostedDmg / baseDmg
	wantRatio := 1.45 / 1.30
	if ratio < wantRatio-0.02 || ratio > wantRatio+0.02 {
		t.Fatalf("chain damage ratio = %.4f, want ~%.4f (base=%.2f boosted=%.2f)", ratio, wantRatio, baseDmg, boostedDmg)
	}
}

func TestFIX63E_MaxComboChanceIs30Percent(t *testing.T) {
	if MaxComboChance != 0.30 {
		t.Fatalf("MaxComboChance = %v, want 0.30", MaxComboChance)
	}
}
