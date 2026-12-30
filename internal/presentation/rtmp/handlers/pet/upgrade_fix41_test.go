// FIX_41 handler contract tests for Flash and H5: petStar, petStarClear, petUpSkill, petEquipOn/Off, petEquModColor.
package pet

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fix41ItemRepo struct {
	domainitem.Repository
	items map[int64]*domainitem.Item
}

func (r *fix41ItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if it, ok := r.items[id]; ok {
		return it, nil
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *fix41ItemRepo) FindByCharacterAndSlotType(_ context.Context, _ int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.SlotType == slotType {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *fix41ItemRepo) Update(context.Context, *domainitem.Item) error { return nil }
func (r *fix41ItemRepo) Delete(_ context.Context, id int64) error       { delete(r.items, id); return nil }
func (r *fix41ItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	r.items[id].StackCount = count
	return nil
}
func (r *fix41ItemRepo) MoveItem(_ context.Context, id int64, slotType domainitem.SlotType, slot int) error {
	r.items[id].MoveTo(slotType, slot)
	return nil
}
func (r *fix41ItemRepo) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 30, nil
}

type fix41Rates struct{}

func (fix41Rates) PetEquColorRates() [4]int { return [4]int{100, 100, 100, 100} }

func (fix41Rates) PetFeatherRateMultiplier() float64 { return 1 }

func TestFIX41_PetUpgradeContractsFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		gd := gamedata.NewManager(nil, zap.NewNop())
		for table, rows := range map[string][]json.RawMessage{
			"TBL_ITEM_TEMPLATE":   {json.RawMessage(`{"id":408,"type":507,"propType":3,"proplNum":13}`), json.RawMessage(`{"id":2245,"type":507,"propType":5}`)},
			"TBL_SKILL":           {json.RawMessage(`{"id":17,"name":"A","code_name":"A","level":1}`), json.RawMessage(`{"id":18,"name":"A","code_name":"A","level":2}`)},
			"TBL_EQUIPT_TEMPLATE": {json.RawMessage(`{"id":5000,"kind":9,"position":57,"reqLevel":40,"mainProp1":4,"mainPropNum1":100}`)},
		} {
			if err := gd.GetCache().LoadTable(table, rows); err != nil {
				t.Fatal(err)
			}
		}
		stack := func(id int64, tid, count int) *domainitem.Item {
			return &domainitem.Item{ID: id, CharacterID: 20, TemplateID: tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count}
		}
		items := &fix41ItemRepo{items: map[int64]*domainitem.Item{
			1: stack(1, 408, 1), 2: stack(2, 2245, 1), 3: stack(3, 1367, 1), 4: stack(4, 2334, 5),
			5: {ID: 5, CharacterID: 20, TemplateID: 5000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 5, StackCount: 1, IsBound: true},
		}}
		pets := &fix35MemPetRepo{pets: map[int64]*domainpet.Pet{601: {
			ID: 601, CharacterID: 20, Level: 60, GrowRate: 2.2, AptStrength: 1500,
			Property: map[string]interface{}{"skill1": 17}, CreatureData: map[string]interface{}{"id": 1, "qLevel": 3},
		}}}
		svc := apppet.NewService(pets, zap.NewNop())
		chars := &petHBCharRepo{char: &domainchar.Character{ID: 20, Money: 100000}}
		itemSvc := appitem.NewService(items, zap.NewNop())
		itemSvc.SetCharacterRepository(chars)
		svc.SetCharacterRepository(chars)
		svc.SetItemRepository(items)
		svc.SetItemService(itemSvc)
		svc.SetGameDataManager(gd)
		svc.SetRateProvider(fix41Rates{})

		d := rtmp.NewRPCDispatcher(zap.NewNop())
		NewHandler(svc, nil, zap.NewNop()).RegisterHandlers(d)
		tr := &petHBTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("20")
		call := func(method string, args []interface{}, pushes ...string) map[string]interface{} {
			t.Helper()
			tr.cmds = nil
			raw, err := d.Dispatch(conn, method, args)
			if err != nil {
				t.Fatalf("ws=%v %s err=%v", ws, method, err)
			}
			for _, push := range pushes {
				if !tr.has(push) {
					t.Fatalf("ws=%v %s missing %s in %v", ws, method, push, tr.cmds)
				}
			}
			res, _ := raw.(map[string]interface{})
			return res
		}

		star := call("petStar", []interface{}{float64(601), float64(1), nil}, "onUpdatePet", "onRefreshPetProp", "onDelCharactorSlot")
		if star["flag"] != true || star["starNum"] != 1 || star["growRateAdd"] != 0.13 || star["starSlotId"] != int64(1) || star["num"] != 0 || star["petId"] != int64(601) {
			t.Fatalf("ws=%v petStar=%v", ws, star)
		}
		if res := call("petStar", []interface{}{float64(601), float64(1), nil}, "onSystemMidMsg"); res != nil {
			t.Fatalf("ws=%v rejected petStar=%v", ws, res)
		}
		if res := call("petStarClear", []interface{}{float64(601), float64(2)}, "onRefreshPetProp"); res["flag"] != true || res["starNum"] != 0 || res["growRateAdd"] != 0.0 {
			t.Fatalf("ws=%v petStarClear=%v", ws, res)
		}
		if res := call("petUpSkill", []interface{}{float64(601), float64(1)}, "onUpdatePet", "onRefreshPetProp", "onDelCharactorSlot"); res["success"] != true || res["level"] != 2 {
			t.Fatalf("ws=%v petUpSkill=%v", ws, res)
		}
		call("petUpSkill", []interface{}{float64(601), float64(2)}, "onSystemMidMsg")
		call("petEquipOn", []interface{}{float64(601), float64(5)}, "onUpdatePet", "onMoveItem", "onRefreshPetProp", "onPetEquipOn")
		if items.items[5].CalculateSID() != 1008 {
			t.Fatalf("ws=%v gear sid=%d want 1008", ws, items.items[5].CalculateSID())
		}
		color := call("petEquModColor", []interface{}{float64(5), float64(4)}, "onUPP", "onAddCharactorSlot", "onUpChaSlotStackNum", "onRefreshPetProp")
		if color["flag"] != true || color["c"] != 1 || color["num"] != 2 {
			t.Fatalf("ws=%v petEquModColor=%v", ws, color)
		}
		call("petEquipOff", []interface{}{float64(601), float64(5)}, "onMoveItem", "onRefreshPetProp", "onPetEquipOff")
		time.Sleep(450 * time.Millisecond)
		call("petEquipOff", []interface{}{float64(601), float64(5)}, "onSystemMidMsg")
	}
}
