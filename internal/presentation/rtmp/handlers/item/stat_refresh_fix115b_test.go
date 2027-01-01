// FIX_115 Track B Part A and R2 tests for element/stat callback order and onEquipOn.ee parity.
package item

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix115bWire struct {
	mu    sync.Mutex
	calls []struct {
		method string
		args   []interface{}
	}
}

func (w *fix115bWire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	copied := make([]interface{}, len(args))
	copy(copied, args)
	w.calls = append(w.calls, struct {
		method string
		args   []interface{}
	}{method: method, args: copied})
	return nil
}
func (w *fix115bWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *fix115bWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix115bWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix115bWire) Kind() string                                          { return "rtmp" }
func (w *fix115bWire) Close() error                                          { return nil }

func (w *fix115bWire) reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = nil
}

func (w *fix115bWire) firstEe() (interface{}, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, call := range w.calls {
		if call.method == "onUPP" && len(call.args) > 0 {
			if body, ok := call.args[0].(map[string]interface{}); ok {
				if ee, exists := body["ee"]; exists {
					return ee, true
				}
			}
		}
	}
	return nil, false
}

func (w *fix115bWire) lastInitViewProp() (map[string]interface{}, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := len(w.calls) - 1; i >= 0; i-- {
		if w.calls[i].method == "onInitViewProp" && len(w.calls[i].args) > 0 {
			if body, ok := w.calls[i].args[0].(map[string]interface{}); ok {
				return body, true
			}
		}
	}
	return nil, false
}

func (w *fix115bWire) lastOnEquipOn() (map[string]interface{}, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := len(w.calls) - 1; i >= 0; i-- {
		if w.calls[i].method == "onEquipOn" && len(w.calls[i].args) > 0 {
			if body, ok := w.calls[i].args[0].(map[string]interface{}); ok {
				return body, true
			}
		}
	}
	return nil, false
}

func setupFIX115BEquipTest(t *testing.T, charLevel int, reqLevel int) (*Handler, *infrartmp.RPCContext, *fix115bWire, *memrepo.Items) {
	t.Helper()
	char := &domainchar.Character{
		ID:         1,
		Name:       "hero",
		Level:      charLevel,
		BagSlotNum: 100,
		CurrentHP:  500,
		CurrentMP:  200,
		Ee:         "0",
	}
	items := memrepo.NewItems()
	items.Put(&domainitem.Item{
		ID:          101,
		CharacterID: 1,
		TemplateID:  9001,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
		Properties: map[string]interface{}{
			"element":      6,
			"mainProp1":    4,
			"mainPropNum1": 50,
		},
	})
	h, ctx := buildItemTestHandlerWithRepo(t, char, items)
	row, _ := json.Marshal(map[string]interface{}{
		"id":       9001,
		"kind":     1,
		"position": 1,
		"reqLevel": reqLevel,
		"stackMax": 1,
		"name":     "Kiem Hoa",
	})
	if err := h.gameData.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	wire := &fix115bWire{}
	conn := infrartmp.NewConnection(1, &itemStubNetConn{}, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx.Connection = conn
	return h, ctx, wire, items
}

func TestFIX115B_EquipOn_SendsNewElementInFirstUPPAndInitViewProp(t *testing.T) {
	h, ctx, wire, _ := setupFIX115BEquipTest(t, 50, 10)
	if _, err := h.EquipOn(ctx, []interface{}{float64(101), float64(0)}); err != nil {
		t.Fatal(err)
	}
	ee, found := wire.firstEe()
	if !found {
		t.Fatal("expected onUPP containing ee")
	}
	if ee != "6" {
		t.Fatalf("first onUPP ee = %v, want \"6\"", ee)
	}
	vp, ok := wire.lastInitViewProp()
	if !ok {
		t.Fatal("expected onInitViewProp after EquipOn")
	}
	if vp["ee"] != "6" {
		t.Fatalf("onInitViewProp ee = %v, want \"6\"", vp["ee"])
	}
}

func TestFIX115B_EquipOff_SendsNewElementInFirstUPPAndInitViewProp(t *testing.T) {
	h, ctx, wire, _ := setupFIX115BEquipTest(t, 50, 10)
	if _, err := h.EquipOn(ctx, []interface{}{float64(101), float64(0)}); err != nil {
		t.Fatal(err)
	}
	wire.reset()
	if _, err := h.EquipOff(ctx, []interface{}{float64(101)}); err != nil {
		t.Fatal(err)
	}
	ee, found := wire.firstEe()
	if !found {
		t.Fatal("expected onUPP containing ee")
	}
	if ee != "0" {
		t.Fatalf("first onUPP ee = %v, want \"0\"", ee)
	}
	vp, ok := wire.lastInitViewProp()
	if !ok {
		t.Fatal("expected onInitViewProp after EquipOff")
	}
	if vp["ee"] != "0" {
		t.Fatalf("onInitViewProp ee = %v, want \"0\"", vp["ee"])
	}
}

func TestFIX115B_UseItemAutoEquip_SendsNewElementInFirstUPPAndInitViewProp(t *testing.T) {
	h, ctx, wire, _ := setupFIX115BEquipTest(t, 50, 10)
	if _, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(101)}); err != nil {
		t.Fatal(err)
	}
	ee, found := wire.firstEe()
	if !found {
		t.Fatal("expected onUPP containing ee")
	}
	if ee != "6" {
		t.Fatalf("first onUPP ee = %v, want \"6\"", ee)
	}
	vp, ok := wire.lastInitViewProp()
	if !ok {
		t.Fatal("expected onInitViewProp after UseItem auto-equip")
	}
	if vp["ee"] != "6" {
		t.Fatalf("onInitViewProp ee = %v, want \"6\"", vp["ee"])
	}
}

func setupR2WeaponTest(t *testing.T) (*Handler, *infrartmp.RPCContext, *fix115bWire, *memrepo.Items) {
	t.Helper()
	char := &domainchar.Character{
		ID:         1,
		Name:       "hero",
		Level:      50,
		BagSlotNum: 100,
		CurrentHP:  500,
		CurrentMP:  200,
		Ee:         "0",
	}
	items := memrepo.NewItems(
		&domainitem.Item{
			ID: 301, CharacterID: 1, TemplateID: 9301, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
			Properties: map[string]interface{}{"element": 6, "mainProp1": 4, "mainPropNum1": 50},
		},
		&domainitem.Item{
			ID: 302, CharacterID: 1, TemplateID: 9302, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1,
			Properties: map[string]interface{}{"element": 6},
		},
	)
	h, ctx := buildItemTestHandlerWithRepo(t, char, items)
	wpRow, _ := json.Marshal(map[string]interface{}{
		"id": 9301, "kind": 1, "position": 3, "reqLevel": 1, "stackMax": 1, "resCode": 1001, "name": "Kiem Hoa",
	})
	dressRow, _ := json.Marshal(map[string]interface{}{
		"id": 9302, "kind": 1, "position": 21, "reqLevel": 1, "stackMax": 1, "resCode": 2001, "name": "Ao Hoa",
	})
	if err := h.gameData.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{wpRow, dressRow}); err != nil {
		t.Fatal(err)
	}
	wire := &fix115bWire{}
	conn := infrartmp.NewConnection(1, &itemStubNetConn{}, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx.Connection = conn
	return h, ctx, wire, items
}

func TestR2_EquipOnWeapon_OnEquipOnEeMatchesOnUPPEe(t *testing.T) {
	h, ctx, wire, _ := setupR2WeaponTest(t)
	if _, err := h.EquipOn(ctx, []interface{}{float64(301), float64(2)}); err != nil {
		t.Fatal(err)
	}
	ee, found := wire.firstEe()
	if !found || ee != "6" {
		t.Fatalf("first onUPP ee = %v (found=%v), want \"6\"", ee, found)
	}
	ev, ok := wire.lastOnEquipOn()
	if !ok {
		t.Fatal("expected onEquipOn callback for weapon")
	}
	if ev["ee"] != ee {
		t.Fatalf("onEquipOn.ee = %v, want %v", ev["ee"], ee)
	}
}

func TestR2_UseItemAutoEquipWeapon_OnEquipOnEeMatchesOnUPPEe(t *testing.T) {
	h, ctx, wire, _ := setupR2WeaponTest(t)
	if _, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(301)}); err != nil {
		t.Fatal(err)
	}
	ee, found := wire.firstEe()
	if !found || ee != "6" {
		t.Fatalf("first onUPP ee = %v (found=%v), want \"6\"", ee, found)
	}
	ev, ok := wire.lastOnEquipOn()
	if !ok {
		t.Fatal("expected onEquipOn callback for weapon")
	}
	if ev["ee"] != ee {
		t.Fatalf("onEquipOn.ee = %v, want %v", ev["ee"], ee)
	}
}

func TestR2_EquipOffDressWithWeapon_OnEquipOnEeMatchesOnUPPEe(t *testing.T) {
	h, ctx, wire, items := setupR2WeaponTest(t)
	wp, _ := items.FindByID(ctx.Context, 301)
	wp.Properties["element"] = 0
	wp.SlotType = domainitem.SlotTypeEquipped
	wp.SlotIndex = 2
	items.Put(wp)
	dress, _ := items.FindByID(ctx.Context, 302)
	dress.SlotType = domainitem.SlotTypeEquipped
	dress.SlotIndex = 20
	items.Put(dress)
	h.charService.Update(ctx.Context, &domainchar.Character{
		ID: 1, Name: "hero", Level: 50, BagSlotNum: 100, CurrentHP: 500, CurrentMP: 200, Ee: "6",
	})
	wire.reset()
	if _, err := h.EquipOff(ctx, []interface{}{float64(302)}); err != nil {
		t.Fatal(err)
	}
	ee, found := wire.firstEe()
	if !found || ee != "0" {
		t.Fatalf("first onUPP ee = %v (found=%v), want \"0\"", ee, found)
	}
	ev, ok := wire.lastOnEquipOn()
	if !ok {
		t.Fatal("expected onEquipOn callback for remaining weapon after dress unequip")
	}
	if ev["ee"] != "0" {
		t.Fatalf("onEquipOn.ee = %v, want \"0\"", ev["ee"])
	}
}
