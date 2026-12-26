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

type fix65BlockedCatchHandler struct {
	notice string
}

func (h *fix65BlockedCatchHandler) AttemptCatch(req combat.CatchRequest) combat.CatchResult {
	return combat.CatchResult{
		Success:   false,
		Rate:      -1,
		SelfCatch: 0,
		Notice:    h.notice,
	}
}

func TestFIX65_TimeoutRoundPushesPrivateCatchNotice(t *testing.T) {
	b := combat.NewBattle(combat.BattleTypePVE, 1)
	b.AddParticipant(&combat.Participant{
		ID: "7", EntityID: 7, EntityType: combat.ParticipantTypeCharacter,
		Side: combat.SidePlayer, Position: 10, Level: 50, MaxHP: 1000, CurrentHP: 1000, Speed: 100, IsAlive: true,
	})
	b.AddParticipant(&combat.Participant{
		ID: "8", EntityID: 8, EntityType: combat.ParticipantTypeCharacter,
		Side: combat.SidePlayer, Position: 11, Level: 50, MaxHP: 1000, CurrentHP: 1000, Speed: 50, IsAlive: true,
	})
	b.AddParticipant(&combat.Participant{
		ID: "npc_1", EntityID: 1, EntityType: combat.ParticipantTypeCreature,
		Side: combat.SideEnemy, Position: 0, Level: 50, MaxHP: 1000, CurrentHP: 1000, Speed: 10, IsAlive: true, IsNPC: true,
	})

	conn7 := &fix65RecConn{}
	conn8 := &fix65RecConn{}
	th := NewTimeoutHandler(zap.NewNop())
	th.SetRoundHooks(func(_ context.Context, _ *combat.Battle, tp *combat.TurnProcessor) {
		tp.SetCatchHandler(&fix65BlockedCatchHandler{notice: "Pet đã đầy!"})
	}, nil)

	svc := NewService(nil, th, DefaultConfig(), zap.NewNop())
	svc.SetConnectionResolver(func(charID string) ConnectionSender {
		if charID == "7" {
			return conn7
		}
		if charID == "8" {
			return conn8
		}
		return nil
	})
	b.SetPendingCommands(map[string]*combat.BattleCommand{
		"7": {ActorID: "7", TargetID: "npc_1", ActionType: combat.ClientActionCatch},
	})
	if err := svc.resolveRound(context.Background(), b, "7", conn7); err != nil {
		t.Fatalf("resolveRound err=%v", err)
	}

	gotNotice7 := false
	for _, call := range conn7.calls {
		if call.method == "onSystemMidMsg" && len(call.args) == 1 && call.args[0] == "Pet đã đầy!" {
			gotNotice7 = true
		}
	}
	if !gotNotice7 {
		t.Fatalf("catcher 7 missing private onSystemMidMsg, got %+v", conn7.calls)
	}
	for _, call := range conn8.calls {
		if call.method == "onSystemMidMsg" {
			t.Fatalf("teammate 8 must not receive private catch notice, got %+v", conn8.calls)
		}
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
