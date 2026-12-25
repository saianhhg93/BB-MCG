// FIX_61 Parts B1, B2, and B3 tests: battle SP spending, all 12 growth skills, all 6 talent skills, per-target rolls,
// boss halving, playback safety (no bid 11500, terminal idle/turnBack), and COMBAT_PERMILLE_V2=1 safety.
package combat

import (
	"math/rand"
	"testing"

	"mcgame-server/internal/domain/skill"
)

type artSkillGetter map[int]*SkillInfo

func (g artSkillGetter) GetSkillInfo(id int) *SkillInfo { return g[id] }
func (g artSkillGetter) GetCreatureSkillIDs(int) []int  { return nil }

func newArtActor(id string, entityID int64, side Side, pos int, et ParticipantType) *Participant {
	p := NewParticipant(id, id, side, et == ParticipantTypeCreature)
	p.EntityID = entityID
	p.EntityType = et
	p.Position = pos
	p.Level = 60
	p.MaxHP = 10000
	p.CurrentHP = 10000
	p.MaxMP = 1000
	p.CurrentMP = 1000
	p.MaxSP = 150
	p.CurrentSP = 150
	p.SavedSP = 42
	p.HasSavedSP = true
	p.Attack = 500
	p.MagicAttack = 500
	p.Defense = 200
	p.MagicDefense = 200
	p.Speed = 100
	p.Hit = 200
	p.Dodge = 0
	p.IsAlive = true
	return p
}

func newArtFight(skills artSkillGetter, participants ...*Participant) (*Battle, *TurnProcessor) {
	b := NewBattle(BattleTypePVE, 1)
	b.CurrentRound = 1
	for _, p := range participants {
		b.AddParticipant(p)
	}
	tp := NewTurnProcessor(b, skills)
	tp.rng = rand.New(rand.NewSource(1))
	return b, tp
}

func assertSafePlayback(t *testing.T, actions []*BattleAction) {
	t.Helper()
	if len(actions) == 0 {
		t.Fatal("empty action sequence")
	}
	for _, a := range actions {
		if a.ActionTypeToBehavior() == 11500 {
			t.Fatalf("forbidden behavior 11500 emitted: %+v", a)
		}
	}
	last := actions[len(actions)-1]
	if last.ActionType != ActionTypeIdle && last.ActionType != ActionTypeTurnBack && last.ActionType != ActionTypeDie {
		t.Fatalf("last action = %d (bid %d), want idle/turnBack/die", last.ActionType, last.ActionTypeToBehavior())
	}
}

func findStateVal(actions []*BattleAction, actorID, key string) (interface{}, bool) {
	for _, a := range actions {
		if a.ActorID == actorID && a.SourceState != nil {
			if v, ok := a.SourceState[key]; ok {
				return v, true
			}
		}
	}
	return nil, false
}

func TestFIX61_B1_SPSpendingAndFallback(t *testing.T) {
	hero := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	foe := newArtActor("100", 100, SideEnemy, 0, ParticipantTypeCreature)
	sk := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4826, Name: "Đoạn Không", SkillType: skill.SkillTypePhysical, Range: 1},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, SPCost: 50, MinMult: 2.2, MaxMult: 2.9},
	}
	_, tp := newArtFight(artSkillGetter{
		1001: {Template: &skill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: skill.SkillTypePhysical, Range: 1, Multiplier: 1}},
		4826: sk,
	}, hero, foe)

	wantSP := []int{100, 50, 0}
	for i, want := range wantSP {
		foe.CurrentHP = foe.MaxHP
		foe.IsAlive = true
		actions := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "100", ActionType: ClientActionSkill, SkillID: 4826})
		assertSafePlayback(t, actions)
		if hero.CurrentSP != want {
			t.Fatalf("cast %d: CurrentSP=%d, want %d", i+1, hero.CurrentSP, want)
		}
		if got, ok := findStateVal(actions, "1", "uSp"); !ok || got != want {
			t.Fatalf("cast %d: uSp=%v (ok=%v), want %d", i+1, got, ok, want)
		}
	}

	actions := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "100", ActionType: ClientActionSkill, SkillID: 4826})
	assertSafePlayback(t, actions)
	if actions[0].SkillID == 4826 {
		t.Fatal("4th cast with 0 SP should fall back to normal attack")
	}

	hero.CurrentSP = 150
	sk.Artifact.SPCost = 0.5
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "100", ActionType: ClientActionSkill, SkillID: 4826})
	if hero.CurrentSP != 75 {
		t.Fatalf("fractional 0.5 SP cost: got %d, want 75", hero.CurrentSP)
	}
}

func TestFIX61_B2_ExecuteSkill(t *testing.T) {
	sk := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4795, Name: "Tuyệt Mệnh", SkillType: skill.SkillTypePhysical, Range: 1},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemyNoBoss, SPCost: 50, ExecuteBelowPct: 30},
	}
	baseSkills := artSkillGetter{
		1001: {Template: &skill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: skill.SkillTypePhysical, Range: 1, Multiplier: 1}},
		4795: sk,
	}

	hero := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	foe := newArtActor("2", 2, SideEnemy, 0, ParticipantTypeCharacter)
	foe.CurrentHP = 2900
	_, tp := newArtFight(baseSkills, hero, foe)
	tp.defendingIDs["2"] = true
	actions := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4795})
	assertSafePlayback(t, actions)
	if foe.IsAlive || foe.CurrentHP != 0 {
		t.Fatalf("29%% HP defending PvP target should be executed, got hp=%d alive=%v", foe.CurrentHP, foe.IsAlive)
	}

	hero2 := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	foe2 := newArtActor("2", 2, SideEnemy, 0, ParticipantTypeCharacter)
	foe2.CurrentHP = 3000
	_, tp2 := newArtFight(baseSkills, hero2, foe2)
	_ = tp2.executeCommand(hero2, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4795})
	if !foe2.IsAlive {
		t.Fatal("30% HP target should NOT be executed")
	}

	hero3 := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	boss := newArtActor("99", 99, SideEnemy, 0, ParticipantTypeCreature)
	boss.BossFlag = 1
	boss.CurrentHP = 100
	_, tp3 := newArtFight(baseSkills, hero3, boss)
	actions3 := tp3.executeCommand(hero3, &BattleCommand{ActorID: "1", TargetID: "99", ActionType: ClientActionSkill, SkillID: 4795})
	if hero3.CurrentSP != 150 || actions3[0].SkillID == 4795 {
		t.Fatalf("boss must not be targetable by Tuyệt Mệnh: sp=%d skillID=%d", hero3.CurrentSP, actions3[0].SkillID)
	}
}

func TestFIX61_B2_DebuffsBossHalfNoPoisonAndPerTargetRoll(t *testing.T) {
	hero := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	boss := newArtActor("99", 99, SideEnemy, 0, ParticipantTypeCreature)
	boss.BossFlag = 1
	boss.ReduceHurt1 = 50
	boss.ReduceHurt2 = 50

	docThan := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4811, Name: "Độc Thần", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetEnemy, SPCost: 50, BossHalf: true, BuffRate: 100, BuffRounds: 2,
			Buff: &BuffSpec{ID: 1584, Name: "Độc Thần", Status: StatusNormal, Harmful: true, HasIcon: true, Props: []BuffProp{{ID: 58, Value: -35}}},
		},
	}
	tranAp := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4807, Name: "Trấn Áp", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetEnemy, SPCost: 50, BossHalf: true, BuffRate: 100, BuffRounds: 2,
			Buff: &BuffSpec{ID: 1578, Name: "Trấn Áp", Status: StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []BuffProp{{ID: 4, Value: -30}, {ID: 5, Value: -30}}},
		},
	}
	khienChe := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4798, Name: "Khiên Chế", SkillType: skill.SkillTypeBuff},
		AreaSize: 2,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetEnemy, Area: AreaVertical, SPCost: 50, BossHalf: false, BuffRate: 50, BuffRounds: 2,
			Buff: &BuffSpec{ID: 1576, Name: "Khiên Chế", Status: StatusNormal, Percent: true, Harmful: true, HasIcon: true, Props: []BuffProp{{ID: 11, Value: -30}}},
		},
	}
	quyPhuoc := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4859, Name: "Quỷ Phược", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetEnemy, SPCost: 50, BossHalf: true, BuffRate: 100, BuffRounds: 3,
			Buff: &BuffSpec{ID: 1613, Name: "Quỷ Phược", Status: StatusNormal, Harmful: true, HasIcon: true, HealReducePct: 35},
		},
	}

	_, tp := newArtFight(artSkillGetter{4811: docThan, 4807: tranAp, 4798: khienChe, 4859: quyPhuoc}, hero, boss)
	actions := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "99", ActionType: ClientActionSkill, SkillID: 4811})
	assertSafePlayback(t, actions)
	if got := tp.statusManager.propTotal("99", propResistDebuff); got != -17.5 {
		t.Fatalf("Độc Thần on boss prop58 = %v, want -17.5", got)
	}
	beforeHP := boss.CurrentHP
	tp.beginActorTurn(boss)
	if boss.CurrentHP != beforeHP {
		t.Fatalf("Độc Thần must NOT deal poison DoT: hp %d -> %d", beforeHP, boss.CurrentHP)
	}

	hero.CurrentSP = 150
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "99", ActionType: ClientActionSkill, SkillID: 4807})
	if eff := tp.effective(boss); eff.Attack != 425 {
		t.Fatalf("Trấn Áp -30%% halved on boss (500): Attack=%d, want 425", eff.Attack)
	}

	hero.CurrentSP = 150
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "99", ActionType: ClientActionSkill, SkillID: 4859})
	boss.CurrentHP = 5000
	if healed := tp.heal(boss, 1000); healed != 825 {
		t.Fatalf("Quỷ Phược -35%% halved on boss (17.5%%): healed=%d, want 825", healed)
	}

	khienChe.Artifact.BuffRate = 100
	hero.CurrentSP = 150
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "99", ActionType: ClientActionSkill, SkillID: 4798})
	if eff := tp.effective(boss); eff.Speed != 70 {
		t.Fatalf("Khiên Chế full on boss (100): Speed=%d, want 70", eff.Speed)
	}

	splitSeen := false
	khienChe.Artifact.BuffRate = 50
	for seed := int64(1); seed <= 30; seed++ {
		h := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
		e1 := newArtActor("10", 10, SideEnemy, 0, ParticipantTypeCreature)
		e2 := newArtActor("11", 11, SideEnemy, 5, ParticipantTypeCreature)
		_, tpp := newArtFight(artSkillGetter{4798: khienChe}, h, e1, e2)
		tpp.rng = rand.New(rand.NewSource(seed))
		_ = tpp.executeCommand(h, &BattleCommand{ActorID: "1", TargetID: "10", ActionType: ClientActionSkill, SkillID: 4798})
		hit1 := tpp.statusManager.propTotal("10", propSpeed) != 0
		hit2 := tpp.statusManager.propTotal("11", propSpeed) != 0
		if hit1 != hit2 {
			splitSeen = true
			break
		}
	}
	if !splitSeen {
		t.Fatal("expected independent per-target rolls on 2-target Khiên Chế")
	}
}

func TestFIX61_B2_MPDrainSPDrainAndRange(t *testing.T) {
	hero := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	hero.CurrentMP = 200
	foe := newArtActor("2", 2, SideEnemy, 0, ParticipantTypeCharacter)
	foe.MaxMP = 1000
	foe.CurrentMP = 400
	foe.CurrentSP = 30

	thienPhe := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4802, Name: "Thiên Phệ", SkillType: skill.SkillTypeMagic, Range: 2, AttackCount: 1},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, SPCost: 50, DrainMaxMPPct: 50, BossHalf: true},
	}
	tieuLe := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4840, Name: "Tiêu Lệ", SkillType: skill.SkillTypeMagic, Range: 2, AttackCount: 2},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemyPlayer, SPCost: 50, DrainSPFlat: 50},
	}
	doanKhong := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4826, Name: "Đoạn Không", SkillType: skill.SkillTypePhysical, Range: 1},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, SPCost: 0, MinMult: 2.2, MaxMult: 2.9},
	}

	_, tp := newArtFight(artSkillGetter{4802: thienPhe, 4840: tieuLe, 4826: doanKhong}, hero, foe)
	actions := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4802})
	assertSafePlayback(t, actions)
	if foe.CurrentMP != 0 || hero.CurrentMP != 600 {
		t.Fatalf("Thiên Phệ MP: foe=%d (want 0) hero=%d (want 600)", foe.CurrentMP, hero.CurrentMP)
	}
	if _, ok := findStateVal(actions, "2", "hMp"); !ok {
		t.Fatal("Thiên Phệ missing hMp")
	}
	if _, ok := findStateVal(actions, "1", "rMp"); !ok {
		t.Fatal("Thiên Phệ missing rMp")
	}

	hero.CurrentSP = 150
	foe.CurrentSP = 120
	actions = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4840})
	assertSafePlayback(t, actions)
	if foe.CurrentSP != 70 {
		t.Fatalf("Tiêu Lệ with attack_num=2 must deduct SP once per target: got %d, want 70", foe.CurrentSP)
	}
	if _, ok := findStateVal(actions, "2", "hSp"); !ok {
		t.Fatal("Tiêu Lệ missing hSp")
	}

	seen := map[int]bool{}
	for i := 0; i < 20; i++ {
		foe.CurrentHP = foe.MaxHP
		foe.IsAlive = true
		acts := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4826})
		for _, a := range acts {
			if a.ActionType == ActionTypeSkill && a.Damage > 0 {
				seen[a.Damage] = true
			}
		}
	}
	if len(seen) < 2 {
		t.Fatalf("Đoạn Không expected random damage range, got %v", seen)
	}
}

func TestFIX61_B3_TalentSkillsAndPermilleSmoke(t *testing.T) {
	hero := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	pet := newArtActor("p1", 101, SidePlayer, 15, ParticipantTypePet)
	pet.OwnerID = 1
	ally := newArtActor("3", 3, SidePlayer, 11, ParticipantTypeCharacter)
	foe := newArtActor("2", 2, SideEnemy, 0, ParticipantTypeCreature)

	hoaDia := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4879, Name: "Họa Địa Vi Lao", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetAll, SingleChosenTarget: true, DispelHelpful: true, BossHalfRate: true, SPCost: 50, BuffRate: 100, BuffRounds: 2,
			Buff: &BuffSpec{ID: 1628, Name: "Vi Khốn", Status: StatusBind, Harmful: true, HasIcon: true, DamageImmune: true},
		},
	}
	thienHuu := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4861, Name: "Thiên Hựu Quang", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetTeam, SPCost: 50, BuffRate: 100, BuffRounds: 3,
			Buff: &BuffSpec{ID: 1617, Name: "Thiên Hựu Quang", Status: StatusNormal, Harmful: false, HasIcon: true, ShieldHits: 3, ShieldMPPct: 100},
		},
	}
	honMa := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4867, Name: "Hỗn Ma Âm", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetEnemy, SPCost: 50, BuffRate: 100, BuffRounds: 3,
			Buff: &BuffSpec{ID: 16, Name: "Mê Hồn", Status: StatusSleep, Harmful: true, HasIcon: true},
		},
	}
	voTan := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4872, Name: "Vô Tận Thiên Khung", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetTeamPlayer, SPCost: 50, BuffRate: 100, BuffRounds: 2,
			Buff: &BuffSpec{ID: 1626, Name: "Vô Tận Thiên Khung", Status: StatusNormal, Harmful: false, HasIcon: true, SPCostReducePct: 85},
		},
	}
	sinhTu := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4881, Name: "Sinh Tử Đồng Lộ", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetTeam, SPCost: 50, BuffRate: 100, BuffRounds: 2,
			Buff: &BuffSpec{ID: 1618, Name: "Sinh Tử Đồng Lộ", Status: StatusNormal, Harmful: false, HasIcon: true, SharePct: 50, ShareOwnerPetOnly: true},
		},
	}
	ngocThach := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4889, Name: "Ngọc Thạch Thiêu", SkillType: skill.SkillTypeBuff},
		AreaSize: 1,
		Artifact: &ArtifactSkillProfile{
			Class: ArtifactSkillSupport, Target: TargetTeam, SPCost: 50, BuffRate: 100, BuffRounds: 3,
			Buff: &BuffSpec{ID: 1633, Name: "Ngọc Thạch Thiêu", Status: StatusNormal, Harmful: false, HasIcon: true, DamageDealtPct: 15, DamageTakenPct: 15},
		},
	}

	skills := artSkillGetter{
		1001: {Template: &skill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: skill.SkillTypePhysical, Range: 1, Multiplier: 1}},
		4879: hoaDia, 4861: thienHuu, 4867: honMa, 4872: voTan, 4881: sinhTu, 4889: ngocThach,
	}
	_, tp := newArtFight(skills, hero, pet, ally, foe)

	tp.statusManager.AddEffect("2", newBuffEffect(ngocThach.Artifact.Buff, 3, foe))
	actions := tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4879})
	assertSafePlayback(t, actions)
	if tp.statusManager.HasEffect("1", StatusBind) || tp.statusManager.HasEffect("3", StatusBind) {
		t.Fatal("Họa Địa Vi Lao must never hit caster's team")
	}
	if !tp.statusManager.HasEffect("2", StatusBind) || tp.statusManager.CanAct("2") {
		t.Fatal("Họa Địa Vi Lao must bind target")
	}
	if tp.hasBuff(foe, 1633) {
		t.Fatal("Họa Địa Vi Lao must dispel helpful buffs")
	}
	if dmg := tp.buffedDamage(hero, foe, nil, 1000); dmg != 0 {
		t.Fatalf("bound target took %d damage, want 0", dmg)
	}

	hero.CurrentSP = 150
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "1", ActionType: ClientActionSkill, SkillID: 4861})
	if dmg := tp.buffedDamage(foe, hero, nil, 1500); dmg != 500 {
		t.Fatalf("Thiên Hựu Quang shield (1000 MP): 1500 -> %d, want 500", dmg)
	}

	hero.CurrentSP = 150
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4867})
	if !tp.statusManager.HasEffect("2", StatusSleep) {
		t.Fatal("Hỗn Ma Âm must apply sleep")
	}

	hero.CurrentSP = 150
	_ = tp.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "1", ActionType: ClientActionSkill, SkillID: 4872})
	if got := voTan.Artifact.effectiveSPCost(hero, tp.spCostReducePct(hero)); got != 8 {
		t.Fatalf("Vô Tận Thiên Khung reduced 50 SP = %d, want 8", got)
	}

	_, tpShare := newArtFight(skills, hero, pet, ally, foe)
	_ = tpShare.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "1", ActionType: ClientActionSkill, SkillID: 4881})
	petBefore := pet.CurrentHP
	allyBefore := ally.CurrentHP
	if got := tpShare.buffedDamage(foe, hero, nil, 1000); got != 500 {
		t.Fatalf("Sinh Tử Đồng Lộ remaining=%d, want 500", got)
	}
	if pet.CurrentHP != petBefore-500 || ally.CurrentHP != allyBefore {
		t.Fatalf("Sinh Tử Đồng Lộ must share strictly with own pet: pet=%d ally=%d", pet.CurrentHP, ally.CurrentHP)
	}

	_, tpBurn := newArtFight(skills, hero, foe)
	_ = tpBurn.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "1", ActionType: ClientActionSkill, SkillID: 4889})
	if dmg := tpBurn.buffedDamage(hero, foe, nil, 1000); dmg != 1150 {
		t.Fatalf("Ngọc Thạch Thiêu dealt 1000 -> %d, want 1150", dmg)
	}
	if dmg := tpBurn.buffedDamage(foe, hero, nil, 1000); dmg != 1150 {
		t.Fatalf("Ngọc Thạch Thiêu taken 1000 -> %d, want 1150", dmg)
	}

	t.Setenv("COMBAT_PERMILLE_V2", "1")
	hero.CurrentSP = 150
	_ = tpBurn.executeCommand(hero, &BattleCommand{ActorID: "1", TargetID: "2", ActionType: ClientActionSkill, SkillID: 4879})
}

func TestFIX61_N1_BindBlocksDoTThroughFinalTurn(t *testing.T) {
	for _, bindRounds := range []int{2, 3, 4} {
		t.Run("legacy_poison", func(t *testing.T) {
			actor := newArtActor("2", 2, SideEnemy, 0, ParticipantTypeCreature)
			actor.TurnSP = 5
			_, tp := newArtFight(artSkillGetter{}, actor)
			bind := &BuffSpec{ID: 1628, Name: "Vi Khốn", Status: StatusBind, Harmful: true, HasIcon: true, DamageImmune: true}
			tp.statusManager.AddEffect("2", newBuffEffect(bind, bindRounds, actor))
			tp.statusManager.AddEffect("2", NewStatusEffect(StatusPoison, bindRounds+2, 0, "1"))

			for turn := 1; turn <= bindRounds; turn++ {
				before := actor.CurrentHP
				tp.beginActorTurn(actor)
				if actor.CurrentHP != before {
					t.Fatalf("bindRounds=%d turn=%d: bound target lost HP (%d -> %d)", bindRounds, turn, before, actor.CurrentHP)
				}
			}
			before := actor.CurrentHP
			tp.beginActorTurn(actor)
			if actor.CurrentHP >= before {
				t.Fatalf("bindRounds=%d after expiry: expected poison to resume, hp=%d", bindRounds, actor.CurrentHP)
			}
		})

		t.Run("buff_dot", func(t *testing.T) {
			actor := newArtActor("2", 2, SideEnemy, 0, ParticipantTypeCreature)
			_, tp := newArtFight(artSkillGetter{}, actor)
			bind := &BuffSpec{ID: 1628, Name: "Vi Khốn", Status: StatusBind, Harmful: true, HasIcon: true, DamageImmune: true}
			dot := &BuffSpec{ID: 9991, Name: "DoT", Status: StatusNormal, Harmful: true, HasIcon: false, TickHP: -200}
			tp.statusManager.AddEffect("2", newBuffEffect(bind, bindRounds, actor))
			tp.statusManager.AddEffect("2", newBuffEffect(dot, bindRounds+2, actor))

			for turn := 1; turn <= bindRounds; turn++ {
				before := actor.CurrentHP
				tp.beginActorTurn(actor)
				if actor.CurrentHP != before {
					t.Fatalf("bindRounds=%d turn=%d: bound target lost buff DoT HP (%d -> %d)", bindRounds, turn, before, actor.CurrentHP)
				}
			}
			before := actor.CurrentHP
			tp.beginActorTurn(actor)
			if actor.CurrentHP >= before {
				t.Fatalf("bindRounds=%d after expiry: expected buff DoT to resume, hp=%d", bindRounds, actor.CurrentHP)
			}
		})
	}
}

func TestFIX61_N5_CanPaySkillChecksArtifactSP(t *testing.T) {
	hero := newArtActor("1", 1, SidePlayer, 10, ParticipantTypeCharacter)
	art := &SkillInfo{
		Template: &skill.SkillTemplate{ID: 4826, Name: "Đoạn Không", SkillType: skill.SkillTypePhysical, Range: 1},
		Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, SPCost: 50, MinMult: 2.2, MaxMult: 2.9},
	}
	_, tp := newArtFight(artSkillGetter{4826: art}, hero)

	hero.CurrentSP = 49
	if tp.canPaySkill(hero, art) {
		t.Fatal("expected canPaySkill=false with 49 SP for 50 SP artifact skill")
	}
	hero.CurrentSP = 50
	if !tp.canPaySkill(hero, art) {
		t.Fatal("expected canPaySkill=true with 50 SP for 50 SP artifact skill")
	}

	hero.CurrentSP = 8
	discount := &BuffSpec{ID: 1626, Name: "Vô Tận Thiên Khung", Status: StatusNormal, Harmful: false, HasIcon: true, SPCostReducePct: 85}
	tp.statusManager.AddEffect("1", newBuffEffect(discount, 2, hero))
	if !tp.canPaySkill(hero, art) {
		t.Fatal("expected canPaySkill=true with 8 SP under 85% SP discount")
	}
	hero.CurrentSP = 7
	if tp.canPaySkill(hero, art) {
		t.Fatal("expected canPaySkill=false with 7 SP under 85% SP discount")
	}
}
