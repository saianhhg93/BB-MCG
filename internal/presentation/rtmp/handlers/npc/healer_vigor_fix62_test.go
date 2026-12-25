// FIX_62(B): NPC healer refills character CurrentSP to MaxSP and pushes currentSp in onUPP;
// SpendVigor reduces Vigor without touching CurrentSP.
package npc

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestFIX62B_NpcHealRefillsCharacterSP(t *testing.T) {
	char := &domainchar.Character{
		ID:        1,
		Name:      "Hero",
		Level:     50,
		MaxHP:     1000,
		CurrentHP: 500,
		MaxMP:     500,
		CurrentMP: 250,
		MaxSP:     stats.FixedMaxSP,
		CurrentSP: 12,
		MoneyBind: 100000,
	}
	charRepo := &npcHealCharacterRepo{char: char}
	h := &Handler{
		charService: appchar.NewService(charRepo, zap.NewNop()),
		logger:      zap.NewNop(),
	}
	tr := &npcSPTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("1")
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	if _, err := h.handleNpcHeal(ctx, 1, 1); err != nil {
		t.Fatalf("handleNpcHeal: %v", err)
	}
	if charRepo.char.CurrentSP != stats.FixedMaxSP {
		t.Fatalf("CurrentSP = %d, want %d", charRepo.char.CurrentSP, stats.FixedMaxSP)
	}
	foundSP := false
	for _, call := range tr.calls {
		if call.method == "onUPP" {
			if payload, ok := call.args[0].(map[string]interface{}); ok && payload["currentSp"] == stats.FixedMaxSP {
				foundSP = true
			}
		}
	}
	if !foundSP {
		t.Fatalf("expected onUPP with currentSp=%d, got %v", stats.FixedMaxSP, tr.calls)
	}
}

func TestFIX62B_SpendVigorLeavesCurrentSPUntouched(t *testing.T) {
	char := &domainchar.Character{
		ID:        1,
		Vigor:     60,
		MaxVigor:  100,
		CurrentSP: 0,
	}
	charRepo := &npcHealCharacterRepo{char: char}
	svc := appchar.NewService(charRepo, zap.NewNop())

	remaining, maxVigor, ok, err := svc.SpendVigor(context.Background(), 1, 25)
	if err != nil || !ok {
		t.Fatalf("SpendVigor err=%v ok=%v", err, ok)
	}
	if remaining != 35 || maxVigor != 100 {
		t.Fatalf("remaining=%d maxVigor=%d, want 35/100", remaining, maxVigor)
	}
	if charRepo.char.CurrentSP != 0 {
		t.Fatalf("CurrentSP = %d, want untouched 0", charRepo.char.CurrentSP)
	}
}
