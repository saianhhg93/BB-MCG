// FIX_51: replies and pushes of the divine artifact tab, the same on Flash and H5.
package magicweapon

import (
	"context"
	"sync"
	"testing"
	"time"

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

type wire struct {
	mu   sync.Mutex
	kind string
	sent map[string][]interface{}
}

func (w *wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sent[method] = args
	return nil
}
func (w *wire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *wire) Kind() string                                          { return w.kind }
func (w *wire) Close() error                                          { return nil }

func TestFIX51_RepliesAndPushesOnBothClients(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		data := memrepo.GameData(t, map[string][]string{
			"TBL_EQUIPT_TEMPLATE": {
				`{"id":700,"kind":8,"type":800,"position":15,"mainProp1":1,"mainPropNum1":1000,"mainProp2":11,"mainPropNum2":100}`,
				`{"id":710,"kind":8,"type":801,"position":16,"color":2}`,
			},
			"TBL_ITEM_TEMPLATE": {`{"id":3740,"kind":5,"stackMax":999}`},
		})
		main := &domainitem.Item{ID: 10, CharacterID: 1, TemplateID: 700, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: domainmw.SlotPositionMain-1,
			StackCount: 1, IsBound: true, ColorCode: 2, Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 500, "mainProp2": 11, "mainPropNum2": 50}}
		sub := &domainitem.Item{ID: 11, CharacterID: 1, TemplateID: 710, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 1,
			StackCount: 1, IsBound: true, ColorCode: 3, Properties: map[string]interface{}{"flag": `{"succ0":{"propType":1,"propVal":1500}}`}}
		stone := &domainitem.Item{ID: 12, CharacterID: 1, TemplateID: domainmw.StoneSuccinct, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 10}
		until := time.Now().Add(time.Hour)
		chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 90, Spirituality: "400000", VIPType: 1, VIPExpiresAt: &until})
		itemSvc := appitem.NewService(memrepo.NewItems(main, sub, stone), zap.NewNop())
		itemSvc.SetCharacterRepository(chars)
		itemSvc.SetGameDataManager(data)
		h := NewHandler(appmw.NewService(itemSvc, data, zap.NewNop()), itemSvc, appchar.NewService(chars, zap.NewNop()), data, zap.NewNop())
		out := &wire{kind: kind, sent: map[string][]interface{}{}}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetTransport(out)
		ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}

		if _, err := h.MWeaponUpgrade(ctx, []interface{}{float64(10)}); err != nil || out.sent["onAddCharactorSlot"] == nil || out.sent["onUPP"] == nil {
			t.Fatalf("%s: upgrade %v pushes %v", kind, err, out.sent)
		}
		if _, err := h.SucinctMWByVip(ctx, []interface{}{float64(11), []interface{}{false, true, true}, false}); err != nil {
			t.Fatal(err)
		}
		panel, _ := out.sent["showVipSuccinctPanel"][0].(map[string]interface{})
		if rounds, _ := panel["resultArr"].(map[string]interface{}); len(rounds) != 10 || rounds["vip9"] == nil {
			t.Fatalf("%s: panel %v", kind, panel)
		}
		raw, err := h.OnSureSuccinctMW(ctx, []interface{}{float64(1), float64(9)})
		if reply, _ := raw.(map[string]interface{}); err != nil || reply["f"] != true || reply["flag"] == nil {
			t.Fatalf("%s: save %v %v", kind, raw, err)
		}
		delete(out.sent, "onSystemMidMsgOrNote")
		if raw, _ = h.SucinctMW(ctx, []interface{}{float64(11), []interface{}{false, true, true}, false}); raw != nil || out.sent["onSystemMidMsgOrNote"] == nil {
			t.Fatalf("%s: no stones left: %v", kind, raw)
		}
	}
}
