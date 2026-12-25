// FIX_62 Batch 2 revision tests: R2 (Hồng Liên ramp across new TurnProcessors), R4 (Khiêu Khích reduces NPC outgoing dmg),
// R5.1 (GuardTargetID/TickCap refresh), R5.2 (DeathBomb on DoT/combo/counter/reflect death once), and R5.3 (Blood Revenge stacking).
package combat

import (
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func TestFIX62B2_R2_HongLienRampPersistsAcrossNewTurnProcessors(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.Attack = 1000
	hero.MaxMP = 5000
	hero.CurrentMP = 5000
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	enemy.MaxHP = 100000
	enemy.CurrentHP = 100000
	enemy.Defense = 0

	skills := c1SkillGetter{
		6096: {
			Template: &domainskill.SkillTemplate{ID: 6096, Name: "Hồng Liên Xung Trảm", SkillType: domainskill.SkillTypePhysical, Multiplier: 0.80},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, RampBaseMult: 0.80, RampStepMult: 0.40},
		},
	}
	b := NewBattle(BattleTypePVE, 1)
	b.AddParticipant(hero)
	b.AddParticipant(enemy)
	b.Start()

	damages := make([]int, 0, 4)
	for round := 0; round < 4; round++ {
		before := enemy.CurrentHP
		tp := NewTurnProcessor(b, skills)
		tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 6096})
		damages = append(damages, before-enemy.CurrentHP)
	}
	if hero.SkillRampCounts[6096] != 4 {
		t.Fatalf("SkillRampCounts[6096] = %d, want 4", hero.SkillRampCounts[6096])
	}
	if !(damages[0] < damages[1] && damages[1] < damages[2] && damages[2] < damages[3]) {
		t.Fatalf("expected strictly increasing ramp damages across fresh TurnProcessors, got %v", damages)
	}
	if float64(damages[3]) < float64(damages[0])*1.9 {
		t.Fatalf("round 4 damage (%d) should be ~2.5x round 1 (%d), got %v", damages[3], damages[0], damages)
	}
}

func TestFIX62B2_R4_TauntReducesNPCOutgoingDamageNotIncoming(t *testing.T) {
	tank := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	tank.Defense = 0
	npc := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	npc.Attack = 500
	npc.Defense = 0
	npc.MaxHP = 5000
	npc.CurrentHP = 5000

	_, tp := newC1Fight(c1SkillGetter{}, tank, npc)
	phys := &domainskill.SkillTemplate{SkillType: domainskill.SkillTypePhysical}

	baseOut := tp.buffedDamage(npc, tank, phys, 1000)
	baseIn := tp.buffedDamage(tank, npc, phys, 1000)

	tp.statusManager.AddEffect(npc.ID, newBuffEffect(&BuffSpec{
		ID: 2540, Name: "Khiêu Khích", Harmful: true, Taunt: true, TauntNPCOnly: true, DamageDealtPct: -18,
	}, 1, tank))

	tauntedOut := tp.buffedDamage(npc, tank, phys, 1000)
	tauntedIn := tp.buffedDamage(tank, npc, phys, 1000)
	if tauntedOut != 820 {
		t.Fatalf("taunted NPC outgoing dmg = %d, want 820 (base %d)", tauntedOut, baseOut)
	}
	if tauntedIn != baseIn {
		t.Fatalf("taunted NPC incoming dmg changed: got %d, want %d", tauntedIn, baseIn)
	}
	redirected := tp.tauntedCommand(npc, &BattleCommand{ActorID: npc.ID, TargetID: "other", ActionType: ClientActionAttack})
	if redirected.TargetID != tank.ID {
		t.Fatalf("taunted NPC target = %s, want %s", redirected.TargetID, tank.ID)
	}
}

func TestFIX62B2_R5_1_GuardRefreshSwitchesTargetAndUpdatesTickCap(t *testing.T) {
	tank := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	allyA := newC1Unit("2", 2, SidePlayer, 11, ParticipantTypeCharacter)
	allyB := newC1Unit("3", 3, SidePlayer, 12, ParticipantTypeCharacter)
	npc := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	skills := c1SkillGetter{
		1001:  {Template: &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0}},
		10410: {Template: &domainskill.SkillTemplate{ID: 10410, Name: "Hộ Vệ!", SkillType: domainskill.SkillTypeBuff}, Class: &ClassSkillProfile{Mode: ClassSkillGuard, Target: TargetTeam, Buff: &BuffSpec{ID: 10410, Name: "Hộ Vệ!", Percent: true, GuardAlly: true}, BuffRate: 100, BuffRounds: 2}},
	}
	_, tp := newC1Fight(skills, tank, allyA, allyB, npc)

	tp.executeCommand(tank, &BattleCommand{ActorID: tank.ID, TargetID: allyA.ID, ActionType: ClientActionSkill, SkillID: 10410})
	tp.executeCommand(tank, &BattleCommand{ActorID: tank.ID, TargetID: allyB.ID, ActionType: ClientActionSkill, SkillID: 10410})

	tp.executeCommand(npc, &BattleCommand{ActorID: npc.ID, TargetID: allyB.ID, ActionType: ClientActionAttack})
	if allyB.CurrentHP != 1000 || tank.CurrentHP >= 1000 {
		t.Fatalf("guard switch to allyB failed: allyB=%d tank=%d", allyB.CurrentHP, tank.CurrentHP)
	}
	tankAfterB := tank.CurrentHP
	tp.executeCommand(npc, &BattleCommand{ActorID: npc.ID, TargetID: allyA.ID, ActionType: ClientActionAttack})
	if allyA.CurrentHP >= 1000 || tank.CurrentHP != tankAfterB {
		t.Fatalf("allyA should no longer be guarded after switching to allyB: allyA=%d tank=%d (was %d)", allyA.CurrentHP, tank.CurrentHP, tankAfterB)
	}

	e1 := newBuffEffect(&BuffSpec{ID: 50101, Name: "Độc", Status: StatusPoison, Harmful: true, TickMaxHPPct: -10, TickPoisonCapAttackMult: 1}, 3, tank)
	e2 := newBuffEffect(&BuffSpec{ID: 50101, Name: "Độc", Status: StatusPoison, Harmful: true, TickMaxHPPct: -10, TickPoisonCapAttackMult: 3}, 3, tank)
	tp.statusManager.AddEffect(npc.ID, e1)
	tp.statusManager.AddEffect(npc.ID, e2)
	if got := tp.statusManager.GetEffects(npc.ID)[0].TickCap; got != e2.TickCap {
		t.Fatalf("TickCap after refresh = %d, want %d", got, e2.TickCap)
	}
}

func TestFIX62B2_R5_2_DeathBombTriggersOnDoTComboCounterAndReflectOnce(t *testing.T) {
	t.Run("DoT death", func(t *testing.T) {
		bomber := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		bomber.MaxHP = 1000
		bomber.CurrentHP = 10
		enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
		enemy.MaxHP = 5000
		enemy.CurrentHP = 5000
		_, tp := newC1Fight(c1SkillGetter{}, bomber, enemy)
		tp.statusManager.AddEffect(bomber.ID, newBuffEffect(&BuffSpec{ID: 2550, Name: "Ôm Bom", DeathBombMaxHPPct: 40}, 3, bomber))
		tp.statusManager.AddEffect(bomber.ID, NewStatusEffect(StatusPoison, 2, 0, enemy.ID))

		actions, canAct := tp.beginActorTurn(bomber)
		if canAct || bomber.IsAlive {
			t.Fatalf("expected bomber dead from DoT")
		}
		if 5000-enemy.CurrentHP != 400 {
			t.Fatalf("DoT death bomb dmg = %d, want 400 (actions=%d)", 5000-enemy.CurrentHP, len(actions))
		}
	})

	t.Run("Reflect death", func(t *testing.T) {
		bomber := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		bomber.MaxHP = 1000
		bomber.CurrentHP = 10
		enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
		enemy.MaxHP = 5000
		enemy.CurrentHP = 5000
		_, tp := newC1Fight(c1SkillGetter{}, bomber, enemy)
		tp.statusManager.AddEffect(bomber.ID, newBuffEffect(&BuffSpec{ID: 2550, Name: "Ôm Bom", DeathBombMaxHPPct: 40}, 3, bomber))
		tp.reflectDamage(bomber, enemy, 50)
		if 5000-enemy.CurrentHP != 400 {
			t.Fatalf("reflect death bomb dmg = %d, want 400", 5000-enemy.CurrentHP)
		}
		tp.triggerDeathBomb(bomber, enemy)
		if 5000-enemy.CurrentHP != 400 {
			t.Fatalf("death bomb must only explode once")
		}
	})

	t.Run("Combo death", func(t *testing.T) {
		attacker := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		attacker.Attack = 500
		attacker.MaxHP = 5000
		attacker.CurrentHP = 5000
		bomber := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
		bomber.MaxHP = 1000
		bomber.CurrentHP = 1
		_, tp := newC1Fight(c1SkillGetter{}, attacker, bomber)
		tp.statusManager.AddEffect(bomber.ID, newBuffEffect(&BuffSpec{ID: 2550, Name: "Ôm Bom", DeathBombMaxHPPct: 40}, 3, bomber))
		sk := &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0}
		tp.buildComboActions(attacker, bomber, sk, ActionTypeAttack, 1001, attacker.CurrentMP)
		if 5000-attacker.CurrentHP != 400 {
			t.Fatalf("combo death bomb dmg = %d, want 400", 5000-attacker.CurrentHP)
		}
	})

	t.Run("Counter death", func(t *testing.T) {
		defender := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		defender.Attack = 500
		defender.MaxHP = 5000
		defender.CurrentHP = 5000
		bomber := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
		bomber.MaxHP = 1000
		bomber.CurrentHP = 1
		_, tp := newC1Fight(c1SkillGetter{}, defender, bomber)
		tp.statusManager.AddEffect(bomber.ID, newBuffEffect(&BuffSpec{ID: 2550, Name: "Ôm Bom", DeathBombMaxHPPct: 40}, 3, bomber))
		tp.buildCounterActions(defender, bomber)
		if 5000-defender.CurrentHP != 400 {
			t.Fatalf("counter death bomb dmg = %d, want 400", 5000-defender.CurrentHP)
		}
	})
}

func TestFIX62B2_R5_3_BloodRevengeStacksExactAndCappedNoRecastOverflow(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	_, tp := newC1Fight(c1SkillGetter{}, hero, enemy)
	spec := &BuffSpec{ID: 2620, Name: "Phục Thù Đẫm Máu", StackingDamageDealtPct: 27}
	phys := &domainskill.SkillTemplate{SkillType: domainskill.SkillTypePhysical}

	tp.statusManager.AddEffect(hero.ID, newBuffEffect(spec, 3, hero))
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1000 {
		t.Fatalf("cast turn (0 stacks) = %d, want 1000", got)
	}

	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1270 {
		t.Fatalf("turn 1 (+27%%) = %d, want 1270", got)
	}

	tp.statusManager.AddEffect(hero.ID, newBuffEffect(spec, 3, hero))
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1000 {
		t.Fatalf("recast must reset stacks to 0, got %d", got)
	}

	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1270 {
		t.Fatalf("after recast turn 1 (+27%%) = %d, want 1270", got)
	}
	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1540 {
		t.Fatalf("after recast turn 2 (+54%%) = %d, want 1540", got)
	}
	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1810 {
		t.Fatalf("after recast turn 3 (+81%%) = %d, want 1810", got)
	}
	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	if got := tp.buffedDamage(hero, enemy, phys, 1000); got != 1000 {
		t.Fatalf("after expiry turn 4 = %d, want 1000", got)
	}
}
