// FIX_107: purchases paid with event currencies report the right balance, and the World Cup shop RPC sells only its own
// slots.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func newWorldCupShop(t *testing.T) (ShopService, *character.Character) {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		var raw []json.RawMessage
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		if err := manager.GetCache().LoadTable(table, raw); err != nil {
			t.Fatal(err)
		}
	}
	load(models.TableItemTemplate, `{"id":5001,"name":"Quà","price":20,"stack_max":99}`)
	load(models.TableShopSlot,
		`{"id":1,"sid":107,"item_id":5001,"type":29,"p_type1":30,"p_num1":600}`,
		`{"id":2,"sid":107,"item_id":5001,"type":29,"p_type1":29,"p_num1":40}`,
		`{"id":3,"sid":90,"item_id":5001,"type":29,"p_type1":15,"p_num1":5}`)
	char := &character.Character{ID: 1, Name: "buyer", BagSlotNum: 1, Money: 777, GoldWorldCup: 1000, WorldCupPoint: 50, FishingPoint: 9}
	items := appitem.NewService(newPurchaseSyncItemRepo(), zap.NewNop())
	items.SetGameDataManager(manager)
	svc := NewService()
	svc.SetGameDataManager(manager)
	svc.SetItemService(items)
	svc.SetCharacterRepository(newVIPShopCharacterRepo(char))
	return svc, char
}

func TestBuyWorldCupItem(t *testing.T) {
	ctx := context.Background()
	svc, _ := newWorldCupShop(t)
	for slot, want := range map[int]CurrencySpent{
		1: {Key: "wcPnt18gold", Label: "Vàng World Cup", Amount: 600, Left: 400},
		2: {Key: "wcPnt18", Label: "Điểm World Cup", Amount: 40, Left: 10},
	} {
		res, err := svc.BuyWorldCupItem(ctx, 1, slot, 5001)
		if err != nil || len(res.Spent) != 1 || res.Spent[0] != want {
			t.Fatalf("slot %d: %+v %v", slot, res, err)
		}
		if _, err := svc.BuyWorldCupItem(ctx, 1, slot, 5001); err == nil {
			t.Fatalf("slot %d sold without enough points", slot)
		}
	}
}

func TestBuyWorldCupItemOnlySellsItsShop(t *testing.T) {
	ctx := context.Background()
	svc, _ := newWorldCupShop(t)
	if _, err := svc.BuyWorldCupItem(ctx, 1, 3, 5001); err == nil {
		t.Fatal("a slot of another shop was sold")
	}
	if _, err := svc.BuyWorldCupItem(ctx, 1, 1, 9); err == nil {
		t.Fatal("a slot was sold for a different item")
	}
	res, err := svc.BuyItem(ctx, 1, 3, 1)
	if err != nil || res.NewMoney != 4 || res.Spent[0].Key != "fishPnt" {
		t.Fatalf("fishing shop: %+v %v", res, err)
	}
}
