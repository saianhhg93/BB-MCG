// Purchases accept shop slot ids only, and the item template silver price applies to unpriced NPC slots alone.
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

const slotOnlyItem = 5001

func newSlotOnlyShop(t *testing.T) (ShopService, *vipShopCharacterRepo, *purchaseSyncItemRepo) {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		if err := manager.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load(models.TableItemTemplate,
		`{"id":5001,"name":"Potion","price":20,"stack_max":99}`,
		`{"id":5002,"name":"Mall gem","price":1000,"gold":588,"stack_max":99}`)
	load(models.TableEquiptTemplate, `{"id":6001,"name":"Sword","price":50,"gold":5,"kind":1}`)
	load(models.TableShopSlot,
		`{"id":10,"sid":2,"item_id":5001,"type":29}`,
		`{"id":11,"sid":70,"item_id":5001,"type":29,"point":68}`,
		`{"id":12,"sid":0,"item_id":5001,"type":29}`,
		`{"id":13,"sid":70,"item_id":5001,"type":29,"st":5}`,
		`{"id":14,"sid":2,"item_id":5002,"type":29}`)
	itemRepo := newPurchaseSyncItemRepo()
	items := appitem.NewService(itemRepo, zap.NewNop())
	items.SetGameDataManager(manager)
	chars := newVIPShopCharacterRepo(&character.Character{
		ID: 1, Name: "buyer", BagSlotNum: 1,
		Money: 100000, MoneyBind: 100000, Gold: 100000, GoldBind: 100000, Honor: 1000,
	})
	svc := NewService()
	svc.SetGameDataManager(manager)
	svc.SetItemService(items)
	svc.SetCharacterRepository(chars)
	return svc, chars, itemRepo
}

func TestTemplateIDsAreNotShopSlots(t *testing.T) {
	ctx := context.Background()
	svc, chars, items := newSlotOnlyShop(t)
	for _, id := range []int{slotOnlyItem, 5002, 6001} {
		if _, err := svc.BuyItem(ctx, 1, id, 1); err == nil {
			t.Fatalf("BuyItem accepted template %d", id)
		}
		if _, err := svc.BuySystemItem(ctx, 1, id, 1); err == nil {
			t.Fatalf("BuySystemItem accepted template %d", id)
		}
		if _, err := svc.BuyLimitTimeItem(ctx, 1, id, 1); err == nil {
			t.Fatalf("BuyLimitTimeItem accepted template %d", id)
		}
		if _, err := svc.BuySystemItemMulti(ctx, 1, []PurchaseRequest{{ShopSlotID: id, Amount: 1}}); err == nil {
			t.Fatalf("BuySystemItemMulti accepted template %d", id)
		}
	}
	assertNothingBought(t, chars, items)
}

func TestTemplateSilverPriceOnlyForUnpricedNPCSlots(t *testing.T) {
	ctx := context.Background()
	svc, chars, items := newSlotOnlyShop(t)
	for name, id := range map[string]int{"points": 11, "no shop": 12, "hidden": 13, "gold template": 14} {
		if _, err := svc.BuyItem(ctx, 1, id, 1); err == nil {
			t.Fatalf("%s slot %d was sold for cash", name, id)
		}
	}
	assertNothingBought(t, chars, items)

	if _, err := svc.BuyItem(ctx, 1, 10, 3); err != nil {
		t.Fatalf("NPC slot must sell at the template price: %v", err)
	}
	c, _ := chars.FindByID(ctx, 1)
	if c.MoneyBind != 100000-60 {
		t.Fatalf("bound silver = %d, want %d", c.MoneyBind, 100000-60)
	}
	if _, err := svc.BuySystemItem(ctx, 1, 11, 1); err != nil {
		t.Fatalf("point slot must still sell for points: %v", err)
	}
	if c, _ = chars.FindByID(ctx, 1); c.Honor != 1000-68 {
		t.Fatalf("points = %d, want %d", c.Honor, 1000-68)
	}
}

func TestSpecialGoldItemNeedsAPrice(t *testing.T) {
	svc, chars, items := newSlotOnlyShop(t)
	for _, gold := range []int64{0, -5} {
		if _, err := svc.BuySpecialGoldItem(context.Background(), 1, slotOnlyItem, 1, gold); err == nil {
			t.Fatalf("sold with price %d", gold)
		}
	}
	assertNothingBought(t, chars, items)
}

func assertNothingBought(t *testing.T, chars *vipShopCharacterRepo, items *purchaseSyncItemRepo) {
	t.Helper()
	c, err := chars.FindByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if c.Money != 100000 || c.MoneyBind != 100000 || c.Gold != 100000 || c.GoldBind != 100000 || c.Honor != 1000 {
		t.Fatalf("balance changed: %+v", c)
	}
	if len(items.items) != 0 {
		t.Fatalf("items created: %d", len(items.items))
	}
}
