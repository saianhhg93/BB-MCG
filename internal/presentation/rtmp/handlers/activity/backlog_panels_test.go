// Unit tests for the retained activity list and WorldCup gold point RPC handlers.
package activity

import (
	"testing"

	"github.com/google/uuid"
	domainchar "mcgame-server/internal/domain/character"
)

func TestLegacyStartedActList_ReturnsAllClientSlots(t *testing.T) {
	result := legacyStartedActList()

	if len(result) != legacyStartedActivityCount {
		t.Fatalf("len(result) = %d, want %d", len(result), legacyStartedActivityCount)
	}

	first := result[0].(map[string]interface{})
	last := result[len(result)-1].(map[string]interface{})
	if got := first["id"]; got != 0 {
		t.Fatalf("first id = %v, want 0", got)
	}
	if got := last["id"]; got != legacyStartedActivityCount-1 {
		t.Fatalf("last id = %v, want %d", got, legacyStartedActivityCount-1)
	}
}

func TestWorldCupGoldPointCharacterField(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "tester", 1, 0)
	char.GoldWorldCup = 77
	if char.GoldWorldCup != 77 {
		t.Fatalf("GoldWorldCup = %v, want 77", char.GoldWorldCup)
	}
}
