// FIX_50: what the clients receive from a wing operation, over RTMP (Flash) and WebSocket (H5): the slots, the wing, the
// stats, the pet, and the new look for the other players on the map.
package wing

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appwing "mcgame-server/internal/application/wing"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix50Items struct {
	domainitem.Repository
	items map[int64]*domainitem.Item
}

func (r *fix50Items) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	return r.items[id], nil
}
func (r *fix50Items) FindByCharacterID(context.Context, int64) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0, len(r.items))
	for _, it := range r.items {
		out = append(out, it)
	}
	return out, nil
}
func (r *fix50Items) FindByCharacterAndSlotType(_ context.Context, _ int64, slot domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.SlotType == slot {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *fix50Items) FindEquipped(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeEquipped)
}
func (r *fix50Items) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *fix50Items) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *fix50Items) Create(_ context.Context, it *domainitem.Item) error {
	it.ID = int64(900 + len(r.items))
	r.items[it.ID] = it
	return nil
}
func (r *fix50Items) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 100, nil
}

type fix50Chars struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *fix50Chars) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *fix50Chars) Update(context.Context, *domainchar.Character) error { return nil }

type fix50Pets struct{}

func (fix50Pets) GetActivePet(context.Context, int64) (*domainpet.Pet, error) {
	return &domainpet.Pet{ID: 77}, nil
}

type fix50Client struct {
	handler  *Handler
	items    *fix50Items
	service  *appitem.Service
	ctx      *rtmp.RPCContext
	self     *fusionTransport
	neighbor *fusionTransport
}

func newFix50Client(t *testing.T, protocol string) *fix50Client {
	t.Helper()
	data := gamedata.NewManager(nil, zap.NewNop())
	for table, rows := range map[string][]json.RawMessage{
		"TBL_EQUIPT_TEMPLATE": {json.RawMessage(`{"id":1678,"kind":13,"position":22,"resCode":2070390002001,"mainProp1":11,"mainPropNum1":300,"mainProp2":1,"mainPropNum2":1100,"prop1":6,"propNum1":2300,"prop2":7,"propNum2":2300}`)},
		"TBL_ITEM_TEMPLATE": {
			json.RawMessage(`{"id":8501,"kind":14,"type":1401,"color":0,"i1":1,"n1":20,"nextJewelTid":8502,"stackMax":99999}`),
			json.RawMessage(`{"id":8502,"kind":14,"type":1401,"color":1,"i1":1,"n1":40,"stackMax":99999}`),
		},
	} {
		if err := data.GetCache().LoadTable(table, rows); err != nil {
			t.Fatal(err)
		}
	}
	stack := func(id int64, tid, count int) *domainitem.Item {
		return &domainitem.Item{ID: id, CharacterID: 30, TemplateID: tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count}
	}
	repo := &fix50Items{items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 30, TemplateID: 1678, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 21, StackCount: 1, ColorCode: 4, IsBound: true,
			Properties: map[string]interface{}{"flag": `{"level":4,"curExp":490}`, "holeNum": 11, "mainPropNum1": 700, "mainPropNum2": 2600, "propNum1": 5300, "propNum2": 5300}},
		2: stack(2, 3627, 1), 3: stack(3, 2906, 9), 4: stack(4, 8501, 12), 5: stack(5, 2907, 20),
	}}
	itemService := appitem.NewService(repo, zap.NewNop())
	itemService.SetGameDataManager(data)
	chars := &fix50Chars{char: &domainchar.Character{ID: 30, Money: 1000000, Level: 50}}
	scene := rtmp.NewSceneManager()
	c := &fix50Client{items: repo, service: itemService, self: &fusionTransport{kind: protocol}, neighbor: &fusionTransport{kind: protocol}}
	conn, other := rtmp.NewConnection(1, nil, nil, zap.NewNop()), rtmp.NewConnection(2, nil, nil, zap.NewNop())
	for wire, link := range map[*fusionTransport]*rtmp.Connection{c.self: conn, c.neighbor: other} {
		link.GetSession().Protocol = protocol
		link.SetTransport(wire)
		link.SetSceneInfo(5, 30)
		scene.AddToScene(link.GetChannelID(), 5, link)
	}
	conn.SetCharacter("30")
	c.handler = NewHandler(appwing.NewService(repo, chars, itemService, data, zap.NewNop()), scene, zap.NewNop())
	c.handler.SetStatRefreshDeps(appchar.NewService(chars, zap.NewNop()), itemService)
	c.handler.SetPetProvider(fix50Pets{})
	c.ctx = &rtmp.RPCContext{Context: context.Background(), Connection: conn, ConnID: 1, CharacterID: "30"}
	return c
}

func (c *fix50Client) last(wire *fusionTransport, method string) []interface{} {
	for i := len(wire.calls) - 1; i >= 0; i-- {
		if wire.calls[i].method == method {
			return wire.calls[i].args
		}
	}
	return nil
}

func TestFix50_LevelUpShowsTheNewLookToEveryone(t *testing.T) {
	const look = int64(2070390009003)
	for _, protocol := range []string{"rtmp", "ws"} {
		c := newFix50Client(t, protocol)
		if _, err := c.handler.NewWingAdvanced(c.ctx, []interface{}{false, float64(2)}); err != nil {
			t.Fatal(err)
		}
		for who, wire := range map[string]*fusionTransport{"self": c.self, "neighbor": c.neighbor} {
			args := c.last(wire, "onWingOn")
			if args == nil {
				t.Fatalf("%s: %s got no onWingOn: %+v", protocol, who, wire.calls)
			}
			if payload := args[0].(map[string]interface{}); payload["resCode"] != look || payload["cid"] != int64(30) {
				t.Fatalf("%s: %s got %v", protocol, who, payload)
			}
		}
		for _, method := range []string{"onDelCharactorSlot", "onChangeEquiptInst", "onUPP", "onInitViewProp", "onShowNewWingPro", "updateCritItemNum"} {
			if c.last(c.self, method) == nil {
				t.Fatalf("%s: %s missing", protocol, method)
			}
		}
		panel := c.last(c.self, "onShowNewWingPro")[0].(map[string]interface{})
		if panel["level"] != 5 || panel["curRescode"] != look {
			t.Fatalf("%s: panel %v", protocol, panel)
		}
		raw, _ := json.Marshal(c.items.items[1].Properties)
		stored := map[string]interface{}{}
		if err := json.Unmarshal(raw, &stored); err != nil {
			t.Fatal(err)
		}
		c.items.items[1].Properties = stored
		if got := c.service.BuildCharacterAppearance(context.Background(), 30, 0).Apply(nil)["wingResCode"]; got != look {
			t.Fatalf("%s: after relog the map and battle show %v (%T)", protocol, got, got)
		}
		reply, _ := c.handler.ChangeWingRes(c.ctx, []interface{}{float64(0)})
		if reply.(map[string]interface{})["newResCode"] != int64(2070390002001) || c.last(c.neighbor, "onWingOn")[0].(map[string]interface{})["resCode"] != int64(2070390002001) {
			t.Fatalf("%s: old look %v", protocol, reply)
		}
	}
}

func TestFix50_StarHoleAndFeatherPushSlotsStatsAndPet(t *testing.T) {
	for _, protocol := range []string{"rtmp", "ws"} {
		c := newFix50Client(t, protocol)
		reply, _ := c.handler.AddWingStar(c.ctx, []interface{}{float64(5), float64(1), float64(3), float64(0)})
		if reply.(map[string]interface{})["upgradeNum"] != 1 {
			t.Fatalf("%s: star %v", protocol, reply)
		}
		if args := c.last(c.self, "onUpChaSlotStackNum"); args == nil || args[0] != float64(3) || args[1] != float64(4) {
			t.Fatalf("%s: stones %v", protocol, args)
		}
		if c.last(c.self, "onInitViewProp") == nil || c.last(c.self, "onRefreshPetProp") != nil {
			t.Fatalf("%s: star pushed %+v", protocol, c.self.calls)
		}
		reply, _ = c.handler.AddWingHole(c.ctx, []interface{}{float64(1), float64(5)})
		if reply.(map[string]interface{})["h"] != 21 || c.last(c.self, "onChangeEquiptInst")[0].(map[string]interface{})["holeNum"] != 21 {
			t.Fatalf("%s: hole %v", protocol, reply)
		}
		sets := map[string]interface{}{"2": map[string]interface{}{"idx": float64(4), "flag": false}}
		if placed, _ := c.handler.AddWingFeather(c.ctx, []interface{}{float64(1), sets}); placed != 1 || c.last(c.self, "onRefreshPetProp") == nil {
			t.Fatalf("%s: pet feather placed %v, calls %+v", protocol, placed, c.self.calls)
		}
		c.self.calls = nil
		if removed, _ := c.handler.FeatherDel(c.ctx, []interface{}{float64(1), float64(2)}); removed != true || c.last(c.self, "onRefreshPetProp") == nil || c.last(c.self, "onAddCharactorSlot") == nil {
			t.Fatalf("%s: removal %v, calls %+v", protocol, removed, c.self.calls)
		}
	}
}

func TestFix50_UpgradeButtonsSendABoolean(t *testing.T) {
	for once, left := range map[bool]int{true: 7, false: 2} {
		c := newFix50Client(t, "ws")
		reply, _ := c.handler.FeatherUpdate(c.ctx, []interface{}{float64(4), float64(-1), float64(-1), once, false})
		if reply.(map[string]interface{})["num"] != left {
			t.Fatalf("once %v: %v", once, reply)
		}
	}
}
