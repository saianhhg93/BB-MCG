// FIX_62(C4) and N12 domain tests: verifies elemental chain persistence across fresh TurnProcessors,
// Q5 bonus (+30% damage, +20 crit), expiry, non-matching reset, creature exclusion, Phi Vũ! extra shot,
// and N12 resolvePctStat handling for ResiDefyBonus / ResiCritBonus.
package combat

import (
	"math/rand"
	"slices"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func TestFIX62C4_ElementChainPersistsAcrossNewTurnProcessorsAndExpires(t *testing.T) {
	archer := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	archer.MagicAttack = 1000
	archer.MaxMP = 5000
	archer.CurrentMP = 5000
	archer.CriticalPct = 0
	archer.Critical = 0
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	enemy.MaxHP = 100000
	enemy.CurrentHP = 100000
	enemy.MagicDefense = 0
	enemy.ResiCriticalPct = 0
	enemy.ResiCritical = 0

	water := &SkillInfo{
		Template: &domainskill.SkillTemplate{ID: 1789, Name: "Phi Vũ", SkillType: domainskill.SkillTypeMagic, Multiplier: 1.1},
		Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, Element: 5, NextElements: []int{6, 1}},
	}
	fire := &SkillInfo{
		Template: &domainskill.SkillTemplate{ID: 1840, Name: "Viêm Bạo", SkillType: domainskill.SkillTypeMagic, Multiplier: 1.0},
		Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, Element: 6, NextElements: []int{3, 1}},
	}
	waterAOE := &SkillInfo{
		Template: &domainskill.SkillTemplate{ID: 1819, Name: "Băng Trùy", SkillType: domainskill.SkillTypeMagic, Multiplier: 1.0},
		Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, Element: 5, NextElements: []int{6, 1}},
	}
	skills := c1SkillGetter{
		1001: {Template: &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0}},
		1789: water, 1840: fire, 1819: waterAOE,
	}

	b := NewBattle(BattleTypePVE, 1)
	b.AddParticipant(archer)
	b.AddParticipant(enemy)
	b.Start()

	var primeSeed int64
	for s := int64(1); s < 100; s++ {
		if rand.New(rand.NewSource(s)).Float64()*100 < ClassSkillElementChainProcChance {
			primeSeed = s
			break
		}
	}
	var noPrimeSeed int64
	for s := int64(1); s < 100; s++ {
		if rand.New(rand.NewSource(s)).Float64()*100 >= ClassSkillElementChainProcChance {
			noPrimeSeed = s
			break
		}
	}
	tp1 := NewTurnProcessor(b, skills)
	tp1.rng = rand.New(rand.NewSource(primeSeed))
	tp1.SetCommand(&BattleCommand{ActorID: archer.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1789})
	tp1.SetCommand(&BattleCommand{ActorID: enemy.ID, TargetID: archer.ID, ActionType: ClientActionDefend})
	tp1.ProcessRound()
	if archer.ElementChain == nil || !slices.Equal(archer.ElementChain.Elements, []int{6, 1}) || archer.ElementChain.ExpiresRound != b.CurrentRound {
		t.Fatalf("after round 1 expected ElementChain [6 1] exp=%d, got %+v", b.CurrentRound, archer.ElementChain)
	}

	var matchedCrits, unmatchedCrits int
	var matchedAvg, unmatchedAvg float64
	const samples = 200
	for i := 0; i < samples; i++ {
		e := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
		e.MaxHP = 100000
		e.CurrentHP = 100000
		e.MagicDefense = 0
		a := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		a.MagicAttack = 1000
		a.MaxMP = 5000
		a.CurrentMP = 5000
		a.CriticalDmg = 150
		a.ElementChain = &ElementChainState{Elements: []int{6, 1}, ExpiresRound: 1}
		fb := NewBattle(BattleTypePVE, 1)
		fb.AddParticipant(a)
		fb.AddParticipant(e)
		fb.Start()
		tp := NewTurnProcessor(fb, skills)
		tp.rng = rand.New(rand.NewSource(int64(i + 1000)))
		acts := tp.executeCommand(a, &BattleCommand{ActorID: a.ID, TargetID: e.ID, ActionType: ClientActionSkill, SkillID: 1840})
		matchedAvg += float64(100000 - e.CurrentHP)
		for _, act := range acts {
			if act.ActionType == ActionTypeSkill && act.IsCritical {
				matchedCrits++
				break
			}
		}
		if a.CriticalPct != 0 {
			t.Fatalf("CriticalPct leaked after cast: %.2f", a.CriticalPct)
		}

		e2 := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
		e2.MaxHP = 100000
		e2.CurrentHP = 100000
		e2.MagicDefense = 0
		a2 := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		a2.MagicAttack = 1000
		a2.MaxMP = 5000
		a2.CurrentMP = 5000
		a2.CriticalDmg = 150
		fb2 := NewBattle(BattleTypePVE, 1)
		fb2.AddParticipant(a2)
		fb2.AddParticipant(e2)
		fb2.Start()
		tp2 := NewTurnProcessor(fb2, skills)
		tp2.rng = rand.New(rand.NewSource(int64(i + 1000)))
		acts2 := tp2.executeCommand(a2, &BattleCommand{ActorID: a2.ID, TargetID: e2.ID, ActionType: ClientActionSkill, SkillID: 1840})
		unmatchedAvg += float64(100000 - e2.CurrentHP)
		for _, act := range acts2 {
			if act.ActionType == ActionTypeSkill && act.IsCritical {
				unmatchedCrits++
				break
			}
		}
	}
	if matchedCrits == 0 || unmatchedCrits != 0 {
		t.Fatalf("expected +20 crit bonus on matched chain: matchedCrits=%d unmatchedCrits=%d", matchedCrits, unmatchedCrits)
	}
	if matchedAvg/unmatchedAvg < 1.25 {
		t.Fatalf("expected >=1.25x average damage with +30%% chain & +20 crit, got matched=%.1f unmatched=%.1f", matchedAvg/samples, unmatchedAvg/samples)
	}

	archer.ElementChain = &ElementChainState{Elements: []int{6, 1}, ExpiresRound: b.CurrentRound}
	tpNonMatch := NewTurnProcessor(b, skills)
	tpNonMatch.rng = rand.New(rand.NewSource(noPrimeSeed))
	tpNonMatch.executeCommand(archer, &BattleCommand{ActorID: archer.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1819})
	if archer.ElementChain != nil {
		t.Fatalf("expected non-matching skill with high roll to clear old chain, got %+v", archer.ElementChain)
	}

	archer.ElementChain = &ElementChainState{Elements: []int{6, 1}, ExpiresRound: b.CurrentRound - 1}
	beforeSkip := enemy.CurrentHP
	tpStale := NewTurnProcessor(b, skills)
	tpStale.rng = rand.New(rand.NewSource(noPrimeSeed))
	actsStale := tpStale.executeCommand(archer, &BattleCommand{ActorID: archer.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1840})
	if archer.ElementChain != nil {
		t.Fatalf("stale chain must be cleared")
	}
	for _, act := range actsStale {
		if act.ActionType == ActionTypeSkill && act.IsCritical {
			t.Fatalf("stale chain must not grant crit bonus")
		}
	}
	if beforeSkip-enemy.CurrentHP <= 0 {
		t.Fatalf("expected positive damage")
	}

	creature := newC1Unit("200", 200, SideEnemy, 1, ParticipantTypeCreature)
	creature.MagicAttack = 500
	creature.ElementChain = &ElementChainState{Elements: []int{5}, ExpiresRound: b.CurrentRound}
	tpCre := NewTurnProcessor(b, skills)
	tpCre.rng = rand.New(rand.NewSource(1))
	tpCre.executeCommand(creature, &BattleCommand{ActorID: creature.ID, TargetID: archer.ID, ActionType: ClientActionSkill, SkillID: 1789})
	if creature.ElementChain == nil || !slices.Equal(creature.ElementChain.Elements, []int{5}) {
		t.Fatalf("creature must not use or overwrite player ElementChain")
	}
}

func TestFIX62C4_PhiVuUpgradedExtraShot1To10Pct(t *testing.T) {
	archer := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	archer.MagicAttack = 1000
	archer.MaxMP = 5000
	archer.CurrentMP = 5000
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	enemy.MaxHP = 100000
	enemy.CurrentHP = 100000
	enemy.MagicDefense = 0

	skills := c1SkillGetter{
		40110: {
			Template: &domainskill.SkillTemplate{ID: 40110, Name: "Phi Vũ!", SkillType: domainskill.SkillTypeMagic, Multiplier: 2.5},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, Element: 2, NextElements: []int{3, 4, 5, 6}, ExtraShotChance: 100, ExtraShotDamagePct: 10},
		},
	}
	_, tp := newC1Fight(skills, archer, enemy)
	acts := tp.executeCommand(archer, &BattleCommand{ActorID: archer.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 40110})

	var hitDamages []int
	for _, a := range acts {
		if a.ActionTypeToBehavior() == 11500 {
			t.Fatalf("must never emit BH_NOTHING (11500)")
		}
		if a.ActionType == ActionTypeSkill && a.Damage > 0 {
			hitDamages = append(hitDamages, a.Damage)
		}
	}
	if len(hitDamages) != 2 {
		t.Fatalf("expected 2 skill hits (main + Phi Vũ! extra shot), got %v", hitDamages)
	}
	wantExtra := int(float64(hitDamages[0])*0.10 + 0.5)
	if hitDamages[1] != wantExtra {
		t.Fatalf("extra shot dmg = %d, want %d (10%% of %d)", hitDamages[1], wantExtra, hitDamages[0])
	}
}

func TestFIX62N12_ResiDefyAndResiCritBonusUseResolvePctStat(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.ResiDefy = 15
	hero.ResiDefyPct = 0
	hero.ResiCritical = 20
	hero.ResiCriticalPct = 0

	_, tp := newC1Fight(c1SkillGetter{}, hero)
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{
		ID: 99001, Name: "B1", ResiDefyBonus: 5, ResiCritBonus: 10,
	}, 2, hero))
	eff := tp.effective(hero)
	if eff.ResiDefyPct != 20 || eff.ResiCriticalPct != 30 {
		t.Fatalf("effective ResiDefyPct/ResiCriticalPct = %.0f/%.0f, want 20/30", eff.ResiDefyPct, eff.ResiCriticalPct)
	}

	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{
		ID: 99002, Name: "B2", ResiDefyBonus: 3, ResiCritBonus: 4,
	}, 2, hero))
	eff2 := tp.effective(hero)
	if eff2.ResiDefyPct != 23 || eff2.ResiCriticalPct != 34 {
		t.Fatalf("stacked ResiDefyPct/ResiCriticalPct = %.0f/%.0f, want 23/34", eff2.ResiDefyPct, eff2.ResiCriticalPct)
	}

	hero.ResiDefyPct = 12
	hero.ResiCriticalPct = 8
	eff3 := tp.effective(hero)
	if eff3.ResiDefyPct != 20 || eff3.ResiCriticalPct != 22 {
		t.Fatalf("existing pct ResiDefyPct/ResiCriticalPct = %.0f/%.0f, want 20/22", eff3.ResiDefyPct, eff3.ResiCriticalPct)
	}
}
