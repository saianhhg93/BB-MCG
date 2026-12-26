// FIX_76: the turn rules of the fairy's active skills: the place of the round, how long the buff lasts and what happens
// when the owner's attack hits.
package combat

import "testing"

func fix76Turn(tp *TurnProcessor, b *Battle, hero *Participant, round int) []*BattleAction {
	b.CurrentRound = round
	actions, _ := tp.beginActorTurn(hero)
	return actions
}

func TestFIX76_PlaceOfTheRoundAndDuration(t *testing.T) {
	b, hero, _ := newFix74Arena(1, 100000)
	tp := newFixedTP(b, nil, 0.5)
	attack := &BuffSpec{ID: 2732, HasIcon: true, Percent: true, Props: []BuffProp{{ID: propAttack, Value: 50}}}
	hero.FairySkills = []*FairySkill{nil, {SkillID: 6236, Buff: attack, Rounds: 2, Chance: 100}, nil, nil, nil}
	for round := 1; round <= 9; round++ {
		actions := fix76Turn(tp, b, hero, round)
		want := 200
		if round == 2 || round == 3 || round == 7 || round == 8 {
			want = 300
		}
		if got := tp.effective(hero).Attack; got != want {
			t.Errorf("round %d: attack %d, want %d", round, got, want)
		}
		shown := false
		for _, action := range actions {
			if _, ok := action.SourceState["buffAdd"]; ok {
				shown = true
			}
		}
		if shown != (round == 2 || round == 7) {
			t.Errorf("round %d: buff shown %v", round, shown)
		}
	}
	if hero.Attack != 200 {
		t.Fatal("the buff changed the owner itself")
	}
}

func TestFIX76_StunnedOwnerGetsNoFairySkill(t *testing.T) {
	b, hero, _ := newFix74Arena(1, 1000)
	tp := newFixedTP(b, nil, 0.5)
	hero.FairySkills = []*FairySkill{{Buff: &BuffSpec{ID: 2732, Props: []BuffProp{{ID: propAttack, Value: 50}}}, Rounds: 2, Chance: 100}}
	tp.statusManager.AddEffect(hero.ID, NewStatusEffect(StatusDizzy, 2, 0, "e1"))
	fix76Turn(tp, b, hero, 1)
	if len(tp.statusManager.buffs(hero.ID)) != 0 {
		t.Fatal("cast while stunned")
	}
}

func TestFIX76_HolySongHealsEveryRound(t *testing.T) {
	b, hero, _ := newFix74Arena(1, 1000)
	tp := newFixedTP(b, nil, 0.5)
	hero.CurrentHP = 1000
	hero.FairySkills = []*FairySkill{{Buff: &BuffSpec{ID: 2723, HasIcon: true, TickAttackMult: 0.3}, Rounds: 2, Chance: 100}, nil, nil, nil, nil}
	for round, want := range []int{1060, 1120, 1120} {
		fix76Turn(tp, b, hero, round+1)
		if hero.CurrentHP != want {
			t.Fatalf("round %d: %d hp, want %d", round+1, hero.CurrentHP, want)
		}
	}
}

func fix76Hit(hero, target *Participant, damage int) *BattleAction {
	return &BattleAction{ActorID: hero.ID, TargetID: target.ID, ActionType: ActionTypeAttack, Damage: damage}
}

func TestFIX76_HitEffectsRollOnceOnTheFirstBlow(t *testing.T) {
	b, hero, foes := newFix74Arena(3, 100000)
	tp := newFixedTP(b, nil, 0.5)
	poison := &BuffSpec{ID: 2774, HasIcon: true, Status: StatusPoison, Harmful: true}
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 2747, OnHit: &OnHitEffect{Chance: 70, Buff: poison, Rounds: 2, DamageTick: 10}}, 2, hero))
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 2771, OnHit: &OnHitEffect{Chance: 100, LifestealPct: 10}}, 2, hero))
	hero.CurrentHP = 1000
	miss := fix76Hit(hero, foes[2], 700)
	miss.IsMiss = true
	after := tp.onHitEffects(hero, []*BattleAction{fix76Hit(hero, foes[0], 1000), fix76Hit(hero, foes[0], 9000), fix76Hit(hero, foes[1], 2000), miss})
	if hero.CurrentHP != 2200 || len(after) != 2 {
		t.Fatalf("life from 12000 damage: %d hp, %d actions", hero.CurrentHP, len(after))
	}
	poisoned := 0
	for i, foe := range foes {
		for _, effect := range tp.statusManager.buffs(foe.ID) {
			poisoned++
			if want := []int{-100, -200, 0}[i]; effect.TickHP != want {
				t.Fatalf("%s ticks %d, want %d", foe.ID, effect.TickHP, want)
			}
		}
	}
	if poisoned != 1 {
		t.Fatalf("%d targets poisoned", poisoned)
	}
	if got := tp.onHitEffects(hero, []*BattleAction{miss}); got != nil {
		t.Fatal("a miss triggers")
	}
	b2, hero2, foes2 := newFix74Arena(1, 1000)
	low := newFixedTP(b2, nil, 0.75)
	low.statusManager.AddEffect(hero2.ID, newBuffEffect(&BuffSpec{ID: 2747, OnHit: &OnHitEffect{Chance: 70, Buff: poison, Rounds: 2}}, 2, hero2))
	low.onHitEffects(hero2, []*BattleAction{fix76Hit(hero2, foes2[0], 10)})
	if len(low.statusManager.buffs(foes2[0].ID)) != 0 {
		t.Fatal("a roll of 75 lands at 70%")
	}
}

func TestFIX76_CheerGrowsWithLostHP(t *testing.T) {
	b, hero, _ := newFix74Arena(1, 1000)
	tp := newFixedTP(b, nil, 0.5)
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 2761, LostHPStep: 20, AttackPerLostHP: 5}, 2, hero))
	for hp, want := range map[int]int{5000: 200, 4001: 200, 4000: 210, 2000: 230, 1: 240} {
		hero.CurrentHP = hp
		if got := tp.effective(hero); got.Attack != want || got.MagicAttack != want {
			t.Errorf("%d hp: attack %d, want %d", hp, got.Attack, want)
		}
	}
}

func TestFIX76_AttackCarriesTheEffectToTheReplay(t *testing.T) {
	b, hero, foes := newFix74Arena(1, 100000)
	tp := newFixedTP(b, nil, 0.5)
	cut := &BuffSpec{ID: 2777, HasIcon: true, Percent: true, Harmful: true, Props: []BuffProp{{ID: propDefense, Value: -10}}}
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 2744, OnHit: &OnHitEffect{Chance: 100, Buff: cut, Rounds: 2}}, 2, hero))
	actions := tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: foes[0].ID, ActionType: ClientActionAttack})
	last := actions[len(actions)-1]
	if last.ActorID != foes[0].ID || last.SourceState["buffAdd"] == nil {
		t.Fatalf("%+v", last)
	}
}
