// FIX_61 Part B1 tests: battle start sends onUPP {currentSp: MaxSP} before onBattleStart across solo, group, and PvP
// battles, and battle end restores the character's saved SP without persisting battle SP spending.
package combat

import (
	"testing"

	combatdomain "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func TestFIX61_BattleStartSendsFullSPCallback(t *testing.T) {
	for _, tc := range []struct {
		name  string
		parts []*combatdomain.Participant
	}{
		{
			name: "solo_pve",
			parts: []*combatdomain.Participant{
				{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 42, HasSavedSP: true},
				{ID: "100", EntityID: 100, EntityType: combatdomain.ParticipantTypeCreature, Side: combatdomain.SideEnemy, IsAlive: true},
			},
		},
		{
			name: "group_pve",
			parts: []*combatdomain.Participant{
				{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 20, HasSavedSP: true},
				{ID: "2", EntityID: 2, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 80, HasSavedSP: true},
			},
		},
		{
			name: "pvp",
			parts: []*combatdomain.Participant{
				{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 10, HasSavedSP: true},
				{ID: "2", EntityID: 2, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SideEnemy, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 90, HasSavedSP: true},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := &callbackRecorder{}
			sendBattleStartCallbacks(rec, "1", tc.parts, zap.NewNop())
			if len(rec.calls) < 2 {
				t.Fatalf("expected onUPP and onSetCharState, got %v", rec.calls)
			}
			first := rec.calls[0]
			if first.method != "onUPP" {
				t.Fatalf("first callback = %q, want onUPP", first.method)
			}
			payload, ok := first.args[0].(map[string]interface{})
			if !ok || payload["currentSp"] != 150 {
				t.Fatalf("onUPP payload = %#v, want currentSp=150", first.args[0])
			}
		})
	}
}

func TestFIX61_PersistedSPDoesNotUseBattleSP(t *testing.T) {
	p := &combatdomain.Participant{
		ID:         "1",
		EntityID:   1,
		EntityType: combatdomain.ParticipantTypeCharacter,
		Side:       combatdomain.SidePlayer,
		MaxSP:      150,
		CurrentSP:  0,
		SavedSP:    77,
		HasSavedSP: true,
	}
	if got := p.PersistedSP(); got != 77 {
		t.Fatalf("PersistedSP() = %d, want 77", got)
	}
}
