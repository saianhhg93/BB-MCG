// FIX_78 Part A tests (#1, #3): verifies magicweapon ops that change spirituality
// (upgrade worn, upgrade bag, resetProp, transfer, resolve, paid stage) each emit
// exactly one onInitViewProp with the persisted spirituality value, and failed ops do not mutate state.
package magicweapon

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type countWire struct {
	mu   sync.Mutex
	kind string
	all  map[string][][]interface{}
}

func newCountWire(kind string) *countWire {
	return &countWire{kind: kind, all: map[string][][]interface{}{}}
}

func (w *countWire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.all[method] = append(w.all[method], args)
	return nil
}

func (w *countWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}

func (w *countWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *countWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *countWire) Kind() string                                          { return w.kind }
func (w *countWire) Close() error                                          { return nil }

func (w *countWire) reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.all = map[string][][]interface{}{}
}

func (w *countWire) assertSingleInitViewProp(t *testing.T, label, wantSpirit string) {
	t.Helper()
	w.mu.Lock()
	calls := append([][]interface{}(nil), w.all["onInitViewProp"]...)
	w.mu.Unlock()
	if len(calls) != 1 {
		t.Fatalf("%s: expected 1 onInitViewProp, got %d", label, len(calls))
	}
	props, _ := calls[0][0].(map[string]interface{})
	if props["spirituality"] != wantSpirit {
		t.Fatalf("%s: onInitViewProp spirituality=%#v, want %q", label, props["spirituality"], wantSpirit)
	}
}

func TestFIX78A_MagicWeaponOpsSendSingleInitViewProp(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		data := memrepo.GameData(t, map[string][]string{
			"TBL_EQUIPT_TEMPLATE": {
				`{"id":1349,"kind":8,"type":800,"position":15,"mainProp1":1,"mainPropNum1":1114,"mainProp2":11,"mainPropNum2":46}`,
			},
			"TBL_ITEM_TEMPLATE": {
				`{"id":2356,"kind":5,"stackMax":999}`,
				`{"id":4758,"kind":5,"stackMax":999}`,
				`{"id":3228,"kind":5,"stackMax":999}`,
			},
			"TBL_ARTIFACT": {
				`{"id":1,"tid":1349,"level":1,"item_num":10,"spirit_num":100000,"rate":100,"prop_num1":1006,"prop_num2":41}`,
				`{"id":2,"tid":1349,"level":2,"item_num":10,"spirit_num":200000,"rate":100,"prop_num1":1015,"prop_num2":42}`,
				`{"id":3,"tid":1349,"level":15,"item_num":30,"spirit_num":1500000,"rate":50,"prop_num1":1123,"prop_num2":46}`,
			},
		})
		worn := &domainitem.Item{ID: 10, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: domainmw.SlotPositionMain - 1,
			StackCount: 1, IsBound: true, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 500, "mainProp2": 11, "mainPropNum2": 20}}
		bag := &domainitem.Item{ID: 11, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 0,
			StackCount: 1, IsBound: true, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 500, "mainProp2": 11, "mainPropNum2": 20}}
		stageGear := &domainitem.Item{ID: 12, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 1,
			StackCount: 1, IsBound: true, StarLevel: 20, ColorCode: 4, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 1006, "mainProp2": 11, "mainPropNum2": 41}}
		stageStone := &domainitem.Item{ID: 13, CharacterID: 1, TemplateID: domainmw.StoneStageEight, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 50}
		xferDst := &domainitem.Item{ID: 14, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 3,
			StackCount: 1, IsBound: true, StarLevel: 5, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 600, "mainProp2": 11, "mainPropNum2": 25}}
		xferSrc := &domainitem.Item{ID: 15, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 4,
			StackCount: 1, IsBound: true, StarLevel: 1, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 500, "mainProp2": 11, "mainPropNum2": 20}}
		resolveGear := &domainitem.Item{ID: 16, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 5,
			StackCount: 1, IsBound: true, StarLevel: 2, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 500, "mainProp2": 11, "mainPropNum2": 20}}
		resetGear := &domainitem.Item{ID: 17, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 6,
			StackCount: 1, IsBound: true, StarLevel: 5, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 500, "mainProp2": 11, "mainPropNum2": 20}}
		resetStone := &domainitem.Item{ID: 18, CharacterID: 1, TemplateID: domainmw.StoneProp, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 7, StackCount: 10}
		transStone := &domainitem.Item{ID: 19, CharacterID: 1, TemplateID: domainmw.StoneTrans, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 8, StackCount: 10}

		chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 100, BagSlotNum: 1, Spirituality: "5000000"})
		itemSvc := appitem.NewService(memrepo.NewItems(worn, bag, stageGear, stageStone, xferDst, xferSrc, resolveGear, resetGear, resetStone, transStone), zap.NewNop())
		itemSvc.SetCharacterRepository(chars)
		itemSvc.SetGameDataManager(data)
		mwSvc := appmw.NewService(itemSvc, data, zap.NewNop())
		h := NewHandler(mwSvc, itemSvc, appchar.NewService(chars, zap.NewNop()), data, zap.NewNop())

		w := newCountWire(kind)
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetTransport(w)
		ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}

		check := func(name string, call func()) {
			w.reset()
			call()
			ch, _ := chars.FindByID(ctx.Context, 1)
			w.assertSingleInitViewProp(t, kind+"/"+name, ch.Spirituality)
		}

		check("upgrade_worn", func() { _, _ = h.MWeaponUpgrade(ctx, []interface{}{float64(10)}) })
		check("upgrade_bag", func() { _, _ = h.MWeaponUpgrade(ctx, []interface{}{float64(11)}) })
		check("reset_prop", func() { _, _ = h.MagicWeaponResetProp(ctx, []interface{}{float64(17), float64(18)}) })
		check("transfer", func() { _, _ = h.MWTrans(ctx, []interface{}{float64(15), float64(14), float64(19), "pw"}) })
		check("resolve", func() { _, _ = h.MagicWeaponResolve(ctx, []interface{}{float64(16), "pw"}) })
		check("stage_paid", func() { _, _ = h.MagicWeaponStage(ctx, []interface{}{float64(12), float64(13)}) })

		chBefore, _ := chars.FindByID(ctx.Context, 1)
		w.reset()
		chBefore.Spirituality = "0"
		_ = chars.Update(ctx.Context, chBefore)
		_, _ = h.MWeaponUpgrade(ctx, []interface{}{float64(10)})
		chAfter, _ := chars.FindByID(ctx.Context, 1)
		if chAfter.Spirituality != "0" || len(w.all["onInitViewProp"]) != 0 {
			t.Fatalf("%s failed upgrade must keep spirituality=0 and send 0 onInitViewProp, got sp=%q calls=%d", kind, chAfter.Spirituality, len(w.all["onInitViewProp"]))
		}
	}
}
