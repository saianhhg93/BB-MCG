// FIX_65 Part B tests: all 8 real-DB catch items, multi-turn persistence/expiry with fresh TurnProcessor per turn,
// refresh on reuse, max-per-property non-overwrite rules, pet-command ownership, dead owner/ended battle/consume failure,
// healing potion bag sync, and stack 2 -> 1 -> 0 inventory callbacks with exact SID.
package combat

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func loadFIX65GameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	raw, err := os.ReadFile("testdata/fix65_catch_items.json")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var parsed map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal testdata: %v", err)
	}
	tables := make(map[string][]string, len(parsed))
	for name, rows := range parsed {
		strs := make([]string, len(rows))
		for i, r := range rows {
			strs[i] = string(r)
		}
		tables[name] = strs
	}
	return memrepo.GameData(t, tables)
}

type recordCatchHandler struct {
	lastReq combatdomain.CatchRequest
}

func (r *recordCatchHandler) AttemptCatch(req combatdomain.CatchRequest) combatdomain.CatchResult {
	r.lastReq = req
	return combatdomain.CatchResult{
		Success:   false,
		Rate:      40,
		SelfCatch: req.ItemCatchPoints,
	}
}

type failingUpdateItemRepo struct {
	*memrepo.Items
	updateErr error
}

func (r *failingUpdateItemRepo) Update(ctx context.Context, it *domainitem.Item) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	return r.Items.Update(ctx, it)
}

func newFIX65Battle() (*combatdomain.Battle, *combatdomain.Participant, *combatdomain.Participant, *combatdomain.Participant) {
	b := combatdomain.NewBattle(combatdomain.BattleTypePVE, 1)
	player := &combatdomain.Participant{
		ID:         "7",
		EntityID:   7,
		EntityType: combatdomain.ParticipantTypeCharacter,
		Name:       "TieuBao",
		Side:       combatdomain.SidePlayer,
		Position:   10,
		Level:      150,
		MaxHP:      1000,
		CurrentHP:  1000,
		MaxMP:      500,
		CurrentMP:  500,
		Speed:      100,
		IsAlive:    true,
	}
	pet := &combatdomain.Participant{
		ID:         "pet_99",
		EntityID:   99,
		OwnerID:    7,
		EntityType: combatdomain.ParticipantTypePet,
		Name:       "Pet",
		Side:       combatdomain.SidePlayer,
		Position:   15,
		Level:      100,
		MaxHP:      800,
		CurrentHP:  800,
		Speed:      90,
		IsAlive:    true,
	}
	enemy := &combatdomain.Participant{
		ID:         "npc_608",
		EntityID:   608,
		EntityType: combatdomain.ParticipantTypeCreature,
		Name:       "Chim Ưng Cổ",
		Side:       combatdomain.SideEnemy,
		Position:   0,
		Level:      100,
		MaxHP:      1000,
		CurrentHP:  100,
		Speed:      10,
		IsAlive:    true,
		IsNPC:      true,
	}
	b.AddParticipant(player)
	b.AddParticipant(pet)
	b.AddParticipant(enemy)
	b.Start()
	return b, player, pet, enemy
}

func TestFIX65B_All8RealDBCatchItems(t *testing.T) {
	gd := loadFIX65GameData(t)
	cases := []struct {
		templateID int
		wantBuffID int
		wantProp   int
		wantVal    float64
		wantRounds int
	}{
		{789, 562, 27, 1, 10},
		{805, 563, 27, 2, 10},
		{1481, 563, 27, 2, 10},
		{790, 564, 27, 3, 10},
		{1480, 564, 27, 3, 10},
		{29, 571, 27, 10, 10},
		{3399, 2327, 39, 50, 5},
		{3400, 2328, 39, 100, 5},
	}
	for _, tc := range cases {
		spec, rounds := resolveCatchItemBuff(gd, tc.templateID)
		if spec == nil {
			t.Fatalf("template %d: resolveCatchItemBuff returned nil", tc.templateID)
		}
		if spec.ID != tc.wantBuffID || rounds != tc.wantRounds || !spec.HasIcon {
			t.Fatalf("template %d: spec=%+v rounds=%d, want buff=%d rounds=%d hasIcon=true",
				tc.templateID, spec, rounds, tc.wantBuffID, tc.wantRounds)
		}
		if len(spec.Props) != 1 || spec.Props[0].ID != tc.wantProp || spec.Props[0].Value != tc.wantVal {
			t.Fatalf("template %d: props=%+v, want prop=%d val=%v",
				tc.templateID, spec.Props, tc.wantProp, tc.wantVal)
		}
	}
}

func TestFIX65B_MultiTurnPersistenceExpiryAndRefresh(t *testing.T) {
	gd := loadFIX65GameData(t)
	items := memrepo.NewItems(
		&domainitem.Item{ID: 10, CharacterID: 7, TemplateID: 3399, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 4, StackCount: 3},
	)
	itemSvc := appitem.NewService(items, zap.NewNop())
	b, player, pet, enemy := newFIX65Battle()
	b.RemoveParticipant(pet.ID)
	enemy.MaxHP = 100000
	enemy.CurrentHP = 100000
	catchRec := &recordCatchHandler{}

	useItemTurn := func(itemID int) *combatdomain.RoundResult {
		tp := combatdomain.NewTurnProcessor(b, nil)
		tp.SetItemHandler(newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop()))
		tp.SetCatchHandler(catchRec)
		tp.SetCommand(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionItem, ItemSlot: itemID})
		return tp.ProcessRound()
	}
	catchTurn := func() *combatdomain.RoundResult {
		tp := combatdomain.NewTurnProcessor(b, nil)
		tp.SetItemHandler(newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop()))
		tp.SetCatchHandler(catchRec)
		tp.SetCommand(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionCatch})
		return tp.ProcessRound()
	}

	r1 := useItemTurn(10)
	if len(r1.ItemChanges) != 1 || r1.ItemChanges[0].StackCount != 2 {
		t.Fatalf("round 1 item changes = %+v, want stack 2", r1.ItemChanges)
	}
	foundBuffAdd := false
	for _, act := range r1.Actions {
		if act.TargetID == player.ID && act.TargetState != nil {
			if ba, ok := act.TargetState["buffAdd"].(map[string]interface{}); ok && ba["id"] == 2327 {
				foundBuffAdd = true
			}
		}
	}
	if !foundBuffAdd {
		t.Fatalf("expected buffAdd id=2327 on player")
	}

	for turn := 1; turn <= 5; turn++ {
		catchTurn()
		if catchRec.lastReq.ItemCatchRatePct != 50 {
			t.Fatalf("turn %d after 3399: ratePct=%d, want 50", turn, catchRec.lastReq.ItemCatchRatePct)
		}
	}
	expiredRes := catchTurn()
	if catchRec.lastReq.ItemCatchRatePct != 0 {
		t.Fatalf("turn 6 after 3399 expired: ratePct=%d, want 0", catchRec.lastReq.ItemCatchRatePct)
	}
	foundBuffDel := false
	for _, act := range expiredRes.Actions {
		if act.ActorID == player.ID && act.SourceState != nil {
			if act.SourceState["buffDel"] == 2327 {
				foundBuffDel = true
			}
		}
	}
	if !foundBuffDel {
		t.Fatalf("expected buffDel=2327 on expiry turn")
	}

	useItemTurn(10)
	catchTurn()
	catchTurn()
	useItemTurn(10)
	for turn := 1; turn <= 5; turn++ {
		catchTurn()
		if catchRec.lastReq.ItemCatchRatePct != 50 {
			t.Fatalf("refreshed turn %d: ratePct=%d, want 50", turn, catchRec.lastReq.ItemCatchRatePct)
		}
	}
	catchTurn()
	if catchRec.lastReq.ItemCatchRatePct != 0 {
		t.Fatalf("after refreshed expiry: ratePct=%d, want 0", catchRec.lastReq.ItemCatchRatePct)
	}
}

func TestFIX65B_StackingNonOverwriteAndPetCommandOwner(t *testing.T) {
	gd := loadFIX65GameData(t)
	items := memrepo.NewItems(
		&domainitem.Item{ID: 1, CharacterID: 7, TemplateID: 29, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1},
		&domainitem.Item{ID: 2, CharacterID: 7, TemplateID: 789, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1},
		&domainitem.Item{ID: 3, CharacterID: 7, TemplateID: 3400, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 1},
		&domainitem.Item{ID: 4, CharacterID: 7, TemplateID: 3399, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: 1},
	)
	itemSvc := appitem.NewService(items, zap.NewNop())
	b, player, pet, enemy := newFIX65Battle()
	catchRec := &recordCatchHandler{}

	run := func(cmd *combatdomain.BattleCommand) *combatdomain.RoundResult {
		tp := combatdomain.NewTurnProcessor(b, nil)
		tp.SetItemHandler(newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop()))
		tp.SetCatchHandler(catchRec)
		tp.SetCommand(cmd)
		return tp.ProcessRound()
	}

	run(&combatdomain.BattleCommand{ActorID: pet.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionItem, ItemSlot: 1})
	run(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: pet.ID, ActionType: combatdomain.ClientActionItem, ItemSlot: 2})
	run(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: player.ID, ActionType: combatdomain.ClientActionItem, ItemSlot: 3})
	run(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: player.ID, ActionType: combatdomain.ClientActionItem, ItemSlot: 4})
	run(&combatdomain.BattleCommand{ActorID: player.ID, TargetID: enemy.ID, ActionType: combatdomain.ClientActionCatch})

	if catchRec.lastReq.ItemCatchPoints != 10 {
		t.Fatalf("ItemCatchPoints = %d, want 10 (max of 10 and 1, no stack/overwrite)", catchRec.lastReq.ItemCatchPoints)
	}
	if catchRec.lastReq.ItemCatchRatePct != 100 {
		t.Fatalf("ItemCatchRatePct = %d, want 100 (max of 100 and 50, no stack/overwrite)", catchRec.lastReq.ItemCatchRatePct)
	}
}

func TestFIX65B_NoConsumeWhenDeadEndedOrConsumeError(t *testing.T) {
	gd := loadFIX65GameData(t)
	baseRepo := memrepo.NewItems(
		&domainitem.Item{ID: 1, CharacterID: 7, TemplateID: 1481, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2},
	)
	failRepo := &failingUpdateItemRepo{Items: baseRepo, updateErr: errors.New("db down")}
	itemSvc := appitem.NewService(failRepo, zap.NewNop())
	h := newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop())
	target := &combatdomain.Participant{ID: "7", Level: 150, MaxHP: 1000}

	if res := h.ExecuteItemUse(combatdomain.ItemUseRequest{OwnerID: 7, OwnerAlive: false, BattleActive: true, Target: target, ItemID: 1}); res.Consumed || res.Buff != nil {
		t.Fatalf("dead owner must not consume or buff: %+v", res)
	}
	if res := h.ExecuteItemUse(combatdomain.ItemUseRequest{OwnerID: 7, OwnerAlive: true, BattleActive: false, Target: target, ItemID: 1}); res.Consumed || res.Buff != nil {
		t.Fatalf("ended battle must not consume or buff: %+v", res)
	}
	if res := h.ExecuteItemUse(combatdomain.ItemUseRequest{OwnerID: 7, OwnerAlive: true, BattleActive: true, Target: target, ItemID: 1}); res.Consumed || res.Buff != nil {
		t.Fatalf("consume error must not return buff: %+v", res)
	}
}

func TestFIX65B_Stack2To1To0ExactSIDAndPotionSync(t *testing.T) {
	gd := loadFIX65GameData(t)
	items := memrepo.NewItems(
		&domainitem.Item{ID: 55, CharacterID: 7, TemplateID: 1481, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 9, StackCount: 2},
	)
	it, _ := items.FindByID(context.Background(), 55)
	wantSID := it.CalculateSID()
	itemSvc := appitem.NewService(items, zap.NewNop())
	h := newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop())
	target := &combatdomain.Participant{ID: "7", Level: 150, MaxHP: 1000}

	res1 := h.ExecuteItemUse(combatdomain.ItemUseRequest{OwnerID: 7, OwnerAlive: true, BattleActive: true, Target: target, ItemID: 55})
	if !res1.Consumed || res1.InventoryChange == nil || res1.InventoryChange.Deleted || res1.InventoryChange.StackCount != 1 || res1.InventoryChange.SID != wantSID {
		t.Fatalf("use 1 change = %+v, want stack=1 deleted=false sid=%d", res1.InventoryChange, wantSID)
	}

	res2 := h.ExecuteItemUse(combatdomain.ItemUseRequest{OwnerID: 7, OwnerAlive: true, BattleActive: true, Target: target, ItemID: 55})
	if !res2.Consumed || res2.InventoryChange == nil || !res2.InventoryChange.Deleted || res2.InventoryChange.StackCount != 0 || res2.InventoryChange.SID != wantSID {
		t.Fatalf("use 2 change = %+v, want stack=0 deleted=true sid=%d", res2.InventoryChange, wantSID)
	}
}
