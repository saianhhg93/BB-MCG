// Regression tests verifying SellItem, ExchangeItem, and GetUpdateLimit use real game data and inventory instead of mocks.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestSellItem_ExchangeItem_UpdateLimit_RealBehavior(t *testing.T) {
	ctx := context.Background()
	itemRepo := newPurchaseSyncItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())

	mgr := gamedata.NewManager(nil, zap.NewNop())
	tokenRaw, _ := json.Marshal(models.ItemTemplateTemplate{ID: 501, Name: "Rose", Price: 100, StackMax: 99})
	rewardRaw, _ := json.Marshal(models.ItemTemplateTemplate{ID: 500, Name: "Reward", Price: 200, StackMax: 99})
	creditRaw, _ := json.Marshal(models.CreditTemplate{ID: 1, ItemID: 500, Type: 29, CType1: 501, CNum1: 2, IsSell: 1})
	if err := mgr.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{tokenRaw, rewardRaw}); err != nil {
		t.Fatalf("LoadTable items: %v", err)
	}
	if err := mgr.GetCache().LoadTable(models.TableCredit, []json.RawMessage{creditRaw}); err != nil {
		t.Fatalf("LoadTable credit: %v", err)
	}
	itemSvc.SetGameDataManager(mgr)

	char := &character.Character{ID: 1, Name: "hero", Money: 100, BagSlotNum: 10}
	charRepo := newVIPShopCharacterRepo(char)

	svc := NewService()
	svc.SetGameDataManager(mgr)
	svc.SetItemService(itemSvc)
	svc.SetCharacterRepository(charRepo)

	added, err := itemSvc.AddItemWithBindAndColor(ctx, 1, 501, domainitem.ItemTypeMaterial, 5, false, 0)
	if err != nil {
		t.Fatalf("add token item: %v", err)
	}

	exRes, err := svc.ExchangeItem(ctx, 1, "1", 2)
	if err != nil {
		t.Fatalf("ExchangeItem failed: %v", err)
	}
	if len(exRes.AddedItemDTOs) == 0 || exRes.ItemData["i"] != 500 {
		t.Fatalf("unexpected exchange result: %+v", exRes)
	}
	rem, _ := itemSvc.CountCarriedItemsByTemplateID(ctx, 1, 501)
	if rem != 1 {
		t.Fatalf("expected 1 remaining token after spending 4, got %d", rem)
	}
	gotReward, _ := itemSvc.CountCarriedItemsByTemplateID(ctx, 1, 500)
	if gotReward != 2 {
		t.Fatalf("expected 2 exchanged rewards, got %d", gotReward)
	}

	sellRes, err := svc.SellItem(ctx, 1, added.ID)
	if err != nil {
		t.Fatalf("SellItem failed: %v", err)
	}
	if sellRes.NewMoney != 150 {
		t.Fatalf("expected NewMoney 100 + 50 = 150, got %d", sellRes.NewMoney)
	}
	if _, err := svc.SellItem(ctx, 1, added.ID); err == nil {
		t.Fatalf("expected error selling already-sold item")
	}

	lim, err := svc.GetUpdateLimit(ctx, 1)
	if err != nil {
		t.Fatalf("GetUpdateLimit error: %v", err)
	}
	if len(lim.DayDict) != 0 || len(lim.WeekDict) != 0 {
		t.Fatalf("expected non-mock empty limit maps, got %+v", lim)
	}
}
