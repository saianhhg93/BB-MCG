// FIX_115 Track B Part E tests for shared equipment level requirement checks on equipOn and useItem.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func setupFIX115BEquipLevelTest(t *testing.T, charLevel int) (*Handler, *infrartmp.RPCContext, *fix115bWire, *memrepo.Items) {
	t.Helper()
	char := &domainchar.Character{
		ID:         1,
		Name:       "hero",
		Level:      charLevel,
		BagSlotNum: 100,
		CurrentHP:  500,
		CurrentMP:  200,
	}
	items := memrepo.NewItems()
	items.Put(&domainitem.Item{
		ID:          201,
		CharacterID: 1,
		TemplateID:  9101,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   0,
		StackCount:  1,
	})
	items.Put(&domainitem.Item{
		ID:          202,
		CharacterID: 1,
		TemplateID:  9102,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   3,
		StackCount:  1,
	})
	h, ctx := buildItemTestHandlerWithRepo(t, char, items)
	lowRow, _ := json.Marshal(map[string]interface{}{
		"id":       9101,
		"kind":     1,
		"position": 1,
		"reqLevel": 5,
		"stackMax": 1,
		"name":     "Kiem Cap 5",
	})
	highRow, _ := json.Marshal(map[string]interface{}{
		"id":       9102,
		"kind":     1,
		"position": 1,
		"reqLevel": 50,
		"stackMax": 1,
		"name":     "Kiem Cap 50",
	})
	if err := h.gameData.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{lowRow, highRow}); err != nil {
		t.Fatal(err)
	}
	wire := &fix115bWire{}
	conn := infrartmp.NewConnection(1, &itemStubNetConn{}, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx.Connection = conn
	return h, ctx, wire, items
}

func TestFIX115B_EquipOn_RejectsOverLevelEquipment(t *testing.T) {
	h, ctx, wire, items := setupFIX115BEquipLevelTest(t, 10)
	_, err := h.EquipOn(ctx, []interface{}{float64(202), float64(0)})
	if err != nil {
		t.Fatalf("EquipOn returned unexpected rpc error: %v", err)
	}
	oldItem, _ := items.FindByID(ctx.Context, 201)
	newItem, _ := items.FindByID(ctx.Context, 202)
	if oldItem.SlotType != domainitem.SlotTypeEquipped || oldItem.SlotIndex != 0 {
		t.Fatalf("old equipped item moved: slotType=%d slotIndex=%d", oldItem.SlotType, oldItem.SlotIndex)
	}
	if newItem.SlotType != domainitem.SlotTypeBag || newItem.SlotIndex != 3 {
		t.Fatalf("over-level item moved from bag: slotType=%d slotIndex=%d", newItem.SlotType, newItem.SlotIndex)
	}
	foundNotice := false
	wire.mu.Lock()
	for _, call := range wire.calls {
		if call.method == "onSystemMidMsgOrNote" && len(call.args) > 0 && call.args[0] == "Cấp độ không đủ!" {
			foundNotice = true
		}
	}
	wire.mu.Unlock()
	if !foundNotice {
		t.Fatal("expected onSystemMidMsgOrNote with insufficient level notice")
	}
}

func TestFIX115B_EquipOn_AllowsExactLevelEquipment(t *testing.T) {
	h, ctx, _, items := setupFIX115BEquipLevelTest(t, 50)
	if _, err := h.EquipOn(ctx, []interface{}{float64(202), float64(0)}); err != nil {
		t.Fatalf("EquipOn failed at exact reqLevel: %v", err)
	}
	newItem, _ := items.FindByID(ctx.Context, 202)
	if newItem.SlotType != domainitem.SlotTypeEquipped || newItem.SlotIndex != 0 {
		t.Fatalf("exact-level item not equipped: slotType=%d slotIndex=%d", newItem.SlotType, newItem.SlotIndex)
	}
}

func TestR3_MoveItem_ReverseSwapRejectsOverLevelBagItem(t *testing.T) {
	h, ctx, wire, items := setupFIX115BEquipLevelTest(t, 10)
	fromSID := 1
	toSID := 2104
	_, _ = h.MoveItem(ctx, []interface{}{float64(fromSID), float64(toSID)})
	oldItem, _ := items.FindByID(ctx.Context, 201)
	newItem, _ := items.FindByID(ctx.Context, 202)
	if oldItem.SlotType != domainitem.SlotTypeEquipped || oldItem.SlotIndex != 0 {
		t.Fatalf("equipped item moved on rejected reverse swap: slotType=%d slotIndex=%d", oldItem.SlotType, oldItem.SlotIndex)
	}
	if newItem.SlotType != domainitem.SlotTypeBag || newItem.SlotIndex != 3 {
		t.Fatalf("over-level bag item moved on rejected reverse swap: slotType=%d slotIndex=%d", newItem.SlotType, newItem.SlotIndex)
	}
	foundNotice := false
	wire.mu.Lock()
	for _, call := range wire.calls {
		if call.method == "onSystemMidMsgOrNote" && len(call.args) > 0 && call.args[0] == "Cấp độ không đủ!" {
			foundNotice = true
		}
	}
	wire.mu.Unlock()
	if !foundNotice {
		t.Fatal("expected onSystemMidMsgOrNote with insufficient level notice")
	}
}

func TestR3_MoveItem_ReverseSwapRejectsNonEquipmentOrWrongSlot(t *testing.T) {
	h, ctx, _, items := setupFIX115BEquipLevelTest(t, 50)
	items.Put(&domainitem.Item{
		ID: 203, CharacterID: 1, TemplateID: 7001, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 4, StackCount: 1,
	})
	items.Put(&domainitem.Item{
		ID: 204, CharacterID: 1, TemplateID: 9103, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 5, StackCount: 1,
	})
	helmRow, _ := json.Marshal(map[string]interface{}{
		"id": 9103, "kind": 1, "position": 2, "reqLevel": 1, "stackMax": 1, "name": "Mu Cap 1",
	})
	if err := h.gameData.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{helmRow}); err != nil {
		t.Fatal(err)
	}

	_, _ = h.MoveItem(ctx, []interface{}{float64(1), float64(2105)})
	eq, _ := items.FindByID(ctx.Context, 201)
	cons, _ := items.FindByID(ctx.Context, 203)
	if eq.SlotType != domainitem.SlotTypeEquipped || cons.SlotType != domainitem.SlotTypeBag {
		t.Fatalf("consumable swapped into equip slot: eq=%d cons=%d", eq.SlotType, cons.SlotType)
	}

	_, _ = h.MoveItem(ctx, []interface{}{float64(1), float64(2106)})
	eq, _ = items.FindByID(ctx.Context, 201)
	helm, _ := items.FindByID(ctx.Context, 204)
	if eq.SlotType != domainitem.SlotTypeEquipped || helm.SlotType != domainitem.SlotTypeBag {
		t.Fatalf("wrong-position gear swapped into equip slot: eq=%d helm=%d", eq.SlotType, helm.SlotType)
	}
}

func TestR3_MoveItem_ReverseSwapAllowsSameOrLowerLevelValidEquipment(t *testing.T) {
	h, ctx, _, items := setupFIX115BEquipLevelTest(t, 50)
	if _, err := h.MoveItem(ctx, []interface{}{float64(1), float64(2104)}); err != nil {
		t.Fatalf("valid reverse swap failed: %v", err)
	}
	oldItem, _ := items.FindByID(ctx.Context, 201)
	newItem, _ := items.FindByID(ctx.Context, 202)
	if oldItem.SlotType != domainitem.SlotTypeBag || oldItem.SlotIndex != 3 {
		t.Fatalf("old item not moved to bag slot 3: slotType=%d slotIndex=%d", oldItem.SlotType, oldItem.SlotIndex)
	}
	if newItem.SlotType != domainitem.SlotTypeEquipped || newItem.SlotIndex != 0 {
		t.Fatalf("new item not moved to equip slot 0: slotType=%d slotIndex=%d", newItem.SlotType, newItem.SlotIndex)
	}
}

type failingCharRepo struct {
	domainchar.Repository
	err error
}

func (r failingCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return nil, r.err
}

func TestR3_CheckEquipLevelRequirement_PropagatesCharRepoError(t *testing.T) {
	h, ctx, _, _ := setupFIX115BEquipLevelTest(t, 50)
	boom := errors.New("db unavailable")
	h.itemService.SetCharacterRepository(failingCharRepo{err: boom})
	_, err := h.itemService.EquipItem(ctx.Context, 1, 202, 0)
	if !errors.Is(err, boom) {
		t.Fatalf("EquipItem err = %v, want %v", err, boom)
	}
}
