// FIX_74 A4 tests: per-target skillEff on heal/cleanse/revive/buff/debuff/guard/random-strike/
// pet/artifact support actions, opener cleanup, and client playback contract.
package combat

import (
	"fmt"
	"math/rand"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func newFix74SupportBattle(allyCount, enemyCount int) (*Battle, []*Participant, []*Participant) {
	b := NewBattle(BattleTypePVE, 1)
	b.Start()
	allies := make([]*Participant, 0, allyCount)
	for i := 0; i < allyCount; i++ {
		id := fmt.Sprintf("a%d", i+1)
		p := NewParticipant(id, id, SidePlayer, false)
		p.EntityType, p.EntityID, p.Position = ParticipantTypeCharacter, int64(i+1), 10+i
		p.MaxHP, p.CurrentHP, p.MaxMP, p.CurrentMP, p.MaxSP, p.CurrentSP = 1000, 700, 1000, 1000, 150, 150
		p.Attack, p.MagicAttack, p.Hit, p.Speed, p.Level, p.IsAlive = 100, 100, 9999, 100-i, 50, true
		b.AddParticipant(p)
		allies = append(allies, p)
	}
	enemies := make([]*Participant, 0, enemyCount)
	for i := 0; i < enemyCount; i++ {
		id := fmt.Sprintf("e%d", i+1)
		e := NewParticipant(id, id, SideEnemy, true)
		e.EntityType, e.EntityID, e.Position = ParticipantTypeCreature, int64(100+i), i
		e.MaxHP, e.CurrentHP, e.MaxMP, e.CurrentMP = 1000, 1000, 500, 500
		e.Level, e.Speed, e.IsAlive = 50, 10-i, true
		b.AddParticipant(e)
		enemies = append(enemies, e)
	}
	return b, allies, enemies
}

func countSkillEffOn(actions []*BattleAction, effID int) (openerCount int, perTarget map[string]int) {
	perTarget = map[string]int{}
	for _, a := range actions {
		if a == nil {
			continue
		}
		if a.ActionType == ActionTypeSkill && a.BehaviorID == 7 && a.SkillEffID == effID {
			openerCount++
		}
		if a.SourceState != nil && a.SourceState["skillEff"] == effID {
			perTarget[a.ActorID]++
		}
		if a.ActionType == ActionTypeSkill && a.BehaviorID == 0 && a.SkillEffID == effID {
			perTarget[a.TargetID]++
		}
	}
	return openerCount, perTarget
}

func TestFIX74_ThanAnKhoiPhuc4TargetsOneFullHP(t *testing.T) {
	b, allies, _ := newFix74SupportBattle(4, 1)
	allies[3].CurrentHP = allies[3].MaxHP

	sk := &domainskill.SkillTemplate{
		ID:          13051,
		Name:        "Than An Khoi Phuc",
		SkillType:   domainskill.SkillTypeHeal,
		TargetType:  domainskill.TargetTypeAllAlly,
		FrontEffID:  2080130010007,
		SkillEffID:  2080130010014,
		GlobalEffID: 2080130000433,
		GlobalEffMS: 460,
		Multiplier:  1.0,
		Range:       2,
	}
	tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13051: {
			Template:     sk,
			CombatTarget: TargetAllTeam,
			AreaSize:     4,
			Class: &ClassSkillProfile{
				Mode:     ClassSkillHeal,
				Target:   TargetAllTeam,
				HealMult: 1.0,
			},
		},
	}})
	actions := tp.executeSkill(allies[0], &BattleCommand{
		ActorID: allies[0].ID, TargetID: allies[0].ID, ActionType: ClientActionSkill, SkillID: 13051,
	})
	assertPlaybackContract(t, BuildPlaybackRounds(actions))

	openerCount, perTarget := countSkillEffOn(actions, 2080130010014)
	if openerCount != 0 {
		t.Fatalf("opener must not carry skillEff, got %d", openerCount)
	}
	total := 0
	for _, ally := range allies {
		if perTarget[ally.ID] != 1 {
			t.Fatalf("ally %s got %d skillEff, want 1", ally.ID, perTarget[ally.ID])
		}
		total += perTarget[ally.ID]
	}
	if total != 4 {
		t.Fatalf("total skillEff = %d, want 4", total)
	}
}

func TestFIX74_Debuff3EnemiesOneResists(t *testing.T) {
	b, allies, enemies := newFix74SupportBattle(1, 3)
	enemies[1].DebuffResistPct = 100

	sk := &domainskill.SkillTemplate{
		ID:         13052,
		Name:       "CurseAll",
		SkillType:  domainskill.SkillTypeDebuff,
		TargetType: domainskill.TargetTypeAllEnemy,
		SkillEffID: 2080130000311,
		Range:      2,
	}
	debuff := &BuffSpec{ID: 999, Name: "Weak", Status: StatusNormal, Harmful: true, HasIcon: true}
	tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13052: {
			Template:     sk,
			CombatTarget: TargetAllEnemy,
			AreaSize:     3,
			Class: &ClassSkillProfile{
				Mode:       ClassSkillBuff,
				Target:     TargetAllEnemy,
				Buff:       debuff,
				BuffRate:   100,
				BuffRounds: 2,
			},
		},
	}})
	tp.rng = rand.New(rand.NewSource(1))
	actions := tp.executeSkill(allies[0], &BattleCommand{
		ActorID: allies[0].ID, TargetID: enemies[0].ID, ActionType: ClientActionSkill, SkillID: 13052,
	})
	assertPlaybackContract(t, BuildPlaybackRounds(actions))

	openerCount, perTarget := countSkillEffOn(actions, 2080130000311)
	if openerCount != 0 {
		t.Fatalf("opener must not carry skillEff, got %d", openerCount)
	}
	if perTarget[enemies[0].ID] != 1 || perTarget[enemies[1].ID] != 0 || perTarget[enemies[2].ID] != 1 {
		t.Fatalf("perTarget = %v, want e1=1 e2=0 e3=1", perTarget)
	}
}

func TestFIX74_ReviveIncludesSkillEffWithReborn(t *testing.T) {
	b, allies, _ := newFix74SupportBattle(2, 1)
	allies[1].CurrentHP, allies[1].IsAlive = 0, false

	sk := &domainskill.SkillTemplate{
		ID:         13053,
		Name:       "Phuc Sinh",
		SkillType:  domainskill.SkillTypeHeal,
		TargetType: domainskill.TargetTypeAlly,
		SkillEffID: 2080130000318,
		Range:      2,
	}
	tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13053: {
			Template:     sk,
			CombatTarget: TargetDeadTeam,
			AreaSize:     1,
			Class: &ClassSkillProfile{
				Mode:        ClassSkillRevive,
				Target:      TargetDeadTeam,
				ReviveHPPct: 30,
			},
		},
	}})
	actions := tp.executeSkill(allies[0], &BattleCommand{
		ActorID: allies[0].ID, TargetID: allies[1].ID, ActionType: ClientActionSkill, SkillID: 13053,
	})
	assertPlaybackContract(t, BuildPlaybackRounds(actions))

	found := false
	for _, a := range actions {
		if a.SourceState != nil && a.SourceState["reborn"] != nil {
			if a.SourceState["skillEff"] != 2080130000318 {
				t.Fatalf("reborn action missing skillEff: %v", a.SourceState)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("reborn action not emitted")
	}
}

func TestFIX74_GuardRandomStrikePetArtifactAndDefaults(t *testing.T) {
	b, allies, enemies := newFix74SupportBattle(2, 2)
	sk := &domainskill.SkillTemplate{
		ID:         13054,
		Name:       "Guard",
		SkillType:  domainskill.SkillTypeBuff,
		TargetType: domainskill.TargetTypeAlly,
		SkillEffID: 2080130000032,
		Range:      2,
	}
	tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13054: {
			Template: sk,
			Class: &ClassSkillProfile{
				Mode:       ClassSkillGuard,
				Target:     TargetTeam,
				Buff:       &BuffSpec{ID: 50, Name: "Guard", Status: StatusNormal, HasIcon: true},
				BuffRounds: 2,
			},
		},
	}})
	guardActs := tp.executeSkill(allies[0], &BattleCommand{ActorID: allies[0].ID, TargetID: allies[1].ID, ActionType: ClientActionSkill, SkillID: 13054})
	assertPlaybackContract(t, BuildPlaybackRounds(guardActs))
	_, guardTargets := countSkillEffOn(guardActs, 2080130000032)
	if guardTargets[allies[1].ID] != 1 || guardTargets[allies[0].ID] != 0 {
		t.Fatalf("guard skillEff targets = %v, want guarded ally only", guardTargets)
	}

	b2, allies2, enemies2 := newFix74SupportBattle(2, 2)
	rsSk := &domainskill.SkillTemplate{
		ID:         13055,
		Name:       "RandomStrike",
		SkillType:  domainskill.SkillTypeBuff,
		TargetType: domainskill.TargetTypeSelf,
		SkillEffID: 2080130010012,
		Range:      2,
	}
	tp2 := NewTurnProcessor(b2, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13055: {
			Template: rsSk,
			Class: &ClassSkillProfile{
				Mode:               ClassSkillRandomStrike,
				Target:             TargetSelf,
				RandomStrikeChance: 0,
			},
		},
	}})
	rsActs := tp2.executeSkill(allies2[0], &BattleCommand{ActorID: allies2[0].ID, TargetID: enemies2[0].ID, ActionType: ClientActionSkill, SkillID: 13055})
	assertPlaybackContract(t, BuildPlaybackRounds(rsActs))
	_, rsTargets := countSkillEffOn(rsActs, 2080130010012)
	if rsTargets[allies2[0].ID] != 1 {
		t.Fatalf("random strike self skillEff = %v, want 1 on caster", rsTargets)
	}

	defHeal := &domainskill.SkillTemplate{
		ID:         13056,
		Name:       "DefaultHeal",
		SkillType:  domainskill.SkillTypeHeal,
		TargetType: domainskill.TargetTypeAllAlly,
		SkillEffID: 2080130010014,
		Range:      2,
	}
	tp3 := NewTurnProcessor(b2, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13056: {Template: defHeal, CombatTarget: TargetAllTeam, AreaSize: 2},
	}})
	hActs := tp3.executeSkill(allies2[0], &BattleCommand{ActorID: allies2[0].ID, TargetID: allies2[0].ID, ActionType: ClientActionSkill, SkillID: 13056})
	assertPlaybackContract(t, BuildPlaybackRounds(hActs))
	for _, a := range hActs {
		if a.ActionType == ActionTypeSkill && a.SkillEffID != 2080130010014 {
			t.Fatalf("default heal action missing skillEff: %+v", a)
		}
	}

	defDebuff := &domainskill.SkillTemplate{
		ID:         13057,
		Name:       "DefaultDebuff",
		SkillType:  domainskill.SkillTypeDebuff,
		TargetType: domainskill.TargetTypeAllEnemy,
		SkillEffID: 2080130000311,
		Range:      2,
	}
	tp4 := NewTurnProcessor(b2, &fakeSkillGetter{infos: map[int]*SkillInfo{
		13057: {Template: defDebuff, CombatTarget: TargetAllEnemy, AreaSize: 2, BuffID: 1, BuffIconID: 14, BuffEffect: StatusDizzy, BuffRate: 1.0, BuffDuration: 2},
	}})
	dActs := tp4.executeSkill(allies2[0], &BattleCommand{ActorID: allies2[0].ID, TargetID: enemies2[0].ID, ActionType: ClientActionSkill, SkillID: 13057})
	assertPlaybackContract(t, BuildPlaybackRounds(dActs))
	dOpener, dTargets := countSkillEffOn(dActs, 2080130000311)
	if dOpener != 0 || dTargets[enemies2[0].ID] != 1 || dTargets[enemies2[1].ID] != 1 {
		t.Fatalf("default debuff opener=%d targets=%v", dOpener, dTargets)
	}
	_ = enemies
}

func TestFIX74_RemainingModesPlaybackContract(t *testing.T) {
	b, allies, enemies := newFix74SupportBattle(2, 2)
	enemies[1].DebuffResistPct = 100
	pet := NewParticipant("pet_1", "Pet", SidePlayer, false)
	pet.EntityType, pet.EntityID, pet.Position, pet.OwnerID = ParticipantTypePet, 1, 15, allies[0].EntityID
	pet.MaxHP, pet.CurrentHP, pet.MaxMP, pet.CurrentMP, pet.Speed, pet.Level, pet.IsAlive = 1000, 700, 1000, 1000, 90, 50, true
	b.AddParticipant(pet)

	mkSk := func(id int, st domainskill.SkillType, hit, bullet, gfe int) *domainskill.SkillTemplate {
		return &domainskill.SkillTemplate{
			ID: id, Name: "Mode", SkillType: st, TargetType: domainskill.TargetTypeSingle,
			FrontEffID: 2080130010007, SkillEffID: hit, BulletID: bullet, GlobalEffID: gfe, GlobalEffMS: 460,
			Multiplier: 1.0, Range: 2,
		}
	}
	harm := &BuffSpec{ID: 88, Name: "Down", Status: StatusNormal, Harmful: true, HasIcon: true}
	help := &BuffSpec{ID: 89, Name: "Up", Status: StatusNormal, HasIcon: true}
	getter := &fakeSkillGetter{infos: map[int]*SkillInfo{
		14001: {Template: mkSk(14001, domainskill.SkillTypePhysical, 2080130000320, 2080130000407, 2080130000403), Class: &ClassSkillProfile{Mode: ClassSkillDamageWithHPCost, Target: TargetEnemy, DamageMult: 1.0, HPCost: 0.05}},
		14002: {Template: mkSk(14002, domainskill.SkillTypeMagic, 2080130000457, 2080130000435, 2080130000403), Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, MinMult: 1.0, MaxMult: 1.0}},
		14003: {Template: mkSk(14003, domainskill.SkillTypeDebuff, 2080130000311, 0, 2080130000403), Artifact: &ArtifactSkillProfile{Class: ArtifactSkillSupport, Target: TargetAllEnemy, Buff: harm, BuffRate: 100, BuffRounds: 2}},
		14004: {Template: mkSk(14004, domainskill.SkillTypeHeal, 2080130010014, 0, 2080130000433), Pet: &PetSkillProfile{Class: PetSkillHeal, Target: TargetAllTeam, HealTargetMaxPct: 10}},
		14005: {Template: mkSk(14005, domainskill.SkillTypeBuff, 2080130010012, 0, 2080130000433), Pet: &PetSkillProfile{Class: PetSkillSupport, Target: TargetAllTeam, Buffs: []*BuffSpec{help}, BuffRate: 100, BuffRounds: 2}},
		14006: {Template: mkSk(14006, domainskill.SkillTypeBuff, 2080130000010, 0, 2080130000433), Pet: &PetSkillProfile{Class: PetSkillCleanse, Target: TargetAllTeam, CleanseChance: 100}},
		14007: {Template: mkSk(14007, domainskill.SkillTypeHeal, 2080130000318, 0, 2080130000433), Pet: &PetSkillProfile{Class: PetSkillRevive, Target: TargetTeam, HealTargetMaxPct: 30}},
	}}
	tp := NewTurnProcessor(b, getter)
	tp.rng = rand.New(rand.NewSource(7))

	for _, id := range []int{14001, 14002, 14003} {
		acts := tp.executeSkill(allies[0], &BattleCommand{ActorID: allies[0].ID, TargetID: enemies[0].ID, ActionType: ClientActionSkill, SkillID: id})
		assertPlaybackContract(t, BuildPlaybackRounds(acts))
		if id == 14003 {
			op, tg := countSkillEffOn(acts, 2080130000311)
			if op != 0 || tg[enemies[0].ID] != 1 || tg[enemies[1].ID] != 0 {
				t.Fatalf("artifact support debuff op=%d tg=%v", op, tg)
			}
		}
	}
	for _, id := range []int{14004, 14005, 14006} {
		acts := tp.executeSkill(pet, &BattleCommand{ActorID: pet.ID, TargetID: allies[0].ID, ActionType: ClientActionSkill, SkillID: id})
		assertPlaybackContract(t, BuildPlaybackRounds(acts))
	}
	allies[1].CurrentHP, allies[1].IsAlive = 0, false
	revActs := tp.executeSkill(pet, &BattleCommand{ActorID: pet.ID, TargetID: allies[1].ID, ActionType: ClientActionSkill, SkillID: 14007})
	assertPlaybackContract(t, BuildPlaybackRounds(revActs))
	foundReborn := false
	for _, a := range revActs {
		if a.SourceState != nil && a.SourceState["reborn"] != nil && a.SourceState["skillEff"] == 2080130000318 {
			foundReborn = true
		}
	}
	if !foundReborn {
		t.Fatal("pet revive must carry skillEff on reborn action")
	}
}
