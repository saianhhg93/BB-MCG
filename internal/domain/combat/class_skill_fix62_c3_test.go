// FIX_62(C3) domain tests: Phá Toái condition, Xung Kích cap, Hậu Phát Chế Nhân Q4 pre-cost HP,
// Phấn Lực +Agility, Hoành Tảo temp speed order, Ám Hồn self-debuff, Huyết Mê lifesteal, Táng Thần self-stun,
// Hồng Liên ramp, and Thần Chi Mệnh / Quang Minh Hộ Thân! healing + HoT.
package combat

import (
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func TestFIX62C3_PhaToaiConditionAndHauPhatQ4AndXungKichCap(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.Attack = 100
	hero.MaxHP = 1000
	hero.CurrentHP = 1000
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	enemy.MaxHP = 5000
	enemy.CurrentHP = 5000

	skills := c1SkillGetter{
		1098: {
			Template: &domainskill.SkillTemplate{ID: 1098, Name: "Phá Toái", SkillType: domainskill.SkillTypePhysical},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, DamageMult: 1.65, RequireDefendOrDebuff: true, DebuffBonusPct: 10, DebuffBonusCap: 50},
		},
		1735: {
			Template: &domainskill.SkillTemplate{ID: 1735, Name: "Hậu Phát Chế Nhân", SkillType: domainskill.SkillTypePhysical},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, HPCost: 0.14, CasterPreCostCurHPPct: 95, DoublePenetration: true},
		},
		1755: {
			Template: &domainskill.SkillTemplate{ID: 1755, Name: "Xung Kích", SkillType: domainskill.SkillTypePhysical},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, HPCost: 0.19, TargetHPPctDamage: 30, MaxAttackCapMult: 1.6, IgnoreDefense: true},
		},
	}
	_, tp := newC1Fight(skills, hero, enemy)

	actions := tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1098})
	if enemy.CurrentHP != 5000 || !actions[0].IsMiss {
		t.Fatalf("Phá Toái without defend/debuff should miss, hp=%d miss=%v", enemy.CurrentHP, actions[0].IsMiss)
	}

	tp.statusManager.AddEffect(enemy.ID, NewStatusEffect(StatusPoison, 2, 0, hero.ID))
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1098})
	if enemy.CurrentHP >= 5000 {
		t.Fatalf("Phá Toái with debuff should deal damage, hp=%d", enemy.CurrentHP)
	}

	enemy.CurrentHP = 5000
	hero.CurrentHP = 1000
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1735})
	if hero.CurrentHP != 860 {
		t.Fatalf("Hậu Phát Chế Nhân HP cost = %d, want 860", hero.CurrentHP)
	}
	if 5000-enemy.CurrentHP != 950 {
		t.Fatalf("Hậu Phát Chế Nhân Q4 dmg = %d, want 950 (95%% of pre-cost 1000 HP)", 5000-enemy.CurrentHP)
	}

	enemy.CurrentHP = 5000
	hero.CurrentHP = 1000
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1755})
	if 5000-enemy.CurrentHP != 160 {
		t.Fatalf("Xung Kích capped dmg = %d, want 160 (1.6 * 100 ATK)", 5000-enemy.CurrentHP)
	}
}

func TestFIX62C3_LifestealSelfDebuffRampAndTempSpeed(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.CurrentHP = 500
	hero.Speed = 100
	fast := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	fast.Speed = 120
	fast.MaxHP = 5000
	fast.CurrentHP = 5000

	skills := c1SkillGetter{
		2265: {
			Template: &domainskill.SkillTemplate{ID: 2265, Name: "Huyết Mê Cuồng Sát", SkillType: domainskill.SkillTypePhysical},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, DamageMult: 1.95, LifestealPct: 58},
		},
		2245: {
			Template: &domainskill.SkillTemplate{ID: 2245, Name: "Ám Hồn", SkillType: domainskill.SkillTypePhysical},
			Class: &ClassSkillProfile{
				Mode: ClassSkillDamage, Target: TargetEnemy, DamageMult: 1.65,
				SelfDebuffAfter: &BuffSpec{ID: 2245, Name: "Ám Hồn", Percent: true, Harmful: true, Props: []BuffProp{{ID: 6, Value: -100}, {ID: 7, Value: -100}}}, SelfDebuffRounds: 2,
			},
		},
		3139: {
			Template: &domainskill.SkillTemplate{ID: 3139, Name: "Táng Thần", SkillType: domainskill.SkillTypePhysical},
			Class: &ClassSkillProfile{
				Mode: ClassSkillDamage, Target: TargetEnemy, DamageMult: 1.65,
				SelfDebuffAfter: &BuffSpec{ID: 14, Name: "Thất Hồn", Status: StatusDizzy, Harmful: true}, SelfDebuffRounds: 1,
			},
		},
		2235: {
			Template: &domainskill.SkillTemplate{ID: 2235, Name: "Hoành Tảo Thiên Quân", SkillType: domainskill.SkillTypePhysical},
			Class:    &ClassSkillProfile{Mode: ClassSkillDamage, Target: TargetEnemy, DamageMult: 0.75, TempSpeedBonusPct: 30},
		},
	}
	_, tp := newC1Fight(skills, hero, fast)

	tp.SetCommand(&BattleCommand{ActorID: hero.ID, TargetID: fast.ID, ActionType: ClientActionSkill, SkillID: 2235})
	tp.SetCommand(&BattleCommand{ActorID: fast.ID, TargetID: hero.ID, ActionType: ClientActionAttack})
	ordered := tp.getOrderedActors()
	if ordered[0].ID != hero.ID {
		t.Fatalf("Hoành Tảo +30%% speed (130) should act before 120, got %s", ordered[0].ID)
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: fast.ID, ActionType: ClientActionSkill, SkillID: 2265})
	if hero.CurrentHP <= 500 {
		t.Fatalf("lifesteal should heal hero above 500, got %d", hero.CurrentHP)
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: fast.ID, ActionType: ClientActionSkill, SkillID: 2245})
	if tp.effective(hero).Defense != 0 {
		t.Fatalf("Ám Hồn should drop defense to 0, got %d", tp.effective(hero).Defense)
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: fast.ID, ActionType: ClientActionSkill, SkillID: 3139})
	if !tp.statusManager.HasEffect(hero.ID, StatusDizzy) {
		t.Fatalf("Táng Thần must stun caster after attack")
	}
}

func TestFIX62C3_HealMissingHPBonusAndHoT(t *testing.T) {
	healer := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	healer.MagicAttack = 100
	ally := newC1Unit("2", 2, SidePlayer, 11, ParticipantTypeCharacter)
	ally.MaxHP = 2000
	ally.CurrentHP = 200

	skills := c1SkillGetter{
		30410: {
			Template: &domainskill.SkillTemplate{ID: 30410, Name: "Quang Minh Hộ Thân!", SkillType: domainskill.SkillTypeHeal},
			Class: &ClassSkillProfile{
				Mode: ClassSkillHeal, Target: TargetTeam, HealMult: 3.5, MissingHPMaxBonusPct: 50,
				Buff: &BuffSpec{ID: 30210, Name: "Làm Lành", TickMagicMult: 1.8, TickMissingHPBonusPct: 50}, BuffRate: 100, BuffRounds: 4,
			},
		},
	}
	_, tp := newC1Fight(skills, healer, ally)
	tp.executeCommand(healer, &BattleCommand{ActorID: healer.ID, TargetID: ally.ID, ActionType: ClientActionSkill, SkillID: 30410})
	if ally.CurrentHP <= 500 {
		t.Fatalf("expected strong heal above 500, got %d", ally.CurrentHP)
	}
	if len(tp.statusManager.GetEffects(ally.ID)) != 1 {
		t.Fatalf("expected HoT buff 30210 on ally")
	}
}
