// FIX_65 Part C presentation tests: normal-path bag callbacks (stack 2->1->0 exact SID),
// healing potion regression with bag sync, blocked catch rate=-1 + private onSystemMidMsg,
// normal miss positive rate with no toast, no mid-round onAddPet, and 10-turn expiry of item 1481.
package combat

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type stubCatchResultHandler struct {
	res combatdomain.CatchResult
}

func (s stubCatchResultHandler) AttemptCatch(_ combatdomain.CatchRequest) combatdomain.CatchResult {
	return s.res
}

func TestFIX65C_NormalPathBagCallbacksPotionAnd10TurnExpiry(t *testing.T) {
	gd := loadFIX65GameData(t)
	items := memrepo.NewItems(
		&domainitem.Item{ID: 55, CharacterID: 7, TemplateID: 1481, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 9, StackCount: 2},
		&domainitem.Item{ID: 66, CharacterID: 7, TemplateID: 1, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 10, StackCount: 1},
	)
	itCatch, _ := items.FindByID(context.Background(), 55)
	catchSID := float64(itCatch.CalculateSID())
	itPotion, _ := items.FindByID(context.Background(), 66)
	potionSID := float64(itPotion.CalculateSID())
	itemSvc := appitem.NewService(items, zap.NewNop())

	trOwner := &fix54CaptureTransport{}
	connOwner := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	connOwner.SetTransport(trOwner)
	h := &Handler{itemService: itemSvc, gameData: gd, logger: zap.NewNop()}

	b, player, pet, enemy := newFIX65Battle()
	b.RemoveParticipant(pet.ID)
	enemy.MaxHP = 100000
	enemy.CurrentHP = 100000
	player.CurrentHP = 400

	runItem := func(itemID int) *combatdomain.RoundResult {
		tp := combatdomain.NewTurnProcessor(b, nil)
		tp.SetItemHandler(newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop()))
		tp.SetCommand(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: player.ID, ActionType: combatdomain.ClientActionItem, ItemSlot: itemID})
		res := tp.ProcessRound()
		h.SendRoundSideEffects(b, res, "7", connOwner)
		return res
	}

	player.CurrentHP = 400
	potionRes := runItem(66)
	var itemAct *combatdomain.BattleAction
	for _, a := range potionRes.Actions {
		if a.ActionType == combatdomain.ActionTypeItem {
			itemAct = a
			break
		}
	}
	if itemAct == nil || itemAct.Damage != -300 || itemAct.TargetNewHP != 700 {
		t.Fatalf("healing potion action = %+v, want ActionTypeItem with Damage=-300 TargetNewHP=700", itemAct)
	}
	foundDelPotion := false
	for _, c := range trOwner.calls {
		if c.method == "onDelCharactorSlot" && len(c.args) == 2 &&
			c.args[0] == float64(66) && c.args[1] == potionSID {
			foundDelPotion = true
		}
	}
	if !foundDelPotion {
		t.Fatalf("expected potion onDelCharactorSlot(66, %v), got %+v", potionSID, trOwner.calls)
	}

	runItem(55)
	foundUp := false
	for _, c := range trOwner.calls {
		if c.method == "onUpChaSlotStackNum" && len(c.args) == 3 &&
			c.args[0] == float64(55) && c.args[1] == float64(1) && c.args[2] == catchSID {
			foundUp = true
		}
	}
	if !foundUp {
		t.Fatalf("expected onUpChaSlotStackNum(55, 1, %v), got %+v", catchSID, trOwner.calls)
	}

	runItem(55)
	foundDelCatch := false
	for _, c := range trOwner.calls {
		if c.method == "onDelCharactorSlot" && len(c.args) == 2 &&
			c.args[0] == float64(55) && c.args[1] == catchSID {
			foundDelCatch = true
		}
	}
	if !foundDelCatch {
		t.Fatalf("expected onDelCharactorSlot(55, %v), got %+v", catchSID, trOwner.calls)
	}

	catchRec := &recordCatchHandler{}
	for turn := 1; turn <= 10; turn++ {
		tp := combatdomain.NewTurnProcessor(b, nil)
		tp.SetCatchHandler(catchRec)
		tp.SetCommand(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionCatch})
		tp.ProcessRound()
		if catchRec.lastReq.ItemCatchPoints != 2 {
			t.Fatalf("turn %d after 1481: ItemCatchPoints=%d, want 2", turn, catchRec.lastReq.ItemCatchPoints)
		}
	}
	tpExp := combatdomain.NewTurnProcessor(b, nil)
	tpExp.SetCatchHandler(catchRec)
	tpExp.SetCommand(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionCatch})
	expRes := tpExp.ProcessRound()
	if catchRec.lastReq.ItemCatchPoints != 0 {
		t.Fatalf("turn 11 after 1481 expired: ItemCatchPoints=%d, want 0", catchRec.lastReq.ItemCatchPoints)
	}
	foundBuffDel := false
	for _, act := range expRes.Actions {
		if act.ActorID == player.ID && act.SourceState != nil && act.SourceState["buffDel"] == 563 {
			foundBuffDel = true
		}
	}
	if !foundBuffDel {
		t.Fatalf("expected buffDel=563 on turn 11 expiry")
	}
}

func TestFIX65C_NormalPathBlockedCatchNormalMissAndNoMidRoundAddPet(t *testing.T) {
	trCatcher := &fix54CaptureTransport{}
	connCatcher := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	connCatcher.SetTransport(trCatcher)
	trMate := &fix54CaptureTransport{}
	connMate := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	connMate.SetTransport(trMate)
	h := &Handler{logger: zap.NewNop()}

	newRound := func(ch combatdomain.CatchHandler) *combatdomain.RoundResult {
		b, player, pet, enemy := newFIX65Battle()
		b.RemoveParticipant(pet.ID)
		tp := combatdomain.NewTurnProcessor(b, nil)
		tp.SetCatchHandler(ch)
		tp.SetCommand(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionCatch})
		res := tp.ProcessRound()
		h.SendRoundSideEffects(b, res, "7", connCatcher)
		h.SendRoundSideEffects(b, res, "8", connMate)
		return res
	}

	blocked := newRound(stubCatchResultHandler{res: combatdomain.CatchResult{Rate: -1, Notice: "Quái này không thể bắt.", EffectID: 2080130010011}})
	if blocked.Actions[0].SkillEffID != 0 {
		t.Fatalf("blocked catch must not emit SkillEffID, got %d", blocked.Actions[0].SkillEffID)
	}
	catchF, ok := blocked.Actions[0].SourceState["catchF"].(map[string]interface{})
	if !ok || catchF["rate"] != -1 {
		t.Fatalf("blocked catchF = %#v, want rate=-1", blocked.Actions[0].SourceState)
	}
	gotMid := false
	for _, c := range trCatcher.calls {
		if c.method == "onSystemMidMsg" && len(c.args) == 1 && c.args[0] == "Quái này không thể bắt." {
			gotMid = true
		}
	}
	if !gotMid {
		t.Fatalf("catcher missing private onSystemMidMsg, got %+v", trCatcher.calls)
	}
	if trMate.hasMethod("onSystemMidMsg") {
		t.Fatalf("teammate must not receive private catch notice, got %+v", trMate.calls)
	}

	trCatcher.calls = nil
	miss := newRound(stubCatchResultHandler{res: combatdomain.CatchResult{Rate: 44, EffectID: 2080130010011}})
	if miss.Actions[0].SkillEffID != 2080130010011 {
		t.Fatalf("normal miss catch SkillEffID = %d, want 2080130010011", miss.Actions[0].SkillEffID)
	}
	missCF, ok := miss.Actions[0].SourceState["catchF"].(map[string]interface{})
	if !ok || missCF["rate"] != 44 {
		t.Fatalf("normal miss catchF = %#v, want rate=44", miss.Actions[0].SourceState)
	}
	if trCatcher.hasMethod("onSystemMidMsg") {
		t.Fatalf("normal miss must not emit onSystemMidMsg, got %+v", trCatcher.calls)
	}

	trCatcher.calls = nil
	okRes := newRound(stubCatchResultHandler{res: combatdomain.CatchResult{Success: true, PetID: 501, Rate: 84, EffectID: 2080130010010}})
	if okRes.Actions[0].SkillEffID != 2080130010010 {
		t.Fatalf("success catch SkillEffID = %d, want 2080130010010", okRes.Actions[0].SkillEffID)
	}
	if trCatcher.hasMethod("onAddPet") {
		t.Fatalf("onAddPet must not be emitted during round playback, only at battle end")
	}
}
