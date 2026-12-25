// FIX_51: the whole seal of all twelve positions through the RPCs of Flash and H5, with real stats behind it: bore ten
// holes, set, level up, skill gem, take out. Every step must refresh the bag and the stats in the same call.
package stoneseal

import (
	"context"
	"fmt"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appskillgem "mcgame-server/internal/application/skillgem"
	appstatfeature "mcgame-server/internal/application/statfeature"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	skillgemhandler "mcgame-server/internal/presentation/rtmp/handlers/skillgem"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type capture struct {
	mu   sync.Mutex
	kind string
	sent map[string][][]interface{}
}

func (c *capture) WriteCommand(_ context.Context, method string, args []interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent[method] = append(c.sent[method], args)
	return nil
}

func (c *capture) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return c.WriteCommand(ctx, method, args)
}

func (c *capture) WriteResult(context.Context, int64, interface{}) error { return nil }
func (c *capture) WriteError(context.Context, int64, error) error        { return nil }
func (c *capture) Kind() string                                          { return c.kind }
func (c *capture) Close() error                                          { return nil }

func (c *capture) drain() map[string][][]interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	sent := c.sent
	c.sent = map[string][][]interface{}{}
	return sent
}

type world struct {
	t       *testing.T
	ctx     *rtmp.RPCContext
	out     *capture
	seal    *Handler
	gems    *skillgemhandler.Handler
	gemSvc  *appskillgem.Service
	itemSvc *appitem.Service
	items   *memrepo.Items
	chars   *memrepo.Characters
	data    *gamedata.Manager
}

func newWorld(t *testing.T, protocol string) *world {
	data := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":16,"kind":6,"type":600,"stackMax":99999}`,
			`{"id":11,"kind":5,"type":503,"propType":1,"color":4,"stackMax":99999}`,
			`{"id":12,"kind":5,"type":503,"propType":6,"color":4,"stackMax":99999}`,
			`{"id":9102,"type":505,"skillId":401,"level":5,"stackMax":99}`,
			`{"id":64,"kind":5,"type":503,"propType":2,"propl_num":10,"proplNum":10,"color":4,"stackMax":99999}`,
		},
		"TBL_SKILL": {`{"id":401,"name":"Fireball","level":5}`},
	})
	char := &domainchar.Character{ID: 1, Level: 100, ClassID: 1, Attack: 1000, StoneSealPoint: 1000000, BagSlotNum: 210}
	w := &world{t: t, data: data, items: memrepo.NewItems(), chars: memrepo.NewCharacters(char), out: &capture{kind: protocol, sent: map[string][][]interface{}{}}}
	for sid := 1; sid <= 12; sid++ {
		props := map[string]interface{}{"holeNum": 10}
		for hole := 1; hole <= 10; hole++ {
			props[fmt.Sprintf("t%d", hole)] = 11
		}
		w.items.Put(&domainitem.Item{ID: int64(sid), CharacterID: 1, TemplateID: 5000 + sid, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: sid - 1, StackCount: 1, Properties: props})
	}
	stack := func(id int64, tid, count, color int) {
		w.items.Put(&domainitem.Item{ID: id, CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count, ColorCode: color})
	}
	for color := 0; color < 5; color++ {
		stack(int64(20+color), 16, 24, color)
	}
	stack(30, 12, 120, 0)
	stack(31, 9102, 1, 0)
	stack(32, 64, 130, 4)

	features := memrepo.NewFeatures()
	stats := appstatfeature.NewService(features, zap.NewNop())
	stats.SetGameDataManager(data)
	stats.SetItemRepository(w.items)
	w.itemSvc = appitem.NewService(w.items, zap.NewNop())
	w.itemSvc.SetGameDataManager(data)
	w.itemSvc.SetCharacterBonusProvider(stats)
	sealSvc := appstoneseal.NewService(features, w.chars, w.itemSvc, zap.NewNop())
	w.gemSvc = appskillgem.NewService(features, w.chars, w.itemSvc, sealSvc, data, zap.NewNop())
	w.gems = skillgemhandler.NewHandler(w.gemSvc, zap.NewNop())
	w.seal = NewHandler(sealSvc, zap.NewNop())
	w.seal.SetItemService(w.itemSvc)
	w.seal.SetBagSource(w.itemSvc)
	w.seal.SetGemSource(w.gemSvc)
	w.seal.SetCharacterService(w.chars)
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(w.out)
	conn.SetProtocol(protocol)
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	w.ctx = &rtmp.RPCContext{ConnID: 1, CharacterID: "1", Context: context.Background(), Connection: conn}
	return w
}

func (w *world) attack() int {
	hero := &domainchar.Character{Attack: 1000}
	hero.ApplyEquipmentBonuses(w.itemSvc.AggregateEquipmentStats(context.Background(), 1))
	return hero.Attack
}

func (w *world) call(name string, rpc func(*rtmp.RPCContext, []interface{}) (interface{}, error), args ...interface{}) (map[string]interface{}, map[string][][]interface{}) {
	w.t.Helper()
	w.out.drain()
	raw, err := rpc(w.ctx, args)
	reply, ok := raw.(map[string]interface{})
	if err != nil || !ok || reply["flag"] != true {
		w.t.Fatalf("%s%v = %v, %v, %v", name, args, raw, err, w.out.drain()["onSystemMidMsgOrNote"])
	}
	return reply, w.out.drain()
}

func (w *world) statsPushed(name string, sent map[string][][]interface{}) {
	w.t.Helper()
	if len(sent["onUPP"]) != 1 || len(sent["onInitViewProp"]) != 1 {
		w.t.Fatalf("%s pushed %d onUPP and %d onInitViewProp", name, len(sent["onUPP"]), len(sent["onInitViewProp"]))
	}
	upp := sent["onUPP"][0][0].(map[string]interface{})
	if upp["stoneSealPoint"] != w.chars.Get(1).StoneSealPoint {
		w.t.Fatalf("%s left the dust at %v", name, upp["stoneSealPoint"])
	}
}

func testWholeSeal(t *testing.T, protocol string) {
	w := newWorld(t, protocol)
	colours := []int{0, 0, 1, 1, 2, 2, 3, 3, 4, 4}
	base := w.attack()
	for equip := 1; equip <= 12; equip++ {
		sid := float64(equip)
		start := w.attack()
		for hole := 1; hole <= 10; hole++ {
			reply, sent := w.call("bore", w.seal.Bore, sid, float64(hole), float64(2), float64(20+colours[hole-1]))
			w.statsPushed("bore", sent)
			if len(sent["onUpChaSlotStackNum"])+len(sent["onDelCharactorSlot"]) != 1 {
				t.Fatalf("diamond stack not refreshed: %v", sent)
			}
			holes := reply["data"].(map[string]interface{})[fmt.Sprint(equip)].(map[string]interface{})["data"].(map[string]interface{})
			if holes[fmt.Sprintf("s%d", hole)] != 0 {
				t.Fatalf("hole %d is %v, the client needs 0", hole, holes)
			}
			_, sent = w.call("set", w.seal.SetStone, sid, float64(hole), float64(30), false)
			w.statsPushed("set", sent)
		}
		levelOne := w.attack()
		for level := 2; level <= 5; level++ {
			before := w.attack()
			_, sent := w.call("level", w.seal.Succinct, sid, float64(3))
			w.statsPushed("level", sent)
			if w.attack() <= before {
				t.Fatalf("position %d level %d gives nothing: %d", equip, level, w.attack())
			}
		}
		if levelOne <= start {
			t.Fatalf("position %d stones give nothing: %d -> %d", equip, start, levelOne)
		}
	}
	full := w.attack()

	reply, sent := w.call("gem", w.gems.SkillGemSet, float64(3), float64(31), false)
	if reply["data"] == nil || len(sent["onDelCharactorSlot"]) != 1 {
		t.Fatalf("gem reply %v, pushes %v", reply, sent)
	}
	if on, _ := w.gemSvc.HasActiveGemSkill(context.Background(), 1, 401); !on {
		t.Fatal("a full seal must lend the skill")
	}
	_, sent = w.call("take one", w.seal.RemoveStone, float64(3), float64(10))
	w.statsPushed("take one", sent)
	if on, _ := w.gemSvc.HasActiveGemSkill(context.Background(), 1, 401); on || w.attack() >= full {
		t.Fatalf("nine stones: skill on %v, attack %d of %d", on, w.attack(), full)
	}
	if pushed := len(sent["onSkillGems"]); (pushed == 1) != (protocol == "ws") {
		t.Fatalf("%s got %d onSkillGems", protocol, pushed)
	}
	for equip := 1; equip <= 12; equip++ {
		_, sent = w.call("take all", w.seal.RemoveAllStone, float64(equip))
		w.statsPushed("take all", sent)
	}
	if w.attack() != base || w.items.Total(12) != 120 {
		t.Fatalf("after removal attack %d (base %d), %d stones", w.attack(), base, w.items.Total(12))
	}
	if _, sent = w.call("gem out", w.gems.SkillGemRemove, float64(3)); len(sent["onAddCharactorSlot"]) != 1 || w.items.Total(9102) != 1 {
		t.Fatalf("the book did not come back: %v", sent)
	}
}

func TestFix51_WholeSealFlash(t *testing.T) { testWholeSeal(t, "rtmp") }

func TestFix51_WholeSealH5(t *testing.T) { testWholeSeal(t, "ws") }

func TestFix51_RefusalTellsWhy(t *testing.T) {
	w := newWorld(t, "ws")
	reply, err := w.seal.Bore(w.ctx, []interface{}{float64(1), float64(1), float64(2), float64(24)})
	if err != nil || reply.(map[string]interface{})["flag"] != false {
		t.Fatalf("%v %v", reply, err)
	}
	if sent := w.out.drain(); len(sent["onSystemMidMsgOrNote"]) != 1 || len(sent["onUPP"]) != 0 {
		t.Fatalf("pushes %v", sent)
	}
}
