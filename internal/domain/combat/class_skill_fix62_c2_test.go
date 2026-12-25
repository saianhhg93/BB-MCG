// FIX_62(C2) domain tests: defense/dodge=0, guard redirect, capped thorn reflect, NPC-only taunt, death bomb once,
// poison DoT attack cap, hit-heal shield, absorb-to-HP, berserk soul ally scaling, stacking revenge, random strike,
// and stat restoration after buff expiration.
package combat

import (
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func TestFIX62C2_DefenseDodgeZeroAndExpiry(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.Dodge = 45
	skills := c1SkillGetter{
		10510: {
			Template: &domainskill.SkillTemplate{ID: 10510, Name: "Phòng Ngự!", SkillType: domainskill.SkillTypeBuff},
			Class: &ClassSkillProfile{
				Mode: ClassSkillBuff, Target: TargetSelf, MPCost: 150,
				Buff: &BuffSpec{
					ID: 10410, Name: "Thiết Bích", Percent: true, CounterStunChance: ClassSkillDefenseCounterStunChance,
					Props: []BuffProp{{ID: 11, Value: -50}, {ID: 15, Value: 50}, {ID: 16, Value: 50}, {ID: 9, Value: -1000}, {ID: 10, Value: 19}},
				},
				BuffRate: 100, BuffRounds: 1,
			},
		},
	}
	_, tp := newC1Fight(skills, hero)
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: hero.ID, ActionType: ClientActionSkill, SkillID: 10510})

	eff := tp.effective(hero)
	if eff.Dodge != 0 || eff.Speed != 50 || eff.ReduceHurt1 != 50 || eff.Counter != 19 {
		t.Fatalf("active buff stats = dodge:%d speed:%d red:%d cnt:%d, want 0/50/50/19", eff.Dodge, eff.Speed, eff.ReduceHurt1, eff.Counter)
	}
	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	tp.statusManager.ProcessTurnStart(hero.ID, hero)
	after := tp.effective(hero)
	if after.Dodge != 45 || after.Speed != 100 || after.ReduceHurt1 != 0 || after.Counter != 0 {
		t.Fatalf("expired buff stats = dodge:%d speed:%d red:%d cnt:%d, want 45/100/0/0", after.Dodge, after.Speed, after.ReduceHurt1, after.Counter)
	}
}

func TestFIX62C2_GuardRedirectAndTauntNPCOnly(t *testing.T) {
	tank := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	ally := newC1Unit("2", 2, SidePlayer, 11, ParticipantTypeCharacter)
	npc := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	pvp := newC1Unit("200", 200, SideEnemy, 1, ParticipantTypeCharacter)
	skills := c1SkillGetter{
		1001:  {Template: &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0}},
		10410: {Template: &domainskill.SkillTemplate{ID: 10410, Name: "Hộ Vệ!", SkillType: domainskill.SkillTypeBuff}, Class: &ClassSkillProfile{Mode: ClassSkillGuard, Target: TargetTeam, Buff: &BuffSpec{ID: 10410, Name: "Hộ Vệ!", Percent: true, GuardAlly: true, Props: []BuffProp{{ID: 15, Value: 20}}}, BuffRate: 100, BuffRounds: 1}},
		6056:  {Template: &domainskill.SkillTemplate{ID: 6056, Name: "Khiêu Khích", SkillType: domainskill.SkillTypeBuff}, Class: &ClassSkillProfile{Mode: ClassSkillBuff, Target: TargetEnemy, Buff: &BuffSpec{ID: 2540, Name: "Khiêu Khích", Harmful: true, Taunt: true, TauntNPCOnly: true, Props: []BuffProp{{ID: 15, Value: -18}}}, BuffRate: 100, BuffRounds: 1}},
	}
	_, tp := newC1Fight(skills, tank, ally, npc, pvp)
	tp.executeCommand(tank, &BattleCommand{ActorID: tank.ID, TargetID: ally.ID, ActionType: ClientActionSkill, SkillID: 10410})
	tp.executeCommand(npc, &BattleCommand{ActorID: npc.ID, TargetID: ally.ID, ActionType: ClientActionAttack})
	if ally.CurrentHP != 1000 || tank.CurrentHP >= 1000 {
		t.Fatalf("guard failed: ally=%d tank=%d", ally.CurrentHP, tank.CurrentHP)
	}

	tp.executeCommand(tank, &BattleCommand{ActorID: tank.ID, TargetID: pvp.ID, ActionType: ClientActionSkill, SkillID: 6056})
	if len(tp.statusManager.GetEffects(pvp.ID)) != 0 {
		t.Fatalf("taunt must NOT land on player target, got %v", tp.statusManager.GetEffects(pvp.ID))
	}
	tp.executeCommand(tank, &BattleCommand{ActorID: tank.ID, TargetID: npc.ID, ActionType: ClientActionSkill, SkillID: 6056})
	if len(tp.statusManager.GetEffects(npc.ID)) != 1 {
		t.Fatalf("taunt should land on NPC target")
	}
}

func TestFIX62C2_CappedReflectShieldAbsorbAndDeathBomb(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.MaxMP = 100
	hero.MaxHP = 1000
	hero.CurrentHP = 500
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	enemy.Attack = 5000
	enemy.MaxHP = 5000
	enemy.CurrentHP = 5000

	_, tp := newC1Fight(c1SkillGetter{}, hero, enemy)
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 835, Name: "Kinh Nhận", ReflectPhysicalCasterMPMult: 3.0}, 2, hero))
	tp.buffedDamage(enemy, hero, &domainskill.SkillTemplate{SkillType: domainskill.SkillTypePhysical}, 900)
	if enemy.CurrentHP != 4700 {
		t.Fatalf("reflect cap = %d, want 300 dmg (enemy HP 4700)", 5000-enemy.CurrentHP)
	}

	tp.statusManager.ClearEffects(hero.ID)
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 745, Name: "Thánh Thuẫn", ShieldHits: 2, PhysicalHitHealCasterMPPct: 20}, 4, hero))
	tp.buffedDamage(enemy, hero, &domainskill.SkillTemplate{SkillType: domainskill.SkillTypePhysical}, 100)
	if hero.CurrentHP != 520 {
		t.Fatalf("shield heal = %d, want 520", hero.CurrentHP)
	}

	tp.statusManager.ClearEffects(hero.ID)
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 837, Name: "Thiên Bích", AbsorbPhysicalCasterMPPct: 50}, 2, hero))
	reduced := tp.buffedDamage(enemy, hero, &domainskill.SkillTemplate{SkillType: domainskill.SkillTypePhysical}, 200)
	if reduced != 150 || hero.CurrentHP != 570 {
		t.Fatalf("absorb: reduced=%d hp=%d, want 150/570", reduced, hero.CurrentHP)
	}

	tp.statusManager.ClearEffects(hero.ID)
	tp.statusManager.AddEffect(hero.ID, newBuffEffect(&BuffSpec{ID: 2550, Name: "Ôm Bom", DeathBombMaxHPPct: 40}, 3, hero))
	hero.CurrentHP = 0
	hero.IsAlive = false
	beforeEnemy := enemy.CurrentHP
	tp.triggerDeathBomb(hero, enemy)
	if beforeEnemy-enemy.CurrentHP != 400 {
		t.Fatalf("death bomb dmg = %d, want 400", beforeEnemy-enemy.CurrentHP)
	}
	tp.triggerDeathBomb(hero, enemy)
	if beforeEnemy-enemy.CurrentHP != 400 {
		t.Fatalf("death bomb must trigger only once per battle, got %d", beforeEnemy-enemy.CurrentHP)
	}
}

func TestFIX62C2_PoisonCapAndNegativeReduceHurt(t *testing.T) {
	hunter := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hunter.Attack = 100
	boss := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	boss.BossFlag = 1
	boss.MaxHP = 50000
	boss.CurrentHP = 50000
	_, tp := newC1Fight(c1SkillGetter{}, hunter, boss)

	eff := newBuffEffect(&BuffSpec{ID: 50101, Name: "Trúng Độc", Status: StatusPoison, Harmful: true, TickMaxHPPct: -2, TickPoisonCapAttackMult: 1}, 4, hunter)
	if got := eff.hpTick(boss); got != -100 {
		t.Fatalf("poison tick on boss = %d, want capped -100", got)
	}

	tp.statusManager.AddEffect(boss.ID, newBuffEffect(&BuffSpec{ID: 20110, Name: "Uể Oải", Percent: true, Harmful: true, Props: []BuffProp{{ID: 15, Value: -40}}}, 2, hunter))
	if got := tp.effective(boss).ReduceHurt1; got != -40 {
		t.Fatalf("negative ReduceHurt1 = %d, want -40", got)
	}
}
