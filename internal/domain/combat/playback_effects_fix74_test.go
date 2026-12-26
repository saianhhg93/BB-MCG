// FIX_74 A1-A3 playback contract tests: verifies client completion counter across the full
// effect x target x outcome x hit-pattern matrix, 5-target gfe/bullet ordering, and single gfe per cast.
package combat

import (
	"fmt"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func newFix74Arena(enemyCount int, enemyHP int) (*Battle, *Participant, []*Participant) {
	b := NewBattle(BattleTypePVE, 1)
	b.Start()
	player := NewParticipant("1", "Hero", SidePlayer, false)
	player.EntityType, player.EntityID, player.Position = ParticipantTypeCharacter, 1, 10
	player.MaxHP, player.CurrentHP, player.MaxMP, player.CurrentMP, player.MaxSP, player.CurrentSP = 5000, 5000, 5000, 5000, 150, 150
	player.Attack, player.MagicAttack, player.Hit, player.Speed, player.Level, player.IsAlive = 200, 200, 9999, 100, 50, true
	b.AddParticipant(player)
	enemies := make([]*Participant, 0, enemyCount)
	for i := 0; i < enemyCount; i++ {
		id := fmt.Sprintf("e%d", i+1)
		e := NewParticipant(id, id, SideEnemy, true)
		e.EntityType, e.EntityID, e.Position = ParticipantTypeCreature, int64(100+i), i
		e.MaxHP, e.CurrentHP, e.Level, e.Speed, e.IsAlive = enemyHP, enemyHP, 50, 10-i, true
		b.AddParticipant(e)
		enemies = append(enemies, e)
	}
	return b, player, enemies
}

func TestFIX74_PlaybackMatrixContract(t *testing.T) {
	effectCases := []struct {
		name     string
		bulletID int
		globalID int
		globalMS int
	}{
		{"none", 0, 0, 0},
		{"bullet", 2080130100005, 0, 0},
		{"gfe", 0, 2080130000403, 460},
		{"bullet_and_gfe", 2080130100005, 2080130000403, 460},
	}
	outcomes := []string{"hit", "miss", "kill", "defend"}
	patterns := []string{"single", "multi3", "combo", "counter"}
	modes := []struct {
		name      string
		skillType domainskill.SkillType
		rng       int
		permille  bool
	}{
		{"physical", domainskill.SkillTypePhysical, 1, false},
		{"magic", domainskill.SkillTypeMagic, 2, false},
		{"permille_physical", domainskill.SkillTypePhysical, 1, true},
		{"permille_magic", domainskill.SkillTypeMagic, 2, true},
	}

	for _, ec := range effectCases {
		for _, targetCount := range []int{1, 3} {
			for _, outcome := range outcomes {
				for _, pattern := range patterns {
					for _, mode := range modes {
						if mode.permille {
							t.Setenv("COMBAT_PERMILLE_V2", "1")
						} else {
							t.Setenv("COMBAT_PERMILLE_V2", "0")
						}
						hp := 5000
						if outcome == "kill" {
							hp = 10
						}
						b, actor, enemies := newFix74Arena(targetCount, hp)
						if outcome == "miss" {
							actor.Hit = 0
							for _, e := range enemies {
								e.Dodge = 9999
							}
						}
						if pattern == "combo" {
							actor.Combo = 9999
						}
						if pattern == "counter" {
							for _, e := range enemies {
								e.Counter = 9999
							}
						}
						attackCount := 1
						if pattern == "multi3" {
							attackCount = 3
						}
						sk := &domainskill.SkillTemplate{
							ID:          9001,
							Name:        "TestSkill",
							SkillType:   mode.skillType,
							TargetType:  domainskill.TargetTypeSingle,
							AttackCount: attackCount,
							FrontEffID:  2080130010007,
							SkillEffID:  2080130000422,
							BulletID:    ec.bulletID,
							GlobalEffID: ec.globalID,
							GlobalEffMS: ec.globalMS,
							Multiplier:  1.2,
							MPCost:      5,
							Range:       mode.rng,
						}
						areaType := AreaNone
						getter := &fakeSkillGetter{infos: map[int]*SkillInfo{
							9001: {
								Template:     sk,
								CombatTarget: TargetAllEnemy,
								AreaType:     areaType,
								AreaSize:     targetCount,
							},
						}}
						tp := NewTurnProcessor(b, getter)
						if outcome == "defend" {
							for _, e := range enemies {
								tp.defendingIDs[e.ID] = true
							}
						}
						actions := tp.executeSkill(actor, &BattleCommand{
							ActorID:    actor.ID,
							TargetID:   enemies[0].ID,
							ActionType: ClientActionSkill,
							SkillID:    9001,
						})
						rounds := BuildPlaybackRounds(actions)
						assertPlaybackContract(t, rounds)

						if ec.globalID > 0 {
							gfeCount := 0
							for _, step := range rounds {
								for _, dto := range step {
									if s, _ := dto["sSObj"].(map[string]interface{}); s["gfe"] == ec.globalID {
										gfeCount++
									}
								}
							}
							if gfeCount != 1 {
								t.Fatalf("%s/t%d/%s/%s/%s: gfe count = %d, want 1", ec.name, targetCount, outcome, pattern, mode.name, gfeCount)
							}
						}
					}
				}
			}
		}
	}
}

func TestFIX74_FiveTargetOrderingGlobalBulletHurt(t *testing.T) {
	b, actor, enemies := newFix74Arena(5, 5000)
	sk := &domainskill.SkillTemplate{
		ID:          9100,
		Name:        "Tinh Ha",
		SkillType:   domainskill.SkillTypeMagic,
		TargetType:  domainskill.TargetTypeAllEnemy,
		FrontEffID:  2080130010007,
		SkillEffID:  2080130000422,
		BulletID:    2080130100005,
		GlobalEffID: 2080130000403,
		GlobalEffMS: 460,
		Multiplier:  1.0,
		Range:       2,
	}
	tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
		9100: {Template: sk, CombatTarget: TargetAllEnemy, AreaType: AreaNone, AreaSize: 5},
	}})
	actions := tp.executeSkill(actor, &BattleCommand{
		ActorID:    actor.ID,
		TargetID:   enemies[0].ID,
		ActionType: ClientActionSkill,
		SkillID:    9100,
	})
	rounds := BuildPlaybackRounds(actions)
	assertPlaybackContract(t, rounds)

	castIdx, gfeIdx, bulletIdx, hurtIdx := -1, -1, -1, -1
	gfeCount := 0
	for i, step := range rounds {
		for _, dto := range step {
			s, _ := dto["sSObj"].(map[string]interface{})
			bid, _ := dto["bid"].(int)
			if bid == 7 && castIdx == -1 {
				castIdx = i
			}
			if s["gfe"] == 2080130000403 {
				gfeIdx = i
				gfeCount++
			}
			if s["bullet"] == 2080130100005 && bulletIdx == -1 {
				bulletIdx = i
			}
			if _, ok := s["hHp"]; ok && hurtIdx == -1 {
				hurtIdx = i
			}
		}
	}
	if gfeCount != 1 {
		t.Fatalf("gfeCount = %d, want 1", gfeCount)
	}
	if !(castIdx < gfeIdx && gfeIdx < bulletIdx && bulletIdx < hurtIdx) {
		t.Fatalf("bad step ordering: cast=%d gfe=%d bullet=%d hurt=%d", castIdx, gfeIdx, bulletIdx, hurtIdx)
	}
}

func TestFIX74_MultiHitAndPetRepeatEmitBulletBeforeEachHurt(t *testing.T) {
	b, actor, enemies := newFix74Arena(1, 5000)
	sk := &domainskill.SkillTemplate{
		ID:          9200,
		Name:        "MultiArrow",
		SkillType:   domainskill.SkillTypeMagic,
		TargetType:  domainskill.TargetTypeSingle,
		AttackCount: 3,
		BulletID:    2080130100005,
		GlobalEffID: 2080130000403,
		GlobalEffMS: 460,
		SkillEffID:  2080130000422,
		Multiplier:  1.0,
		Range:       2,
	}
	tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
		9200: {Template: sk, CombatTarget: TargetEnemy, AreaSize: 1},
	}})
	actions := tp.executeSkill(actor, &BattleCommand{
		ActorID: actor.ID, TargetID: enemies[0].ID, ActionType: ClientActionSkill, SkillID: 9200,
	})
	rounds := BuildPlaybackRounds(actions)
	assertPlaybackContract(t, rounds)

	bulletSteps := 0
	hurtSteps := 0
	lastBullet := -1
	gfeCount := 0
	for i, step := range rounds {
		for _, dto := range step {
			s, _ := dto["sSObj"].(map[string]interface{})
			if s["gfe"] == 2080130000403 {
				gfeCount++
			}
			if s["bullet"] == 2080130100005 {
				bulletSteps++
				lastBullet = i
			}
			if _, ok := s["hHp"]; ok {
				if lastBullet < 0 || i <= lastBullet {
					t.Fatalf("hurt step %d appeared before its bullet step (lastBullet=%d)", i, lastBullet)
				}
				hurtSteps++
				lastBullet = -1
			}
		}
	}
	if gfeCount != 1 {
		t.Fatalf("multi-hit gfeCount = %d, want 1", gfeCount)
	}
	if bulletSteps != 3 || hurtSteps != 3 {
		t.Fatalf("bulletSteps=%d hurtSteps=%d, want 3 and 3", bulletSteps, hurtSteps)
	}

	b2, _, enemies2 := newFix74Arena(1, 5000)
	pet := NewParticipant("pet_1", "Pet", SidePlayer, false)
	pet.EntityType, pet.EntityID, pet.Position, pet.OwnerID = ParticipantTypePet, 1, 15, 1
	pet.MaxHP, pet.CurrentHP, pet.MaxMP, pet.CurrentMP = 5000, 5000, 5000, 5000
	pet.Attack, pet.MagicAttack, pet.Hit, pet.Speed, pet.Level, pet.IsAlive = 200, 200, 9999, 100, 50, true
	b2.AddParticipant(pet)
	petSk := &domainskill.SkillTemplate{
		ID:          9201,
		Name:        "PetRepeat",
		SkillType:   domainskill.SkillTypeMagic,
		TargetType:  domainskill.TargetTypeSingle,
		BulletID:    2080130100004,
		GlobalEffID: 2080130000404,
		GlobalEffMS: 800,
		SkillEffID:  2080130000419,
		Multiplier:  1.0,
		Range:       2,
	}
	tp2 := NewTurnProcessor(b2, &fakeSkillGetter{infos: map[int]*SkillInfo{
		9201: {
			Template:     petSk,
			CombatTarget: TargetEnemy,
			AreaSize:     1,
			Pet: &PetSkillProfile{
				Class:        PetSkillDamage,
				Target:       TargetEnemy,
				Multiplier:   1.0,
				RepeatChance: 100,
			},
		},
	}})
	petActions := tp2.executeSkill(pet, &BattleCommand{
		ActorID: pet.ID, TargetID: enemies2[0].ID, ActionType: ClientActionSkill, SkillID: 9201,
	})
	petRounds := BuildPlaybackRounds(petActions)
	assertPlaybackContract(t, petRounds)
	petGFE, petBullets, petHurts := 0, 0, 0
	for _, step := range petRounds {
		for _, dto := range step {
			s, _ := dto["sSObj"].(map[string]interface{})
			if s["gfe"] == 2080130000404 {
				petGFE++
			}
			if s["bullet"] == 2080130100004 {
				petBullets++
			}
			if _, ok := s["hHp"]; ok {
				petHurts++
			}
		}
	}
	if petGFE != 1 || petBullets != 2 || petHurts != 2 {
		t.Fatalf("pet repeat: gfe=%d bullets=%d hurts=%d, want 1/2/2", petGFE, petBullets, petHurts)
	}
}

func TestFIX74_ExtraShotAndAllClassModesContract(t *testing.T) {
	b, actor, enemies := newFix74Arena(2, 5000)
	sk := &domainskill.SkillTemplate{
		ID:          9300,
		Name:        "ExtraShot",
		SkillType:   domainskill.SkillTypeMagic,
		TargetType:  domainskill.TargetTypeSingle,
		BulletID:    2080130000407,
		GlobalEffID: 2080130000413,
		GlobalEffMS: 910,
		SkillEffID:  2080130000008,
		Multiplier:  1.0,
		Range:       2,
	}
	modes := []*ClassSkillProfile{
		{Mode: ClassSkillDamage, Target: TargetEnemy, DamageMult: 1.0, ExtraShotChance: 100, ExtraShotDamagePct: 50},
		{Mode: ClassSkillHeal, Target: TargetTeam, HealMult: 1.0},
		{Mode: ClassSkillCleanse, Target: TargetTeam, CleanseChance: 100, CleanseLimit: 1},
		{Mode: ClassSkillHealCleanse, Target: TargetTeam, HealMaxHPPct: 10, CleanseChance: 100},
		{Mode: ClassSkillBuff, Target: TargetTeam, Buff: &BuffSpec{ID: 1, Name: "Up", Status: StatusNormal, HasIcon: true}, BuffRounds: 2, BuffRate: 100},
		{Mode: ClassSkillGuard, Target: TargetTeam, Buff: &BuffSpec{ID: 2, Name: "Guard", Status: StatusNormal, HasIcon: true}, BuffRounds: 2},
		{Mode: ClassSkillBerserkSoul, Target: TargetTeam, Buff: &BuffSpec{ID: 3, Name: "Berserk", Status: StatusNormal, HasIcon: true}, BuffRounds: 2},
		{Mode: ClassSkillDrainMP, Target: TargetEnemy, DrainTargetMPPct: 20, DrainCasterMPPct: 20},
		{Mode: ClassSkillRandomStrike, Target: TargetEnemy, RandomStrikeChance: 0},
	}
	for i, profile := range modes {
		tp := NewTurnProcessor(b, &fakeSkillGetter{infos: map[int]*SkillInfo{
			9300: {Template: sk, CombatTarget: profile.Target, AreaSize: 1, Class: profile},
		}})
		actions := tp.executeSkill(actor, &BattleCommand{
			ActorID: actor.ID, TargetID: enemies[0].ID, ActionType: ClientActionSkill, SkillID: 9300,
		})
		assertPlaybackContract(t, BuildPlaybackRounds(actions))
		if i == 0 {
			bullets := 0
			for _, step := range BuildPlaybackRounds(actions) {
				for _, dto := range step {
					if s, _ := dto["sSObj"].(map[string]interface{}); s["bullet"] == 2080130000407 {
						bullets++
					}
				}
			}
			if bullets < 2 {
				t.Fatalf("extra shot must emit its own bullet step, got %d", bullets)
			}
		}
	}

	b2, actor2, enemies2 := newFix74Arena(1, 5000)
	tp2 := NewTurnProcessor(b2, nil)
	assertPlayable(t, tp2.executeCatch(actor2, &BattleCommand{ActorID: actor2.ID, TargetID: enemies2[0].ID, ActionType: ClientActionCatch}))
	assertPlayable(t, tp2.executeEscape(actor2, false))
}
