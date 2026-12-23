// FIX_42 handler contract tests for Flash and H5: petXsd, petPzXsd and petXd results, pushes and refusals.
package pet

import (
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestFIX42_PetRefineContractsFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		gd := gamedata.NewManager(nil, zap.NewNop())
		for table, rows := range map[string][]json.RawMessage{
			"TBL_ITEM_TEMPLATE": {json.RawMessage(`{"id":275,"type":507,"propType":2,"proplNum":1,"color":3}`),
				json.RawMessage(`{"id":1870,"type":507,"propType":4,"proplNum":1,"color":4}`), json.RawMessage(`{"id":1526,"type":507,"propType":1,"proplNum":1,"color":4}`)},
			"TBL_CREATURE": {json.RawMessage(`{"id":19,"class_id":5,"class_ids":10,"apt_strength":1000,"apt_agility":1000,"apt_stamina":1000,"apt_intelligence":1000,"apt_energy":1000}`)},
		} {
			if err := gd.GetCache().LoadTable(table, rows); err != nil {
				t.Fatal(err)
			}
		}
		items := &fix41ItemRepo{items: map[int64]*domainitem.Item{}}
		for _, id := range []int{275, 1870, 1526} {
			items.items[int64(id)] = &domainitem.Item{ID: int64(id), CharacterID: 20, TemplateID: id, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: id % 50, StackCount: 2}
		}
		pets := &fix35MemPetRepo{pets: map[int64]*domainpet.Pet{601: {
			ID: 601, CharacterID: 20, TemplateID: 19, Level: 10, GrowRate: 1.8, AptStrength: 1000, AptStamina: 1000, Property: map[string]interface{}{"binded": 1},
		}}}
		pets.pets[601].AttrPoints = 5
		pets.pets[601].AllocateAttributePoints(5, 0, 0, 0, 0)
		svc := apppet.NewService(pets, zap.NewNop())
		svc.SetCharacterRepository(&petHBCharRepo{char: &domainchar.Character{ID: 20, Money: 100000}})
		svc.SetItemRepository(items)
		svc.SetItemService(appitem.NewService(items, zap.NewNop()))
		svc.SetGameDataManager(gd)
		svc.SetFusionRollFunc(func(int) int { return 350 })

		d := rtmp.NewRPCDispatcher(zap.NewNop())
		NewHandler(svc, nil, zap.NewNop()).RegisterHandlers(d)
		tr := &petHBTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("20")
		call := func(method string, itemID int, pushes ...string) map[string]interface{} {
			t.Helper()
			tr.cmds = nil
			raw, err := d.Dispatch(conn, method, []interface{}{float64(601), float64(itemID)})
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
		if res := call("petXsd", 275, "onUpChaSlotStackNum", "onUpdatePet", "onRefreshPetProp"); res["f"] != true || res["t"] != "aptStrength" || res["num"] != 1150.0 || res["n"] != 1 {
			t.Fatalf("ws=%v petXsd=%v", ws, res)
		}
		if res := call("petPzXsd", 1870, "onUpChaSlotStackNum", "onUpdatePet", "onRefreshPetProp"); res["f"] != true || res["n"] != 1 {
			t.Fatalf("ws=%v petPzXsd=%v", ws, res)
		}
		if res := call("petXd", 1526, "onUpChaSlotStackNum", "onRefreshPetProp"); res["f"] != true || res["pet"] == nil {
			t.Fatalf("ws=%v petXd=%v", ws, res)
		}
		if res := call("petXsd", 1870, "onSystemMidMsg"); res != nil || items.items[1870].StackCount != 1 {
			t.Fatalf("ws=%v wrong item accepted: %v", ws, res)
		}
	}
}
