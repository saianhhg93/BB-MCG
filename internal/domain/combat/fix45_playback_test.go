// FIX_45 regression tests: every action of a round must be playable to its end on the client.
// Behaviour 11500 never reports its end, so it may only appear with a bullet aimed at a target.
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

func assertPlayable(t *testing.T, actions []*BattleAction) {
	t.Helper()
	for _, step := range BuildPlaybackRounds(actions) {
		for _, dto := range step {
			state, _ := dto["sSObj"].(map[string]interface{})
			if dto["bid"] == 11500 && (state["bullet"] == nil || dto["tid"] == -1) {
				t.Fatalf("action never ends on the client: %v", dto)
			}
		}
	}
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
