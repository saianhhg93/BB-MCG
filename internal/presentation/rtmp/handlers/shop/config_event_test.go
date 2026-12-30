// Tests that the mall prices follow the event discount, that boxes paying Kim Phiếu keep their price and that the
// original prices are sent again once the discount is over.
package shop

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/clientdata"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func TestShopConfigFollowsEventDiscount(t *testing.T) {
	gd := gamedata.NewManager(&stubShopGameDataRepo{tables: map[string][]json.RawMessage{
		"TBL_SHOP_SLOT": {
			json.RawMessage(`{"id":100,"sid":36,"item_id":1001,"type":29,"gold":10,"amount":-1,"r":1,"position":1,"st":0}`),
			json.RawMessage(`{"id":101,"sid":36,"item_id":1274,"type":29,"gold":200,"amount":-1,"r":1,"position":2,"st":0}`),
		},
		"TBL_ITEM_AWARD": {json.RawMessage(`{"id":1,"item_id":1274,"award_id":4,"type":30,"count":100,"rate":100}`)},
	}}, zap.NewNop())
	if err := gd.LoadAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(gd.GetItemAwardsByItemID(1274)) != 1 {
		t.Fatal("award row not loaded, the test would prove nothing")
	}
	percent := 50
	appshop.SetEventDiscount(gd, func() int { return percent })
	defer appshop.SetEventDiscount(nil, nil)
	feed := feedWith(clientdata.ShopSlot{ID: 100, Sid: 36, Type: 29, ItemID: 1001, Gold: 10, Amount: -1, R: 1})
	if first := feed.entries(gd, false); len(first) != 2 {
		t.Fatalf("two slots differ from the client during the event: %v", first)
	}
	prices := strings.Join(feed.entries(gd, false), "\n")
	if !strings.Contains(prices, "obj.id=100;obj.sid=36;obj.itemId=1001;obj.type=29;obj.gold=5;") || !strings.Contains(prices, "obj.id=101;obj.sid=36;obj.itemId=1274;obj.type=29;obj.gold=200;") {
		t.Fatalf("during the event: %s", prices)
	}
	percent = 0
	if quiet := feed.entries(gd, false); len(quiet) != 1 {
		t.Fatalf("a new login needs only the slot the client does not know: %v", quiet)
	}
	batches := shopConfigBatches(feed.entries(gd, true))
	if len(batches) != 1 {
		t.Fatalf("after the event: %d batches", len(batches))
	}
	if first := batches[0][2].([]interface{})[0].(string); !strings.Contains(first, "obj.id=100;obj.sid=36;obj.itemId=1001;obj.type=29;obj.gold=10;") {
		t.Fatalf("after the event: %s", first)
	}
}
