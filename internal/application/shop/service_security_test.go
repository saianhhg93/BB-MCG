// Security and overflow regression tests for Shop service.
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

func newSecurityTestShopService(t *testing.T, char *character.Character, priceGold int64) (ShopService, *vipShopCharacterRepo) {
	t.Helper()
	itemRepo := newPurchaseSyncItemRepo()
	itemService := appitem.NewService(itemRepo, zap.NewNop())

	manager := gamedata.NewManager(nil, zap.NewNop())
	slotRaw, err := json.Marshal(models.ShopSlotTemplate{
		ID:     1001,
		ItemID: 158,
		Type:   29,
		Gold:   float64(priceGold),
		Gt:     1,
	})
	if err != nil {
		t.Fatalf("marshal shop slot: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableShopSlot, []json.RawMessage{slotRaw}); err != nil {
		t.Fatalf("load shop slot: %v", err)
	}
	itemRaw, err := json.Marshal(models.ItemTemplateTemplate{
		ID:         158,
		Name:       "Security Potion",
		Gold:       float64(priceGold),
		StackMax:   99,
		SingleFlag: 0,
		Kind:       0,
	})
	if err != nil {
		t.Fatalf("marshal item template: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{itemRaw}); err != nil {
		t.Fatalf("load item template: %v", err)
	}
	itemService.SetGameDataManager(manager)

	charRepo := newVIPShopCharacterRepo(char)
	svc := NewService()
	svc.SetGameDataManager(manager)
	svc.SetItemService(itemService)
	svc.SetCharacterRepository(charRepo)
	return svc, charRepo
}

func TestShop_NegativeAndOverflowAmountsRejected(t *testing.T) {
	ctx := context.Background()
	char := &character.Character{
		ID:         1,
		Name:       "tester",
		Gold:       5000,
		GoldBind:   5000,
		BagSlotNum: 1,
	}
	svc, charRepo := newSecurityTestShopService(t, char, 100)

	for _, badAmt := range []int{0, -1, -100, 100000} {
		if _, err := svc.BuyItem(ctx, 1, 1001, badAmt); err == nil {
			t.Fatalf("BuyItem(%d) expected error, got nil", badAmt)
		}
		if _, err := svc.BuySystemItem(ctx, 1, 1001, badAmt); err == nil {
			t.Fatalf("BuySystemItem(%d) expected error, got nil", badAmt)
		}
		if _, err := svc.BuySystemItemMulti(ctx, 1, []PurchaseRequest{{ShopSlotID: 1001, Amount: badAmt}}); err == nil {
			t.Fatalf("BuySystemItemMulti(%d) expected error, got nil", badAmt)
		}
	}

	overflowSvc, overflowRepo := newSecurityTestShopService(t, &character.Character{
		ID:         2,
		Name:       "overflow",
		Gold:       9000000000000000000,
		BagSlotNum: 1,
	}, 1000000000000000)
	if _, err := overflowSvc.BuySystemItem(ctx, 2, 1001, 50000); err == nil {
		t.Fatalf("expected int64 multiplication overflow error, got nil")
	}

	gotChar, _ := charRepo.FindByID(ctx, 1)
	if gotChar.Gold != 5000 || gotChar.GoldBind != 5000 {
		t.Fatalf("character gold mutated after rejected purchases: %+v", gotChar)
	}
	gotOverflow, _ := overflowRepo.FindByID(ctx, 2)
	if gotOverflow.Gold != 9000000000000000000 {
		t.Fatalf("overflow character gold mutated: %d", gotOverflow.Gold)
	}
}
