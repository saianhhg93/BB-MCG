// Regression tests for FIX_21.3 VIP Shop deduct-before-record so failed buy does not consume slot quota.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestBuyVIPShopItem_InsufficientGoldDoesNotRecordPurchase(t *testing.T) {
	ctx := context.Background()
	char := newActiveVIPShopCharacter(2026, "poor-vip")
	char.Gold = 1
	char.BagSlotNum = 20

	gd := newVIPShopTestManager(t)
	itemRecords := make([]json.RawMessage, 0, 7)
	for i := range 7 {
		b, err := json.Marshal(models.ItemTemplateTemplate{
			ID:       int64(6001 + i),
			Name:     "VIP Item",
			Kind:     1,
			Type:     3,
			StackMax: 99,
		})
		if err != nil {
			t.Fatalf("json.Marshal item: %v", err)
		}
		itemRecords = append(itemRecords, b)
	}
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, itemRecords); err != nil {
		t.Fatalf("LoadTable items: %v", err)
	}

	charRepo := newVIPShopCharacterRepo(char)
	itemSvc := appitem.NewService(newPurchaseSyncItemRepo(), zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	service := NewService()
	service.SetGameDataManager(gd)
	service.SetCharacterRepository(charRepo)
	service.SetItemService(itemSvc)
	service.SetVIPShopRepository(newFakeVIPShopRepo())

	cfg, err := service.GetVIPShopConfig(ctx, 2026)
	if err != nil || len(cfg.VIPShop) == 0 {
		t.Fatalf("GetVIPShopConfig failed: err=%v len=%d", err, len(cfg.VIPShop))
	}
	firstSlotID := int(cfg.VIPShop[0]["id"].(int64))

	if _, err := service.BuyVIPShopItem(ctx, 2026, firstSlotID, 1); err == nil {
		t.Fatalf("expected error on insufficient gold")
	}

	char.Gold = 100000
	if err := charRepo.Update(ctx, char); err != nil {
		t.Fatalf("charRepo.Update failed: %v", err)
	}
	res, err := service.BuyVIPShopItem(ctx, 2026, firstSlotID, 1)
	if err != nil || res == nil || !res.Flag {
		t.Fatalf("expected purchase to succeed once gold topped up, got res=%+v err=%v", res, err)
	}
}
