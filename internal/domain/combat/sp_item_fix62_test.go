// FIX_62(B): SP potions restore SP clamped to MaxSP and emit rSp in TargetState; zero-effect items do not consume.
package combat

import "testing"

type fix62SPPotion struct {
	hp, mp, sp int
	consumed   bool
}

func (p *fix62SPPotion) ExecuteItemUse(req ItemUseRequest) ItemUseResult {
	return ItemUseResult{HPRestored: p.hp, MPRestored: p.mp, SPRestored: p.sp, Consumed: p.consumed}
}

func TestFIX62B_BattleItemRestoresSPAndEmitsRSP(t *testing.T) {
	b, player, _, _ := fix45Battle()
	player.MaxSP = 150
	player.CurrentSP = 130

	tp := NewTurnProcessor(b, nil)
	tp.SetItemHandler(&fix62SPPotion{sp: 35, consumed: true})
	actions := tp.executeCommand(player, &BattleCommand{
		ActorID:    player.ID,
		TargetID:   player.ID,
		ActionType: ClientActionItem,
		ItemSlot:   9,
	})
	if len(actions) != 1 {
		t.Fatalf("actions len = %d, want 1", len(actions))
	}
	if player.CurrentSP != 150 {
		t.Fatalf("CurrentSP = %d, want 150 (clamped)", player.CurrentSP)
	}
	if got := actions[0].TargetState["rSp"]; got != 150 {
		t.Fatalf("TargetState[rSp] = %v, want 150", got)
	}
	dto := actions[0].ToDTO()
	tsObj, ok := dto["tSObj"].(map[string]interface{})
	if !ok || tsObj["rSp"] != 150 {
		t.Fatalf("DTO tSObj = %#v, want rSp=150", dto["tSObj"])
	}
}

func TestFIX62B_UnconsumedItemLeavesSPUntouched(t *testing.T) {
	b, player, _, _ := fix45Battle()
	player.MaxSP = 150
	player.CurrentSP = 40

	tp := NewTurnProcessor(b, nil)
	tp.SetItemHandler(&fix62SPPotion{sp: 0, consumed: false})
	_ = tp.executeCommand(player, &BattleCommand{
		ActorID:    player.ID,
		TargetID:   player.ID,
		ActionType: ClientActionItem,
		ItemSlot:   9,
	})
	if player.CurrentSP != 40 {
		t.Fatalf("CurrentSP = %d, want 40", player.CurrentSP)
	}
}
