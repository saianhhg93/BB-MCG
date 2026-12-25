// FIX_62(C1) tests for character class skill execution: cleanse, revive, heal+cleanse, pet sacrifice buff,
// MP drain without caster gain (Q3), HP-cost skills, and strict isolation from creatures/pets/artifacts.
package combat

import (
	"math/rand"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

type c1SkillGetter map[int]*SkillInfo

func (g c1SkillGetter) GetSkillInfo(id int) *SkillInfo { return g[id] }
func (g c1SkillGetter) GetCreatureSkillIDs(int) []int  { return nil }

func newC1Fight(skills c1SkillGetter, parts ...*Participant) (*Battle, *TurnProcessor) {
	b := NewBattle(BattleTypePVE, 1)
	b.CurrentRound = 1
	for _, p := range parts {
		b.AddParticipant(p)
	}
	tp := NewTurnProcessor(b, skills)
	tp.rng = rand.New(rand.NewSource(1))
	return b, tp
}

func newC1Unit(id string, entityID int64, side Side, pos int, et ParticipantType) *Participant {
	p := NewParticipant(id, id, side, et == ParticipantTypeCreature)
	p.EntityID = entityID
	p.EntityType = et
	p.Position = pos
	p.Level = 60
	p.MaxHP = 1000
	p.CurrentHP = 1000
	p.MaxMP = 1000
	p.CurrentMP = 1000
	p.MaxSP = 150
	p.CurrentSP = 100
	p.Attack = 200
	p.MagicAttack = 200
	p.Defense = 50
	p.MagicDefense = 50
	p.Speed = 100
	p.Hit = 200
	p.IsAlive = true
	return p
}

func TestFIX62C1_CleanseAndElementalCleanse(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	ally := newC1Unit("2", 2, SidePlayer, 11, ParticipantTypeCharacter)
	skills := c1SkillGetter{
		30503: {
			Template: &domainskill.SkillTemplate{ID: 30503, Name: "Thần Thánh Tịnh Hóa!", SkillType: domainskill.SkillTypeBuff},
			Class: &ClassSkillProfile{
				Mode: ClassSkillCleanse, Target: TargetTeam, MPCost: 400, CleanseChance: 100, CleanseLimit: 0,
				Buff: &BuffSpec{ID: 30303, Name: "Chăm Sóc", HasIcon: true, Props: []BuffProp{{ID: 58, Value: 3}}}, BuffRate: 100, BuffRounds: 2,
			},
		},
		6156: {
			Template: &domainskill.SkillTemplate{ID: 6156, Name: "Nguyên Tố Tịnh Hóa", SkillType: domainskill.SkillTypeBuff},
			Class: &ClassSkillProfile{
				Mode: ClassSkillBuff, Target: TargetTeam, MPCost: 100,
				Buff: &BuffSpec{ID: 2640, Name: "Nguyên Tố Tịnh Hóa", HasIcon: true, CleansePerTurn: 100}, BuffRate: 100, BuffRounds: 4,
			},
		},
	}
	_, tp := newC1Fight(skills, hero, ally)
	tp.statusManager.AddEffect(ally.ID, NewStatusEffect(StatusPoison, 3, 0, "e1"))
	tp.statusManager.AddEffect(ally.ID, NewStatusEffect(StatusStone, 3, 0, "e1"))

	actions := tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: ally.ID, ActionType: ClientActionSkill, SkillID: 30503})
	if tp.statusManager.HasEffect(ally.ID, StatusPoison) || tp.statusManager.HasEffect(ally.ID, StatusStone) {
		t.Fatalf("expected all harmful debuffs cleansed, remaining: %v", tp.statusManager.GetEffects(ally.ID))
	}
	if tp.statusManager.propTotal(ally.ID, propResistDebuff) != 3 {
		t.Fatalf("resist debuff = %v, want 3", tp.statusManager.propTotal(ally.ID, propResistDebuff))
	}
	if len(actions) < 2 {
		t.Fatalf("expected opener + state + turnback, got %d", len(actions))
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: ally.ID, ActionType: ClientActionSkill, SkillID: 6156})
	tp.statusManager.AddEffect(ally.ID, NewStatusEffect(StatusPoison, 3, 0, "e1"))
	_, _ = tp.beginActorTurn(ally)
	if tp.statusManager.HasEffect(ally.ID, StatusPoison) {
		t.Fatalf("expected Elemental Cleanse to remove poison on turn start")
	}
}

func TestFIX62C1_SurgeCleanseWeights(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	ally := newC1Unit("2", 2, SidePlayer, 11, ParticipantTypeCharacter)
	skills := c1SkillGetter{
		6076: {
			Template: &domainskill.SkillTemplate{ID: 6076, Name: "Nguyên Quang Dũng Động", SkillType: domainskill.SkillTypeBuff},
			Class: &ClassSkillProfile{
				Mode: ClassSkillCleanse, Target: TargetTeam, MPCost: 100, CleanseCountWeights: [3]float64{0, 0, 100},
			},
		},
	}
	_, tp := newC1Fight(skills, hero, ally)
	tp.statusManager.AddEffect(ally.ID, NewStatusEffect(StatusPoison, 3, 0, "e1"))
	tp.statusManager.AddEffect(ally.ID, NewStatusEffect(StatusStone, 3, 0, "e1"))
	tp.statusManager.AddEffect(ally.ID, NewStatusEffect(StatusIce, 3, 0, "e1"))

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: ally.ID, ActionType: ClientActionSkill, SkillID: 6076})
	if got := len(tp.statusManager.GetEffects(ally.ID)); got != 0 {
		t.Fatalf("remaining debuffs = %d, want 0", got)
	}
}

func TestFIX62C1_ReviveAllyAndPet(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	ally := newC1Unit("2", 2, SidePlayer, 11, ParticipantTypeCharacter)
	ally.IsAlive = false
	ally.CurrentHP = 0
	pet := newC1Unit("pet_9", 9, SidePlayer, 15, ParticipantTypePet)
	pet.OwnerID = 1
	pet.IsAlive = false
	pet.CurrentHP = 0

	skills := c1SkillGetter{
		30610: {
			Template: &domainskill.SkillTemplate{ID: 30610, Name: "Phục Sinh Thuật!", SkillType: domainskill.SkillTypeHeal},
			Class: &ClassSkillProfile{
				Mode: ClassSkillRevive, Target: TargetTeam, MPCost: 100, ReviveHPPct: 80,
				Buff: &BuffSpec{ID: 30401, Name: "Chuộc Tội", Percent: true, HasIcon: true, Props: []BuffProp{{ID: 15, Value: 30}, {ID: 16, Value: 30}}}, BuffRate: 100, BuffRounds: 1,
			},
		},
		50410: {
			Template: &domainskill.SkillTemplate{ID: 50410, Name: "Kích Tâm Thuật!", SkillType: domainskill.SkillTypeHeal},
			Class: &ClassSkillProfile{
				Mode: ClassSkillRevive, Target: TargetSelfPet, MPCost: 100, ReviveHPPct: 55,
				Buff: &BuffSpec{ID: 50201, Name: "Khích lệ", Percent: true, HasIcon: true, Props: []BuffProp{{ID: 15, Value: 30}, {ID: 16, Value: 30}}}, BuffRate: 100, BuffRounds: 1,
			},
		},
	}
	_, tp := newC1Fight(skills, hero, ally, pet)
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: ally.ID, ActionType: ClientActionSkill, SkillID: 30610})
	if !ally.IsAlive || ally.CurrentHP != 800 {
		t.Fatalf("ally revive: alive=%v hp=%d, want alive=true hp=800", ally.IsAlive, ally.CurrentHP)
	}
	if tp.statusManager.propTotal(ally.ID, propReducePhysical) != 30 {
		t.Fatalf("ally reduce physical = %v, want 30", tp.statusManager.propTotal(ally.ID, propReducePhysical))
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: pet.ID, ActionType: ClientActionSkill, SkillID: 50410})
	if !pet.IsAlive || pet.CurrentHP != 550 {
		t.Fatalf("pet revive: alive=%v hp=%d, want alive=true hp=550", pet.IsAlive, pet.CurrentHP)
	}
	if tp.statusManager.propTotal(pet.ID, propReducePhysical) != 30 {
		t.Fatalf("pet reduce physical = %v, want 30", tp.statusManager.propTotal(pet.ID, propReducePhysical))
	}
}

func TestFIX62C1_PetHealCleanseAndSacrificeBuff(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	pet := newC1Unit("pet_9", 9, SidePlayer, 15, ParticipantTypePet)
	pet.OwnerID = 1
	pet.CurrentHP = 500
	skills := c1SkillGetter{
		50210: {
			Template: &domainskill.SkillTemplate{ID: 50210, Name: "Khẩn Cấp Bao Trát!", SkillType: domainskill.SkillTypeHeal},
			Class: &ClassSkillProfile{
				Mode: ClassSkillHealCleanse, Target: TargetSelfPet, MPCost: 100, HealMaxHPPct: 50, CleanseChance: 100, CleanseLimit: 1,
			},
		},
		3426: {
			Template: &domainskill.SkillTemplate{ID: 3426, Name: "Tấn Tiệp Thủ Hộ", SkillType: domainskill.SkillTypeBuff},
			Class: &ClassSkillProfile{
				Mode: ClassSkillBuff, Target: TargetSelfPet, MPCost: 75, TargetSacrificeMaxHPPct: 30,
				Buff: &BuffSpec{ID: 839, Name: "Đấu Chí Ngang Dương", Percent: true, HasIcon: true, Props: []BuffProp{{ID: 11, Value: 50}, {ID: 4, Value: 100}, {ID: 15, Value: 30}}}, BuffRate: 100, BuffRounds: 3,
			},
		},
	}
	_, tp := newC1Fight(skills, hero, pet)
	tp.statusManager.AddEffect(pet.ID, NewStatusEffect(StatusPoison, 3, 0, "e1"))
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: pet.ID, ActionType: ClientActionSkill, SkillID: 50210})
	if pet.CurrentHP != 1000 || tp.statusManager.HasEffect(pet.ID, StatusPoison) {
		t.Fatalf("pet heal+cleanse: hp=%d effects=%v", pet.CurrentHP, tp.statusManager.GetEffects(pet.ID))
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: pet.ID, ActionType: ClientActionSkill, SkillID: 3426})
	if pet.CurrentHP != 700 {
		t.Fatalf("pet HP after 30%% sacrifice = %d, want 700", pet.CurrentHP)
	}
	if tp.statusManager.propTotal(pet.ID, propAttack) != 100 {
		t.Fatalf("pet attack buff = %v, want 100", tp.statusManager.propTotal(pet.ID, propAttack))
	}
	if tp.statusManager.HasEffect(pet.ID, StatusRebellion) {
		t.Fatalf("pet must NOT receive StatusRebellion")
	}
}

func TestFIX62C1_DrainMPNoCasterGainAndHPCost(t *testing.T) {
	hero := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	enemy := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	skills := c1SkillGetter{
		1001: {Template: &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0}},
		2012: {
			Template: &domainskill.SkillTemplate{ID: 2012, Name: "Khinh Nhu Chi Âm", SkillType: domainskill.SkillTypeDebuff},
			Class: &ClassSkillProfile{
				Mode: ClassSkillDrainMP, Target: TargetEnemy, MPCost: 0.05,
				DrainTargetMPPct: 5, DrainCasterMPPct: 3, DrainKeepTargetMPPct: 7,
			},
		},
		1746: {
			Template:     &domainskill.SkillTemplate{ID: 1746, Name: "Xung Kích", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0},
			CombatTarget: TargetEnemy,
			Class:        &ClassSkillProfile{Mode: ClassSkillDamageWithHPCost, HPCost: 0.10},
		},
	}
	_, tp := newC1Fight(skills, hero, enemy)
	actions := tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 2012})
	if hero.CurrentMP != 950 {
		t.Fatalf("caster MP = %d, want 950 (5%% cost, NO MP gained from drain)", hero.CurrentMP)
	}
	if enemy.CurrentMP >= 1000 {
		t.Fatalf("enemy MP = %d, want reduced below 1000", enemy.CurrentMP)
	}
	for _, a := range actions {
		if _, hasRMp := a.SourceState["rMp"]; hasRMp {
			t.Fatalf("unexpected rMp on caster: %#v", a.SourceState)
		}
	}

	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1746})
	if hero.CurrentHP != 900 {
		t.Fatalf("caster HP after 10%% HP cost = %d, want 900", hero.CurrentHP)
	}
	hero.CurrentHP = 100
	tp.executeCommand(hero, &BattleCommand{ActorID: hero.ID, TargetID: enemy.ID, ActionType: ClientActionSkill, SkillID: 1746})
	if hero.CurrentHP != 100 {
		t.Fatalf("insufficient HP should fallback to basic attack without deducting HP, got %d", hero.CurrentHP)
	}
}

func TestFIX62C1_CreatureAndPetIgnoreClassProfile(t *testing.T) {
	creature := newC1Unit("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	pet := newC1Unit("pet_9", 9, SidePlayer, 15, ParticipantTypePet)
	player := newC1Unit("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	skills := c1SkillGetter{
		1746: {
			Template:     &domainskill.SkillTemplate{ID: 1746, Name: "Xung Kích", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0},
			CombatTarget: TargetEnemy,
			Class:        &ClassSkillProfile{Mode: ClassSkillDamageWithHPCost, HPCost: 0.10},
		},
	}
	_, tp := newC1Fight(skills, creature, pet, player)
	tp.executeCommand(creature, &BattleCommand{ActorID: creature.ID, TargetID: player.ID, ActionType: ClientActionSkill, SkillID: 1746})
	if creature.CurrentHP != 1000 {
		t.Fatalf("creature should ignore ClassSkillProfile, HP=%d", creature.CurrentHP)
	}
	tp.executeCommand(pet, &BattleCommand{ActorID: pet.ID, TargetID: creature.ID, ActionType: ClientActionSkill, SkillID: 1746})
	if pet.CurrentHP != 1000 {
		t.Fatalf("pet should ignore ClassSkillProfile, HP=%d", pet.CurrentHP)
	}
}
