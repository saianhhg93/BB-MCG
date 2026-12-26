// FIX_65 timeout round tests: verifies bag inventory callbacks (onUpChaSlotStackNum / onDelCharactorSlot)
// are pushed with exact SID on timed-out rounds.
package battle

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

type fix65TimeoutItemHandler struct {
	change combat.ItemInventoryChange
}

type fix65Call struct {
	method string
	args   []interface{}
}

type fix65RecConn struct {
	calls []fix65Call
}

func (c *fix65RecConn) SendCallback(method string, args ...interface{}) error {
	c.calls = append(c.calls, fix65Call{method: method, args: args})
	return nil
}

func (h *fix65TimeoutItemHandler) ExecuteItemUse(req combat.ItemUseRequest) combat.ItemUseResult {
	ch := h.change
	return combat.ItemUseResult{
		HPRestored:      100,
		Consumed:        true,
		InventoryChange: &ch,
	}
}

func TestFIX65_TimeoutRoundPushesInventoryCallbacks(t *testing.T) {
	b := combat.NewBattle(combat.BattleTypePVE, 1)
	b.AddParticipant(&combat.Participant{
		ID: "7", EntityID: 7, EntityType: combat.ParticipantTypeCharacter,
		Side: combat.SidePlayer, Position: 10, Level: 50, MaxHP: 1000, CurrentHP: 500, Speed: 100, IsAlive: true,
	})
	b.AddParticipant(&combat.Participant{
		ID: "npc_1", EntityID: 1, EntityType: combat.ParticipantTypeCreature,
		Side: combat.SideEnemy, Position: 0, Level: 50, MaxHP: 1000, CurrentHP: 1000, Speed: 10, IsAlive: true, IsNPC: true,
	})

	th := NewTimeoutHandler(zap.NewNop())
	sender := &fix65RecConn{}
	svc := NewService(nil, th, DefaultConfig(), zap.NewNop())

	th.SetRoundHooks(func(_ context.Context, _ *combat.Battle, tp *combat.TurnProcessor) {
		tp.SetItemHandler(&fix65TimeoutItemHandler{
			change: combat.ItemInventoryChange{OwnerID: 7, ItemID: 55, SID: 109, SlotType: 0, SlotIndex: 9, StackCount: 1, Deleted: false},
		})
	}, nil)
	b.SetPendingCommands(map[string]*combat.BattleCommand{
		"7": {ActorID: "7", TargetID: "7", ActionType: combat.ClientActionItem, ItemSlot: 55},
	})
	if err := svc.resolveRound(context.Background(), b, "7", sender); err != nil {
		t.Fatalf("resolveRound 1 err=%v", err)
	}

	th.SetRoundHooks(func(_ context.Context, _ *combat.Battle, tp *combat.TurnProcessor) {
		tp.SetItemHandler(&fix65TimeoutItemHandler{
			change: combat.ItemInventoryChange{OwnerID: 7, ItemID: 55, SID: 109, SlotType: 0, SlotIndex: 9, StackCount: 0, Deleted: true},
		})
	}, nil)
	b.SetPendingCommands(map[string]*combat.BattleCommand{
		"7": {ActorID: "7", TargetID: "7", ActionType: combat.ClientActionItem, ItemSlot: 55},
	})
	if err := svc.resolveRound(context.Background(), b, "7", sender); err != nil {
		t.Fatalf("resolveRound 2 err=%v", err)
	}

	foundUp := false
	foundDel := false
	for _, call := range sender.calls {
		if call.method == "onUpChaSlotStackNum" && len(call.args) == 3 &&
			call.args[0] == float64(55) && call.args[1] == float64(1) && call.args[2] == float64(109) {
			foundUp = true
		}
		if call.method == "onDelCharactorSlot" && len(call.args) == 2 &&
			call.args[0] == float64(55) && call.args[1] == float64(109) {
			foundDel = true
		}
	}
	if !foundUp || !foundDel {
		t.Fatalf("expected onUpChaSlotStackNum and onDelCharactorSlot, got %+v", sender.calls)
	}
}
