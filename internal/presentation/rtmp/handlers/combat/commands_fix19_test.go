// Regression tests ensuring empty-ping auto-defend never triggers on round 2 or later.
package combat

import (
	"testing"

	combatdomain "mcgame-server/internal/domain/combat"
)

func TestShouldAutoDefendEmptyPing_StrictlyRoundOneEvenWithAlivePlayers(t *testing.T) {
	b := combatdomain.NewBattle(combatdomain.BattleTypePVE, 1)
	b.Start()
	p := combatdomain.NewParticipant("1", "Hero", combatdomain.SidePlayer, false)
	p.EntityType = combatdomain.ParticipantTypeCharacter
	p.EntityID = 1
	p.IsAlive = true
	b.AddParticipant(p)

	if !shouldAutoDefendEmptyPing(b) {
		t.Fatalf("expected round 1 before bootstrap to auto-defend")
	}

	b.CurrentRound = 2
	if shouldAutoDefendEmptyPing(b) {
		t.Fatalf("expected round 2 empty ping NOT to auto-defend even with alive players")
	}
}
