// Regression test verifying disconnect of a dead party member keeps the battle active when teammates remain alive.
package combat

import (
	"context"
	"testing"

	domaincharacter "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func TestHandleCharacterDisconnect_DeadMemberKeepsGroupBattleAlive(t *testing.T) {
	battleRepo := newTestBattleRepo()
	charRepo := &testCharacterRepo{character: &domaincharacter.Character{ID: 1}}
	svc := NewService(battleRepo, &testBattleLogRepo{}, nil, charRepo, nil, &testPetRepo{}, zap.NewNop())

	b := domaincombat.NewBattle(domaincombat.BattleTypePVE, 1)
	b.Start()

	deadLeader := domaincombat.NewParticipant("1", "DeadLeader", domaincombat.SidePlayer, false)
	deadLeader.EntityType = domaincombat.ParticipantTypeCharacter
	deadLeader.EntityID = 1
	deadLeader.IsAlive = false
	deadLeader.CurrentHP = 0
	b.AddParticipant(deadLeader)

	aliveMate := domaincombat.NewParticipant("2", "AliveMate", domaincombat.SidePlayer, false)
	aliveMate.EntityType = domaincombat.ParticipantTypeCharacter
	aliveMate.EntityID = 2
	aliveMate.IsAlive = true
	b.AddParticipant(aliveMate)

	enemy := domaincombat.NewParticipant("npc_1", "Boss", domaincombat.SideEnemy, true)
	enemy.EntityType = domaincombat.ParticipantTypeCreature
	enemy.EntityID = 100
	enemy.IsAlive = true
	b.AddParticipant(enemy)

	if err := battleRepo.Store(b); err != nil {
		t.Fatalf("Store battle: %v", err)
	}

	battleID, battleEnded, err := svc.HandleCharacterDisconnect(context.Background(), 1)
	if err != nil {
		t.Fatalf("HandleCharacterDisconnect error: %v", err)
	}
	if battleID != b.ID || battleEnded {
		t.Fatalf("expected dead member disconnect to keep party battle %q active, got id=%q ended=%v", b.ID, battleID, battleEnded)
	}
	if !b.IsActive() {
		t.Fatalf("expected battle to remain active")
	}
	if b.HasAllPlayerCommands() {
		t.Fatalf("expected HasAllPlayerCommands false before alive mate acts")
	}
	pending := b.GetPendingCommands()
	pending["2"] = &domaincombat.BattleCommand{ActorID: "2", ActionType: domaincombat.ClientActionAttack}
	b.SetPendingCommands(pending)
	if !b.HasAllPlayerCommands() {
		t.Fatalf("expected HasAllPlayerCommands true once remaining alive player submitted command")
	}
}
