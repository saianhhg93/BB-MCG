// FIX_78 Part D test (#14): verifies Thiên Phệ (DrainMaxMPPct) and Tiêu Lệ (DrainSPFlat)
// only drain when at least one skill hit lands on that specific target, under both legacy and permille formulas.
package combat

import (
	"testing"

	"mcgame-server/internal/domain/skill"
)

func TestFIX78D_ArtifactMissDoesNotDrainMPSP(t *testing.T) {
	for _, permille := range []bool{false, true} {
		mode := "legacy"
		envVal := "0"
		if permille {
			mode = "permille"
			envVal = "1"
		}
		t.Run(mode, func(t *testing.T) {
			t.Setenv("COMBAT_PERMILLE_V2", envVal)

			t.Run("total_miss_mp_and_sp", func(t *testing.T) {
				missesMP := 0
				for i := 0; i < 100; i++ {
					actor := newArtActor("actor", 1, SidePlayer, 10, ParticipantTypeCharacter)
					actor.Hit = -500
					actor.CurrentMP = 200
					t1 := newArtActor("t1", 2, SideEnemy, 0, ParticipantTypeCharacter)
					t1.Dodge = 10000
					mpInfo := &SkillInfo{
						Template: &skill.SkillTemplate{ID: 4802, Name: "Thiên Phệ", SkillType: skill.SkillTypeMagic, AttackCount: 1},
						AreaSize: 1,
						Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, Area: AreaNone, SPCost: 30, DrainMaxMPPct: 50},
					}
					_, tp := newArtFight(artSkillGetter{4802: mpInfo}, actor, t1)
					actions := tp.executeArtifactSkill(actor, &BattleCommand{ActorID: actor.ID, TargetID: t1.ID, SkillID: 4802}, mpInfo)
					if actor.CurrentSP != 120 {
						t.Fatalf("%s actor SP must always be deducted: got %d want 120", mode, actor.CurrentSP)
					}
					if !artifactDamageHitTarget(actions, actor.ID, t1.ID) {
						missesMP++
						if t1.CurrentMP != 1000 {
							t.Fatalf("%s total miss Thiên Phệ drained MP: got %d want 1000", mode, t1.CurrentMP)
						}
					} else if t1.CurrentMP != 500 {
						t.Fatalf("%s hit Thiên Phệ expected MP=500, got %d", mode, t1.CurrentMP)
					}
				}
				if missesMP == 0 {
					t.Fatalf("%s expected at least one miss in 100 high-dodge Thiên Phệ trials", mode)
				}

				missesSP := 0
				for i := 0; i < 100; i++ {
					actor2 := newArtActor("actor2", 1, SidePlayer, 10, ParticipantTypeCharacter)
					actor2.Hit = -500
					t2 := newArtActor("t2", 2, SideEnemy, 0, ParticipantTypeCharacter)
					t2.Dodge = 10000
					spInfo := &SkillInfo{
						Template: &skill.SkillTemplate{ID: 4840, Name: "Tiêu Lệ", SkillType: skill.SkillTypePhysical, AttackCount: 1},
						AreaSize: 1,
						Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, Area: AreaNone, SPCost: 20, DrainSPFlat: 50},
					}
					_, tp2 := newArtFight(artSkillGetter{4840: spInfo}, actor2, t2)
					actions := tp2.executeArtifactSkill(actor2, &BattleCommand{ActorID: actor2.ID, TargetID: t2.ID, SkillID: 4840}, spInfo)
					if actor2.CurrentSP != 130 {
						t.Fatalf("%s actor SP must always be deducted: got %d want 130", mode, actor2.CurrentSP)
					}
					if !artifactDamageHitTarget(actions, actor2.ID, t2.ID) {
						missesSP++
						if t2.CurrentSP != 150 {
							t.Fatalf("%s total miss Tiêu Lệ drained SP: got %d want 150", mode, t2.CurrentSP)
						}
					} else if t2.CurrentSP != 100 {
						t.Fatalf("%s hit Tiêu Lệ expected SP=100, got %d", mode, t2.CurrentSP)
					}
				}
				if missesSP == 0 {
					t.Fatalf("%s expected at least one miss in 100 high-dodge Tiêu Lệ trials", mode)
				}
			})

			t.Run("partial_hit_drains_once", func(t *testing.T) {
				actor := newArtActor("actor", 1, SidePlayer, 10, ParticipantTypeCharacter)
				actor.Hit = 1000
				actor.CurrentMP = 200
				t1 := newArtActor("t1", 2, SideEnemy, 0, ParticipantTypeCharacter)
				mpInfo := &SkillInfo{
					Template: &skill.SkillTemplate{ID: 4802, Name: "Thiên Phệ", SkillType: skill.SkillTypeMagic, AttackCount: 2},
					AreaSize: 1,
					Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, Area: AreaNone, SPCost: 30, DrainMaxMPPct: 50},
				}
				_, tp := newArtFight(artSkillGetter{4802: mpInfo}, actor, t1)
				_ = tp.executeArtifactSkill(actor, &BattleCommand{ActorID: actor.ID, TargetID: t1.ID, SkillID: 4802}, mpInfo)
				if t1.CurrentMP != 500 || actor.CurrentMP != 700 {
					t.Fatalf("%s partial hit must drain once (500 MP): target=%d actor=%d", mode, t1.CurrentMP, actor.CurrentMP)
				}
			})

			t.Run("death_redirect_does_not_drain_new_target", func(t *testing.T) {
				actor := newArtActor("actor", 1, SidePlayer, 10, ParticipantTypeCharacter)
				actor.Hit = 1000
				t1 := newArtActor("t1", 2, SideEnemy, 0, ParticipantTypeCharacter)
				t1.CurrentHP = 1
				t2 := newArtActor("t2", 3, SideEnemy, 1, ParticipantTypeCharacter)
				t2.Dodge = 10000
				mpInfo := &SkillInfo{
					Template: &skill.SkillTemplate{ID: 4802, Name: "Thiên Phệ", SkillType: skill.SkillTypeMagic, AttackCount: 2},
					AreaSize: 1,
					Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, Area: AreaNone, SPCost: 30, DrainMaxMPPct: 50},
				}
				_, tp := newArtFight(artSkillGetter{4802: mpInfo}, actor, t1, t2)
				_ = tp.executeArtifactSkill(actor, &BattleCommand{ActorID: actor.ID, TargetID: t1.ID, SkillID: 4802}, mpInfo)
				if t2.CurrentMP != 1000 {
					t.Fatalf("%s death redirect drained t2 MP despite missing t2: got %d want 1000", mode, t2.CurrentMP)
				}
			})

			t.Run("zero_damage_hit_still_drains", func(t *testing.T) {
				actor := newArtActor("actor", 1, SidePlayer, 10, ParticipantTypeCharacter)
				actor.Hit = 1000
				t1 := newArtActor("t1", 2, SideEnemy, 0, ParticipantTypeCharacter)
				mpInfo := &SkillInfo{
					Template: &skill.SkillTemplate{ID: 4802, Name: "Thiên Phệ", SkillType: skill.SkillTypeMagic, AttackCount: 1},
					AreaSize: 1,
					Artifact: &ArtifactSkillProfile{Class: ArtifactSkillDamage, Target: TargetEnemy, Area: AreaNone, SPCost: 30, DrainMaxMPPct: 50},
				}
				_, tp := newArtFight(artSkillGetter{4802: mpInfo}, actor, t1)
				tp.defendingIDs[t1.ID] = true
				_ = tp.executeArtifactSkill(actor, &BattleCommand{ActorID: actor.ID, TargetID: t1.ID, SkillID: 4802}, mpInfo)
				if t1.CurrentMP != 500 {
					t.Fatalf("%s defended hit must still drain MP: got %d want 500", mode, t1.CurrentMP)
				}
			})
		})
	}
}
