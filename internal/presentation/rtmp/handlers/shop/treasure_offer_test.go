// The Treasure Bowl sells only the offer the server shows at that position, at the server price.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/phase6events"
	appshop "mcgame-server/internal/application/shop"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestBuyTreasureItemSerSellsOnlyServerOffers(t *testing.T) {
	ctx := context.Background()
	chars := &limitTestCharRepo{char: &domainchar.Character{ID: 1, Gold: 50, BagSlots: 30}}
	items := &limitTestItemRepo{items: map[int64]*domainitem.Item{}}
	gd := gamedata.NewManager(&limitTestGDRepo{tables: map[string][]json.RawMessage{
		models.TableItemTemplate: {
			json.RawMessage(`{"id":4726,"name":"Offer","kind":5,"type":3,"stack_max":99}`),
			json.RawMessage(`{"id":7002,"name":"Rare","kind":9,"type":3,"stack_max":99}`),
		},
	}}, zap.NewNop())
	if err := gd.LoadAll(ctx); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetCharacterRepository(chars)
	itemSvc.SetGameDataManager(gd)
	svc := appshop.NewService()
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(gd)
	svc.SetItemService(itemSvc)
	h := NewHandler(zap.NewNop(), svc)
	rpc := &rtmp.RPCContext{Context: ctx, CharacterID: "1"}
	offer := []interface{}{float64(2), float64(29), float64(4726)}

	if got, _ := h.BuyTreasureItemSer(rpc, offer); got != false {
		t.Fatal("sold without a list of offers")
	}
	h.SetTreasureOffers(&phase6events.Service{})
	for name, args := range map[string][]interface{}{
		"no args":        nil,
		"item id only":   {float64(7002)},
		"another item":   {float64(2), float64(29), float64(7002)},
		"wrong position": {float64(3), float64(29), float64(4726)},
		"equipment":      {float64(2), float64(19), float64(4726)},
		"out of range":   {float64(6), float64(29), float64(4730)},
		"negative":       {float64(-1), float64(29), float64(4723)},
	} {
		if got, _ := h.BuyTreasureItemSer(rpc, args); got != false {
			t.Fatalf("%s was sold", name)
		}
	}
	if chars.char.Gold != 50 || len(items.items) != 0 {
		t.Fatalf("refused purchases changed the character: gold=%d items=%d", chars.char.Gold, len(items.items))
	}

	if got, _ := h.BuyTreasureItemSer(rpc, offer); got != true {
		t.Fatal("the shown offer was refused")
	}
	if chars.char.Gold != 30 || len(items.items) != 1 {
		t.Fatalf("gold=%d items=%d, want 30 and 1", chars.char.Gold, len(items.items))
	}
	if got, _ := h.BuyTreasureItemSer(rpc, []interface{}{"2", "29", "4726"}); got != true {
		t.Fatal("H5 sends the position as text and must be accepted")
	}
}

func TestTreasureBowlShowsThePriceItCharges(t *testing.T) {
	svc := phase6events.NewService(nil, nil, nil, nil, nil, zap.NewNop())
	conf := svc.InitTreasureBowlWithList(context.Background())["tconf"].(map[string]interface{})
	if len(conf) != 6 {
		t.Fatalf("offers = %d", len(conf))
	}
	for key, raw := range conf {
		row := raw.(map[string]interface{})
		itemID, gold, ok := svc.TreasureOffer(parseIntVal(key))
		if !ok || row["iid"] != itemID || row["p"] != 0 || int64(row["g"].(int)) != gold {
			t.Fatalf("offer %s shows %v, charges item %d gold %d", key, row, itemID, gold)
		}
	}
}
