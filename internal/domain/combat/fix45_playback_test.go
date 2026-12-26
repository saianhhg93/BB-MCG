// FIX_45 regression tests: every action of a round must be playable to its end on the client.
// Updated in FIX_74 to simulate the client's exact step completion counter (BattleStage.as:830).
package combat

import (
	"testing"
	"time"
)

func fix45Battle() (*Battle, *Participant, *Participant, *Participant) {
	b := NewBattle(BattleTypePVE, 1)
	b.Start()
	add := func(id string, side Side, kind ParticipantType, entity int64, position int, npc bool) *Participant {
		p := NewParticipant(id, id, side, npc)
		p.EntityType, p.EntityID, p.Position = kind, entity, position
		p.MaxHP, p.CurrentHP, p.IsAlive = 1000, 1000, true
		p.Attack, p.Hit, p.Speed, p.Level = 10, 1000, 100-position, 10
		b.AddParticipant(p)
		return p
	}
	player := add("1", SidePlayer, ParticipantTypeCharacter, 1, 10, false)
	pet := add("pet_9", SidePlayer, ParticipantTypePet, 9, 15, false)
	pet.OwnerID = 1
	enemy := add("npc_1", SideEnemy, ParticipantTypeCreature, 100, 0, true)
	return b, player, pet, enemy
}

func assertPlaybackContract(t *testing.T, rounds [][]map[string]interface{}) {
	t.Helper()
	for stepIdx, step := range rounds {
		completions := 0
		for actionIdx, dto := range step {
			sSObj, _ := dto["sSObj"].(map[string]interface{})
			tSObj, _ := dto["tSObj"].(map[string]interface{})
			for _, forbidden := range []string{"buffEff", "backEff"} {
				if _, ok := sSObj[forbidden]; ok {
					t.Fatalf("step %d action %d: forbidden field %q in sSObj: %v", stepIdx, actionIdx, forbidden, dto)
				}
				if _, ok := tSObj[forbidden]; ok {
					t.Fatalf("step %d action %d: forbidden field %q in tSObj: %v", stepIdx, actionIdx, forbidden, dto)
				}
			}
			bid, _ := dto["bid"].(int)
			delay, _ := dto["delay"].(int)
			tid, _ := dto["tid"].(int)
			specials := 0
			hasBullet, hasGlobal := false, false
			for _, m := range []map[string]interface{}{sSObj, tSObj} {
				if v, ok := m["bullet"]; ok && v != nil {
					specials++
					hasBullet = true
				}
				if v, ok := m["gfe"]; ok && v != nil {
					specials++
					hasGlobal = true
				}
				if v, ok := m["gbe"]; ok && v != nil {
					specials++
					hasGlobal = true
				}
			}
			if bid != 11500 {
				if specials != 0 {
					t.Fatalf("step %d action %d: bid=%d must not carry bullet/gfe/gbe: %v", stepIdx, actionIdx, bid, dto)
				}
				completions++
			} else {
				if specials != 1 {
					t.Fatalf("step %d action %d: bid=11500 must carry exactly 1 bullet/gfe/gbe, got %d: %v", stepIdx, actionIdx, specials, dto)
				}
				if hasBullet && tid < 0 {
					t.Fatalf("step %d action %d: bullet tid=%d must be >= 0: %v", stepIdx, actionIdx, tid, dto)
				}
				if hasGlobal && delay <= 0 {
					t.Fatalf("step %d action %d: global effect delay=%d must be > 0: %v", stepIdx, actionIdx, delay, dto)
				}
				completions += specials
			}
		}
		if completions != len(step) {
			t.Fatalf("step %d: completions=%d != len(step)=%d: %v", stepIdx, completions, len(step), step)
		}
	}
}

func assertPlayable(t *testing.T, actions []*BattleAction) {
	t.Helper()
	assertPlaybackContract(t, BuildPlaybackRounds(actions))
}

func TestFix45PetCommandsWithoutPetStayPlayable(t *testing.T) {
	for _, action := range []int{ClientActionReturn, ClientActionPet} {
		b, _, pet, _ := fix45Battle()
		b.RemoveParticipant(pet.ID)
		tp := NewTurnProcessor(b, nil)
		tp.SetCommand(&BattleCommand{ActorID: "1", ActionType: action, SelectedPetID: 77})
		result := tp.ProcessRound()
		assertPlayable(t, result.Actions)
		if b.CurrentRound != 2 {
			t.Fatalf("action %d: round = %d, want 2", action, b.CurrentRound)
		}
	}
}

func TestFix45ControlPlaysIdleAndDotReportsHP(t *testing.T) {
	b, player, _, _ := fix45Battle()
	b.StatusManager.AddEffect("1", NewStatusEffect(StatusDizzy, 2, 0, "npc_1"))
	b.StatusManager.AddEffect("1", NewStatusEffect(StatusPoison, 2, 0, "npc_1"))
	tp := NewTurnProcessor(b, nil)
	actions, canAct := tp.beginActorTurn(player)
	if canAct {
		t.Fatal("a stunned actor must not act")
	}
	first := actions[0].ToDTO()
	if first["bid"] != 5 || first["tid"] != player.Position || first["sSObj"].(map[string]interface{})["hHp"] != 950 {
		t.Fatalf("dot dto = %v", first)
	}
	last := actions[len(actions)-1].ToDTO()
	if last["bid"] != 0 || last["sSObj"].(map[string]interface{})["status"] != "Choáng" {
		t.Fatalf("control dto = %v", last)
	}
	assertPlayable(t, actions)
}

func TestFix45DeathMidTurnKeepsRoundGoing(t *testing.T) {
	b, player, pet, enemy := fix45Battle()
	pet.CurrentHP = 10
	b.StatusManager.AddEffect(pet.ID, NewStatusEffect(StatusPoison, 2, 0, enemy.ID))
	tp := NewTurnProcessor(b, nil)
	tp.SetCommand(&BattleCommand{ActorID: player.ID, ActionType: ClientActionDefend})
	tp.SetCommand(&BattleCommand{ActorID: pet.ID, TargetID: enemy.ID, ActionType: ClientActionAttack})
	result := tp.ProcessRound()
	if pet.IsAlive || result.BattleEnded || b.CurrentRound != 2 {
		t.Fatalf("petAlive=%v ended=%v round=%d", pet.IsAlive, result.BattleEnded, b.CurrentRound)
	}
	died := false
	for _, action := range result.Actions {
		died = died || (action.ActionType == ActionTypeDie && action.ActorID == pet.ID)
	}
	if !died {
		t.Fatal("a death by damage over time must play the death action")
	}
}

func TestFix45DotKillingLastEnemyEndsBattle(t *testing.T) {
	b, player, _, enemy := fix45Battle()
	enemy.CurrentHP = 1
	enemy.Speed = 9999
	b.StatusManager.AddEffect(enemy.ID, NewStatusEffect(StatusPoison, 2, 0, player.ID))
	tp := NewTurnProcessor(b, nil)
	tp.SetCommand(&BattleCommand{ActorID: player.ID, ActionType: ClientActionDefend})
	result := tp.ProcessRound()
	if !result.BattleEnded || result.Winner != SidePlayer {
		t.Fatalf("ended=%v winner=%v", result.BattleEnded, result.Winner)
	}
	if b.RoundProcessedAt().IsZero() {
		t.Fatal("round completion must be recorded")
	}
}

func TestFix45SkillOnDeadTargetStaysPlayable(t *testing.T) {
	b, player, _, enemy := fix45Battle()
	second := NewParticipant("npc_2", "npc_2", SideEnemy, true)
	second.EntityType, second.Position = ParticipantTypeCreature, 1
	second.MaxHP, second.CurrentHP, second.IsAlive = 1000, 1000, true
	b.AddParticipant(second)
	enemy.CurrentHP, enemy.IsAlive = 0, false
	tp := NewTurnProcessor(b, nil)
	tp.SetCommand(&BattleCommand{ActorID: player.ID, TargetID: "0", ActionType: ClientActionSkill, SkillID: 1002})
	assertPlayable(t, tp.ProcessRound().Actions)
	if b.CurrentRound != 2 {
		t.Fatalf("round = %d, want 2", b.CurrentRound)
	}
}

func TestFix45PlaybackEstimateGrowsAndIsCapped(t *testing.T) {
	_, player, _, _ := fix45Battle()
	attack := selfAction(1, player, ActionTypeAttack)
	if got := EstimatePlaybackDuration([]*BattleAction{attack}); got != 1400*time.Millisecond {
		t.Fatalf("estimate = %v", got)
	}
	many := make([]*BattleAction, 500)
	for i := range many {
		many[i] = attack
	}
	if got := EstimatePlaybackDuration(many); got != maxPlaybackEstimate {
		t.Fatalf("estimate = %v, want cap", got)
	}
}
