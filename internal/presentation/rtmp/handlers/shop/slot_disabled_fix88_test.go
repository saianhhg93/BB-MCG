// FIX_88 Part B shop test: disabled slot 2000745 (item 1540) cannot be purchased through any buy RPC.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appshop "mcgame-server/internal/application/shop"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix88B_DisabledSlot2000745CannotBeBought(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	loadTbl := func(tbl string, row string) {
		if err := mgr.GetCache().LoadTable(tbl, []json.RawMessage{json.RawMessage(row)}); err != nil {
			t.Fatalf("LoadTable(%s): %v", tbl, err)
		}
	}
	loadTbl(models.TableShop, `{"id":67,"name":"Shop Pet","type":1,"is_enabled":true}`)
	loadTbl(models.TableShopSlot, `{"id":2000745,"sid":67,"item_id":1540,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":348,"st":0,"is_enabled":false}`)
	loadTbl(models.TableItemTemplate, `{"id":1540,"name":"Chìa Khóa Long Hồn","type":509,"use_type":1,"stack_max":99999}`)

	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 10, Name: "Tester", Gold: 500, GoldBind: 500, BagSlots: 60})
	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(mgr)

	svc := appshop.NewService()
	svc.SetGameDataManager(mgr)
	svc.SetCharacterRepository(charRepo)
	svc.SetItemService(itemSvc)

	h := NewHandler(zap.NewNop(), svc)
	h.SetGameDataManager(mgr)

	calls := []struct {
		name string
		fn   func(*rtmp.RPCContext) (interface{}, error)
	}{
		{"BuyItemClient", func(ctx *rtmp.RPCContext) (interface{}, error) {
			return h.BuyItemClient(ctx, []interface{}{float64(2000745), float64(1)})
		}},
		{"BuyAmountItemClient", func(ctx *rtmp.RPCContext) (interface{}, error) {
			return h.BuyAmountItemClient(ctx, []interface{}{float64(2000745), float64(1)})
		}},
		{"BuySystemItemClient", func(ctx *rtmp.RPCContext) (interface{}, error) {
			return h.BuySystemItemClient(ctx, []interface{}{float64(2000745), float64(1)})
		}},
		{"BuySystemItemMulti", func(ctx *rtmp.RPCContext) (interface{}, error) {
			return h.BuySystemItemMulti(ctx, []interface{}{map[string]interface{}{"2000745": float64(1)}})
		}},
	}

	for _, tc := range calls {
		tr := &captureShopTransport{kind: "rtmp"}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "10", Connection: conn}

		_, err := tc.fn(ctx)
		if err != nil {
			t.Fatalf("%s returned unexpected error: %v", tc.name, err)
		}
		if len(tr.callbacks) == 0 || tr.callbacks[0] != "onRedMsg" {
			t.Errorf("%s callbacks = %v, want onRedMsg", tc.name, tr.callbacks)
		}
		for _, cb := range tr.callbacks {
			if cb == "onAddItem" {
				t.Errorf("%s unexpectedly sent onAddItem", tc.name)
			}
		}
		ch, _ := charRepo.FindByID(context.Background(), 10)
		if ch.Gold != 500 || ch.GoldBind != 500 {
			t.Errorf("%s changed gold to %d/%d", tc.name, ch.Gold, ch.GoldBind)
		}
		items, _ := itemRepo.FindByCharacterAndSlotType(context.Background(), 10, domainitem.SlotTypeBag)
		if len(items) != 0 {
			t.Errorf("%s added %d items to bag", tc.name, len(items))
		}
	}
}
