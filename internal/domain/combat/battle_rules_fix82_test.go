// FIX_82 battle rules: ordinary battles keep 30 rounds, and each special rule changes exactly one thing.
package combat

import (
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

var plainHits = &fakeSkillGetter{infos: map[int]*SkillInfo{1001: {
	Template: &domainskill.SkillTemplate{ID: 1001, SkillType: domainskill.SkillTypePhysical, Multiplier: 1, Range: 1},
}}}

func ruledBattle(rules *BattleRules, enemies ...*Participant) (*Battle, *Participant) {
	b := NewBattle(BattleTypePVE, 621)
	if rules != nil {
		b.BossCtx = &BossContext{Rules: rules}
	}
	hero := NewParticipant("1", "hero", SidePlayer, false)
	hero.EntityType, hero.EntityID = ParticipantTypeCharacter, 1
	hero.MaxHP, hero.CurrentHP, hero.Attack, hero.Hit, hero.Speed = 1000, 1000, 10, 100, 500
	b.AddParticipant(hero)
	for i, e := range enemies {
		e.Position = 10 + i
		b.AddParticipant(e)
	}
	b.Start()
	return b, hero
}

func foe(id string, creatureID, hp, bossFlag int) *Participant {
	p := NewParticipant(id, id, SideEnemy, true)
	p.EntityType, p.EntityID = ParticipantTypeCreature, int64(creatureID)
	p.MaxHP, p.CurrentHP, p.Attack, p.Hit, p.BossFlag = hp, hp, 1, 100, bossFlag
	return p
}

func idleRound(b *Battle) *RoundResult {
	tp := NewTurnProcessor(b, plainHits)
	tp.SetCommand(&BattleCommand{ActorID: "1", ActionType: ClientActionTimeout})
	return tp.ProcessRound()
}

func fall(p *Participant) {
	p.TakeDamage(p.CurrentHP)
}

func TestRoundLimitIsThirtyUnlessTheBattleSaysOtherwise(t *testing.T) {
	for _, c := range []struct {
		name  string
		rules *BattleRules
		want  int
	}{
		{"ordinary battle", nil, 30},
		{"rules without a limit", &BattleRules{}, 30},
		{"sunken fight", &BattleRules{MaxRounds: 20}, 20},
		{"window end is the limit", &BattleRules{MaxRounds: 20, WinFrom: 3, WinTo: 6}, 6},
	} {
		b, hero := ruledBattle(c.rules, foe("a", 1, 1_000_000, 1))
		hero.MaxHP, hero.CurrentHP = 1_000_000, 1_000_000
		rounds := 0
		for {
			rounds++
			if res := idleRound(b); res.BattleEnded {
				if res.Winner != SideEnemy {
					t.Fatalf("%s: running out of rounds must lose", c.name)
				}
				break
			}
		}
		if rounds != c.want {
			t.Fatalf("%s lasted %d rounds, want %d", c.name, rounds, c.want)
		}
	}
}

func TestWinningOutsideTheWindowLoses(t *testing.T) {
	for round, want := range map[int]Side{2: SideEnemy, 3: SidePlayer, 6: SidePlayer} {
		b, _ := ruledBattle(&BattleRules{WinFrom: 3, WinTo: 6}, foe("a", 1, 10, 1))
		b.CurrentRound = round
		fall(b.GetParticipant("a"))
		if ended, winner := b.CheckVictory(); !ended || winner != want {
			t.Fatalf("round %d: ended=%v winner=%v, want winner %v", round, ended, winner, want)
		}
	}
}

func TestCaptiveMustLiveAndNeverFights(t *testing.T) {
	rules := &BattleRules{CaptiveID: 2346}
	b, hero := ruledBattle(rules, foe("a", 1, 10, 1), foe("sailor", 2346, 10, 2))
	sailor := b.GetParticipant("sailor")
	sailor.Attack = 1_000_000
	idleRound(b)
	if !hero.IsAlive {
		t.Fatal("the tied sailor must not attack")
	}
	for range 50 {
		if got := SelectFrontlineTarget(b, SideEnemy); got.ID != "a" {
			t.Fatalf("pets and auto fight picked %s", got.ID)
		}
	}
	fall(b.GetParticipant("a"))
	if ended, winner := b.CheckVictory(); !ended || winner != SidePlayer {
		t.Fatalf("only the sailor is left: ended=%v winner=%v", ended, winner)
	}
	b2, _ := ruledBattle(rules, foe("a", 1, 10, 1), foe("sailor", 2346, 10, 2))
	fall(b2.GetParticipant("sailor"))
	if ended, winner := b2.CheckVictory(); !ended || winner != SideEnemy {
		t.Fatalf("a dead sailor loses the fight: ended=%v winner=%v", ended, winner)
	}
}

func TestMineMustFallBeforeItsRound(t *testing.T) {
	rules := &BattleRules{DeadlineID: 2348, DeadlineRound: 4}
	for _, defused := range []bool{false, true} {
		b, _ := ruledBattle(rules, foe("a", 1, 1_000_000, 1), foe("mine", 2348, 10, 2))
		if defused {
			fall(b.GetParticipant("mine"))
		}
		rounds := 0
		for rounds < 6 {
			rounds++
			if res := idleRound(b); res.BattleEnded {
				if res.Winner != SideEnemy {
					t.Fatal("a standing mine must lose the fight")
				}
				break
			}
		}
		if !defused && rounds != 3 {
			t.Fatalf("mine went off after round %d, want before round 4", rounds)
		}
		if defused && rounds != 6 {
			t.Fatalf("a defused mine ended the fight at round %d", rounds)
		}
	}
}

func TestJellyfishMustFallInOrder(t *testing.T) {
	order := []int{2354, 2352, 2353}
	fight := func() *Battle {
		b, _ := ruledBattle(&BattleRules{KillOrder: order}, foe("red", 2352, 10, 1), foe("blue", 2353, 10, 2), foe("green", 2354, 10, 2))
		return b
	}
	b := fight()
	if got := SelectRandomTarget(b, SideEnemy); got.ID != "green" {
		t.Fatalf("auto fight must follow the stele, picked %s", got.ID)
	}
	for _, id := range []string{"green", "red"} {
		fall(b.GetParticipant(id))
		if ended, _ := b.CheckVictory(); ended {
			t.Fatalf("fight ended after %s", id)
		}
	}
	fall(b.GetParticipant("blue"))
	if ended, winner := b.CheckVictory(); !ended || winner != SidePlayer {
		t.Fatal("right order must win")
	}
	b = fight()
	fall(b.GetParticipant("red"))
	if ended, winner := b.CheckVictory(); !ended || winner != SideEnemy {
		t.Fatal("wrong order must lose at once")
	}
}

func TestTideHealsTheTeamOnly(t *testing.T) {
	b, hero := ruledBattle(&BattleRules{TeamHealPct: 5}, foe("a", 1, 1000, 1))
	hero.CurrentHP = 500
	enemy := b.GetParticipant("a")
	enemy.CurrentHP, enemy.Attack, enemy.Hit = 500, 0, 0
	before := hero.CurrentHP
	idleRound(b)
	if hero.CurrentHP <= before || hero.CurrentHP > before+50 {
		t.Fatalf("hero went from %d to %d, want at most +5%%", before, hero.CurrentHP)
	}
	if enemy.CurrentHP != 500 {
		t.Fatalf("the tide healed an enemy to %d", enemy.CurrentHP)
	}
}

func TestTwinsReviveAfterOneFullRound(t *testing.T) {
	b, _ := ruledBattle(&BattleRules{TwinID: 2351, TwinHPPct: 50}, foe("t1", 2351, 1000, 1), foe("t2", 2351, 1000, 2))
	first := b.GetParticipant("t1")
	fall(first)
	idleRound(b)
	if first.IsAlive {
		t.Fatal("a twin must stay down for the round it fell in")
	}
	res := idleRound(b)
	if !first.IsAlive || first.CurrentHP != 500 {
		t.Fatalf("twin alive=%v hp=%d, want back with 500", first.IsAlive, first.CurrentHP)
	}
	shown := false
	for _, a := range res.Actions {
		shown = shown || a.SourceState["reborn"] == 500
	}
	if !shown {
		t.Fatal("the return of the twin was not shown to the client")
	}
	fall(first)
	idleRound(b)
	fall(b.GetParticipant("t2"))
	if ended, winner := b.CheckVictory(); !ended || winner != SidePlayer {
		t.Fatal("both twins down must win")
	}
}

func TestBossChangesSkillsAndGuardsAtHalf(t *testing.T) {
	rules := &BattleRules{PhaseHPPct: 50, PhaseSkills: [][]int{{0}, {3727}}}
	b, _ := ruledBattle(rules, foe("king", 2360, 1000, 1), foe("guard", 2363, 300, 2))
	king, guard := b.GetParticipant("king"), b.GetParticipant("guard")
	fall(guard)
	king.CurrentHP = 501
	idleRound(b)
	if guard.IsAlive || b.ruledCommand(king) != nil {
		t.Fatal("nothing changes above half health")
	}
	king.CurrentHP = 500
	idleRound(b)
	if !guard.IsAlive || guard.CurrentHP != 300 {
		t.Fatalf("guard alive=%v hp=%d at half health", guard.IsAlive, guard.CurrentHP)
	}
	if cmd := b.ruledCommand(king); cmd == nil || cmd.SkillID != 3727 {
		t.Fatalf("phase 2 command = %+v", cmd)
	}
	fall(guard)
	idleRound(b)
	if guard.IsAlive {
		t.Fatal("guards return only once")
	}
}

func TestReflectingCrabHurtsTheAttacker(t *testing.T) {
	b, hero := ruledBattle(&BattleRules{}, foe("crab", 2358, 1000, 1))
	crab := b.GetParticipant("crab")
	crab.ReflectPct = 20
	tp := NewTurnProcessor(b, plainHits)
	if got := tp.buffedDamage(hero, crab, nil, 100); got != 100 {
		t.Fatalf("crab took %d", got)
	}
	if hero.CurrentHP != 980 {
		t.Fatalf("hero has %d, want 980", hero.CurrentHP)
	}
}

func TestRevivableBodiesStayOnTheField(t *testing.T) {
	die := func() []*BattleAction { return []*BattleAction{{ActionType: ActionTypeDie, IsNPC: true}} }
	for _, c := range []struct {
		rules *BattleRules
		want  int
	}{{nil, 10120}, {&BattleRules{MaxRounds: 20}, 10120}, {&BattleRules{TwinID: 2351}, 4}, {&BattleRules{PhaseHPPct: 50}, 4}} {
		b, _ := ruledBattle(c.rules, foe("a", 1, 10, 1))
		actions := die()
		NewTurnProcessor(b, plainHits).keepBodies(actions)
		if got := actions[0].ActionTypeToBehavior(); got != c.want {
			t.Fatalf("rules %+v: death behaviour %d, want %d", c.rules, got, c.want)
		}
	}
}
