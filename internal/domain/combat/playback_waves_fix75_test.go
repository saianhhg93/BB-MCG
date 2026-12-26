// FIX_75 Part A wave grouping tests: verifies 2x2, 5x2, 10x4 matrices, exact wave counts,
// overflow target switching HP monotonicity, sequential single-target kill chains,
// intervening reactions breaking clusters, caster state merging, and playback contract.
package combat

import (
	"fmt"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func makeWaveSkillActions(targets, hits int, bullet, gfe, gms int) []*BattleAction {
	var actions []*BattleAction
	hp := make([]int, targets)
	for i := range hp {
		hp[i] = 5000
	}
	for t := 0; t < targets; t++ {
		tid := fmt.Sprintf("e%d", t+1)
		for h := 0; h < hits; h++ {
			dmg := 100 + h*10 + t
			hp[t] -= dmg
			name := ""
			front := 0
			if h == 0 {
				name = "WaveSkill"
				front = 2080130010007
			}
			actions = append(actions,
				&BattleAction{
					Round: 1, ActorID: "1", ActorPosition: 10, ActorNewMP: 90 - t,
					TargetID: tid, TargetPosition: t, ActionType: ActionTypeSkill, BehaviorID: 7,
					SkillID: 8801, SkillType: domainskill.SkillTypeMagic, SkillName: name,
					FrontEffID: front, SkillEffID: 2080130000422, BulletID: bullet,
					GlobalFrontEffID: gfe, GlobalEffMS: gms, HitIndex: h,
					Damage: dmg, TargetNewHP: hp[t], TargetDisplayHP: hp[t], HasDisplayHP: true,
				},
				&BattleAction{Round: 1, ActorID: tid, ActorPosition: t, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
				&BattleAction{Round: 1, ActorID: tid, ActorPosition: t, TargetID: tid, TargetPosition: t, ActionType: ActionTypeIdle},
			)
		}
	}
	actions = append(actions, &BattleAction{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack})
	return actions
}

func TestFIX75A_WaveMatrixContractAnd2x2Counts(t *testing.T) {
	prev := usePermilleV2
	t.Cleanup(func() { usePermilleV2 = prev })

	for _, dims := range [][2]int{{2, 2}, {5, 2}, {10, 4}} {
		for _, ec := range []struct {
			name   string
			bullet int
			gfe    int
			gms    int
		}{
			{"none", 0, 0, 0},
			{"bullet", 2080130100005, 0, 0},
			{"gfe", 0, 2080130000403, 460},
			{"bullet_gfe", 2080130100005, 2080130000403, 460},
		} {
			for _, permille := range []bool{false, true} {
				usePermilleV2 = permille
				actions := makeWaveSkillActions(dims[0], dims[1], ec.bullet, ec.gfe, ec.gms)
				rounds := BuildPlaybackRounds(actions)
				assertPlaybackContract(t, rounds)

				castSteps, bulletSteps, hurtSteps, gfeCount := 0, 0, 0, 0
				for _, step := range rounds {
					isCast, isBullet, isHurt := false, false, false
					seenHurt := map[int]bool{}
					for _, dto := range step {
						bid, _ := dto["bid"].(int)
						s, _ := dto["sSObj"].(map[string]interface{})
						if bid == 7 {
							isCast = true
						}
						if s["gfe"] != nil {
							gfeCount++
						}
						if s["bullet"] != nil {
							isBullet = true
						}
						if _, ok := s["hHp"]; ok {
							isHurt = true
							sid, _ := dto["sid"].(int)
							if seenHurt[sid] {
								t.Fatalf("%dx%d/%s/p=%v: unit pos %d hit twice in same hurt step", dims[0], dims[1], ec.name, permille, sid)
							}
							seenHurt[sid] = true
						}
					}
					if isCast {
						castSteps++
					}
					if isBullet {
						bulletSteps++
					}
					if isHurt {
						hurtSteps++
					}
				}
				if castSteps != dims[1] || hurtSteps != dims[1] {
					t.Fatalf("%dx%d/%s/p=%v: casts=%d hurts=%d, want %d", dims[0], dims[1], ec.name, permille, castSteps, hurtSteps, dims[1])
				}
				if ec.bullet > 0 && bulletSteps != dims[1] {
					t.Fatalf("%dx%d/%s/p=%v: bulletSteps=%d, want %d", dims[0], dims[1], ec.name, permille, bulletSteps, dims[1])
				}
				if ec.gfe > 0 && gfeCount != 1 {
					t.Fatalf("%dx%d/%s/p=%v: gfeCount=%d, want 1", dims[0], dims[1], ec.name, permille, gfeCount)
				}
				if dims[0] == 2 && dims[1] == 2 && ec.bullet > 0 && ec.gfe > 0 {
					firstSrc := rounds[0][0]["sSObj"].(map[string]interface{})
					if firstSrc["uMp"] != 89 || firstSrc["skill"] != "WaveSkill" {
						t.Fatalf("wave 1 caster state = %#v, want last uMp=89 and skill=WaveSkill", firstSrc)
					}
					for _, step := range rounds[1:] {
						for _, dto := range step {
							if dto["bid"] == 7 {
								s := dto["sSObj"].(map[string]interface{})
								if s["uMp"] != nil || s["skill"] != nil || s["frontEff"] != nil {
									t.Fatalf("later wave cast must omit caster state: %#v", s)
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestFIX75A_OverflowMonotonicityAndSingleTargetChain(t *testing.T) {
	actions := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8802, SkillName: "Storm", HitIndex: 0, Damage: 100, TargetNewHP: 50, TargetDisplayHP: 50, HasDisplayHP: true},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8802, HitIndex: 1, Damage: 100, TargetNewHP: 0, TargetDisplayHP: -50, HasDisplayHP: true},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeDie, IsNPC: true},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t3", TargetPosition: 2, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8802, HitIndex: 2, Damage: 100, TargetNewHP: 400, TargetDisplayHP: 400, HasDisplayHP: true},
		{Round: 1, ActorID: "t3", ActorPosition: 2, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t3", ActorPosition: 2, TargetID: "t3", TargetPosition: 2, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t3", TargetPosition: 2, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8802, SkillName: "Storm", HitIndex: 0, Damage: 100, TargetNewHP: 300, TargetDisplayHP: 300, HasDisplayHP: true},
		{Round: 1, ActorID: "t3", ActorPosition: 2, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t3", ActorPosition: 2, TargetID: "t3", TargetPosition: 2, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t3", TargetPosition: 2, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8802, HitIndex: 1, Damage: 100, TargetNewHP: 200, TargetDisplayHP: 200, HasDisplayHP: true},
		{Round: 1, ActorID: "t3", ActorPosition: 2, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t3", ActorPosition: 2, TargetID: "t3", TargetPosition: 2, ActionType: ActionTypeIdle},
	}
	rounds := BuildPlaybackRounds(actions)
	assertPlaybackContract(t, rounds)

	t3Last := 500
	for _, step := range rounds {
		t3Seen := 0
		for _, dto := range step {
			s, _ := dto["sSObj"].(map[string]interface{})
			ts, _ := dto["tSObj"].(map[string]interface{})
			if hp, ok := s["hHp"].(int); ok && dto["sid"] == 2 {
				t3Seen++
				if hp > t3Last {
					t.Fatalf("T3 display HP increased from %d to %d", t3Last, hp)
				}
				t3Last = hp
			} else if hp, ok := ts["hHp"].(int); ok && dto["tid"] == 2 {
				t3Seen++
				if hp > t3Last {
					t.Fatalf("T3 display HP increased from %d to %d", t3Last, hp)
				}
				t3Last = hp
			}
		}
		if t3Seen > 1 {
			t.Fatalf("T3 hit %d times in one hurt step", t3Seen)
		}
	}
	if t3Last != 200 {
		t.Fatalf("T3 final display HP = %d, want 200", t3Last)
	}

	chain := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8803, SkillName: "DoLong", HitIndex: 0, Damage: 200, TargetNewHP: 0, TargetDisplayHP: -50, HasDisplayHP: true},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeDie, IsNPC: true},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t2", TargetPosition: 1, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8803, HitIndex: 1, Damage: 200, TargetNewHP: 300, TargetDisplayHP: 300, HasDisplayHP: true},
		{Round: 1, ActorID: "t2", ActorPosition: 1, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t2", ActorPosition: 1, TargetID: "t2", TargetPosition: 1, ActionType: ActionTypeIdle},
	}
	chainRounds := BuildPlaybackRounds(chain)
	assertPlaybackContract(t, chainRounds)
	for _, step := range chainRounds {
		hurtCount := 0
		for _, dto := range step {
			if dto["bid"] == 5 {
				hurtCount++
			}
		}
		if hurtCount > 1 {
			t.Fatalf("single-target kill chain merged into multi-target hurt step: %#v", step)
		}
	}
}

func TestFIX75A_MissAndInterveningActionBreak(t *testing.T) {
	actions := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8804, SkillName: "Split", HitIndex: 0, IsMiss: true},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8804, HitIndex: 1, Damage: 50, TargetNewHP: 450, TargetDisplayHP: 450, HasDisplayHP: true},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "t1", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "t1", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeAttack, Damage: 20, TargetNewHP: 480, TargetDisplayHP: 480, HasDisplayHP: true},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "t2", TargetPosition: 1, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 8804, SkillName: "Split", HitIndex: 0, Damage: 50, TargetNewHP: 450, TargetDisplayHP: 450, HasDisplayHP: true},
		{Round: 1, ActorID: "t2", ActorPosition: 1, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "t2", ActorPosition: 1, TargetID: "t2", TargetPosition: 1, ActionType: ActionTypeIdle},
	}
	rounds := BuildPlaybackRounds(actions)
	assertPlaybackContract(t, rounds)

	counterIdx, t2Idx := -1, -1
	for i, step := range rounds {
		for _, dto := range step {
			if dto["bid"] == 3 && dto["sid"] == 0 {
				counterIdx = i
			}
			if dto["sid"] == 1 && dto["bid"] == 5 {
				t2Idx = i
			}
		}
	}
	if !(counterIdx >= 0 && t2Idx > counterIdx) {
		t.Fatalf("intervening counter was reordered: counterIdx=%d t2Idx=%d", counterIdx, t2Idx)
	}
}

type fix75WaveSkillGetter struct {
	info *SkillInfo
}

func (g fix75WaveSkillGetter) GetSkillInfo(id int) *SkillInfo {
	if g.info != nil && g.info.Template != nil && g.info.Template.ID == id {
		return g.info
	}
	return nil
}

func (g fix75WaveSkillGetter) GetCreatureSkillIDs(int) []int { return nil }

func TestFIX75A_RealBuilderAssignsHitIndexLegacyAndPermille(t *testing.T) {
	prev := usePermilleV2
	t.Cleanup(func() { usePermilleV2 = prev })

	for _, permille := range []bool{false, true} {
		usePermilleV2 = permille
		b := NewBattle(BattleTypePVE, 1)
		b.Start()

		caster := NewParticipant("1", "Mage", SidePlayer, false)
		caster.EntityType, caster.EntityID, caster.Position = ParticipantTypeCharacter, 1, 10
		caster.MaxHP, caster.CurrentHP, caster.MaxMP, caster.CurrentMP = 5000, 5000, 1000, 1000
		caster.Attack, caster.MagicAttack, caster.Hit, caster.Speed, caster.Level, caster.IsAlive = 500, 500, 1000, 100, 50, true

		e1 := NewParticipant("e1", "Mob1", SideEnemy, true)
		e1.EntityType, e1.EntityID, e1.Position = ParticipantTypeCreature, 101, 0
		e1.MaxHP, e1.CurrentHP, e1.Defense, e1.MagicDefense, e1.Dodge, e1.Speed, e1.Level, e1.IsAlive = 10000, 10000, 50, 50, 0, 10, 50, true

		e2 := NewParticipant("e2", "Mob2", SideEnemy, true)
		e2.EntityType, e2.EntityID, e2.Position = ParticipantTypeCreature, 102, 1
		e2.MaxHP, e2.CurrentHP, e2.Defense, e2.MagicDefense, e2.Dodge, e2.Speed, e2.Level, e2.IsAlive = 10000, 10000, 50, 50, 0, 10, 50, true

		b.AddParticipant(caster)
		b.AddParticipant(e1)
		b.AddParticipant(e2)

		info := &SkillInfo{
			Template: &domainskill.SkillTemplate{
				ID:          8899,
				Name:        "WaveTest",
				SkillType:   domainskill.SkillTypeMagic,
				AttackCount: 3,
				Multiplier:  1.0,
				FrontEffID:  2080130010007,
				SkillEffID:  2080130000422,
				BulletID:    2080130100005,
				GlobalEffID: 2080130000403,
				GlobalEffMS: 460,
			},
			CombatTarget: TargetAllEnemy,
			AreaType:     AreaNone,
		}
		tp := NewTurnProcessor(b, fix75WaveSkillGetter{info: info})
		tp.SetCommand(&BattleCommand{ActorID: caster.ID, TargetID: e1.ID, ActionType: ClientActionSkill, SkillID: 8899})
		res := tp.ProcessNextActor()

		gotHits := map[string][]int{}
		for _, act := range res.Actions {
			if act.ActionType == ActionTypeSkill {
				gotHits[act.TargetID] = append(gotHits[act.TargetID], act.HitIndex)
			}
		}
		for _, tid := range []string{"e1", "e2"} {
			seq := gotHits[tid]
			if len(seq) != 3 || seq[0] != 0 || seq[1] != 1 || seq[2] != 2 {
				t.Fatalf("permille=%v target=%s HitIndex=%v, want [0 1 2]", permille, tid, seq)
			}
		}

		rounds := BuildPlaybackRounds(res.Actions)
		assertPlaybackContract(t, rounds)

		castSteps, bulletSteps, hurtSteps, gfeCount := 0, 0, 0, 0
		for _, step := range rounds {
			isCast, isBullet, isHurt := false, false, false
			seenHurt := map[int]bool{}
			for _, dto := range step {
				s, _ := dto["sSObj"].(map[string]interface{})
				if dto["bid"] == 7 {
					isCast = true
				}
				if s["gfe"] != nil {
					gfeCount++
				}
				if s["bullet"] != nil {
					isBullet = true
				}
				if _, ok := s["hHp"]; ok {
					isHurt = true
					sid, _ := dto["sid"].(int)
					if seenHurt[sid] {
						t.Fatalf("permille=%v pos %d hit twice in one hurt step", permille, sid)
					}
					seenHurt[sid] = true
				}
			}
			if isCast {
				castSteps++
			}
			if isBullet {
				bulletSteps++
			}
			if isHurt {
				hurtSteps++
				if len(seenHurt) != 2 {
					t.Fatalf("permille=%v hurt step hit %d targets, want 2", permille, len(seenHurt))
				}
			}
		}
		if castSteps != 3 || bulletSteps != 3 || hurtSteps != 3 || gfeCount != 1 {
			t.Fatalf("permille=%v steps cast=%d bullet=%d hurt=%d gfe=%d, want 3/3/3/1", permille, castSteps, bulletSteps, hurtSteps, gfeCount)
		}
	}
}
