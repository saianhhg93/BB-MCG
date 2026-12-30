// FIX_102 Part B tests verifying shop 117 is gated when Sào Huyệt Cương Thi is closed.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap/zaptest"
)

func TestFIX102_Shop117GatedByEventWindow(t *testing.T) {
	ctx := context.Background()
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)

	enabled := true
	rawShops, _ := json.Marshal(models.ShopTemplate{ID: 117, Name: "Shop Sự Kiện Vu Lan", Type: 1, IsEnabled: &enabled})
	rawSlots, _ := json.Marshal([]models.ShopSlotTemplate{
		{ID: 448608, Sid: 117, Type: 29, ItemID: 3902, Gold: 88, Gt: 1, IsEnabled: &enabled},
		{ID: 448695, Sid: 117, Type: 29, ItemID: 6741, Gold: 128, Gt: 1, IsEnabled: &enabled},
	})
	rawItems, _ := json.Marshal([]models.ItemTemplateTemplate{
		{ID: 3902, Name: "Giấy Chiêu Mộ Binh Đoàn Cương Thi", Type: 508, Kind: 5, StackMax: 1, T: 1440},
		{ID: 6741, Name: "Túi Quà Tết Trung Nguyên Kinh Hỷ", Type: 550, Kind: 5, StackMax: 99999, T: 43200},
	})
	if err := gd.GetCache().LoadTable(models.TableShop, []json.RawMessage{rawShops}); err != nil {
		t.Fatal(err)
	}
	var slotRows []json.RawMessage
	if err := json.Unmarshal(rawSlots, &slotRows); err != nil {
		t.Fatal(err)
	}
	if err := gd.GetCache().LoadTable(models.TableShopSlot, slotRows); err != nil {
		t.Fatal(err)
	}
	var itemRows []json.RawMessage
	if err := json.Unmarshal(rawItems, &itemRows); err != nil {
		t.Fatal(err)
	}
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, itemRows); err != nil {
		t.Fatal(err)
	}

	char := &domainchar.Character{ID: 1, Name: "Hero", Level: 120, Gold: 1000, GoldBind: 1000, BagSlotNum: 30}
	charRepo := newVIPShopCharacterRepo(char)
	itemRepo := newPurchaseSyncItemRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	open := false
	svc := NewService()
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(gd)
	svc.SetItemService(itemSvc)
	svc.AddShopGate(117, func() bool { return open })

	for _, slotID := range []int{448608, 448695} {
		if _, err := svc.BuyItem(ctx, 1, slotID, 1); !errors.Is(err, ErrShopClosed) {
			t.Fatalf("closed BuyItem(%d): got %v, want ErrShopClosed", slotID, err)
		}
		if _, err := svc.BuySystemItem(ctx, 1, slotID, 1); !errors.Is(err, ErrShopClosed) {
			t.Fatalf("closed BuySystemItem(%d): got %v, want ErrShopClosed", slotID, err)
		}
		if _, err := svc.BuySystemItemMulti(ctx, 1, []PurchaseRequest{{ShopSlotID: slotID, Amount: 1}}); !errors.Is(err, ErrShopClosed) {
			t.Fatalf("closed BuySystemItemMulti(%d): got %v, want ErrShopClosed", slotID, err)
		}
	}
	if char.Gold != 1000 || len(itemRepo.items) != 0 {
		t.Fatalf("closed shop mutated gold=%d items=%d", char.Gold, len(itemRepo.items))
	}

	open = true
	if _, err := svc.BuyItem(ctx, 1, 448608, 1); err != nil {
		t.Fatalf("open BuyItem(448608) failed: %v", err)
	}
	if _, err := svc.BuyItem(ctx, 1, 448695, 1); err != nil {
		t.Fatalf("open BuyItem(448695) failed: %v", err)
	}
	after, err := charRepo.FindByID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if after.Gold != 1000-88-128 {
		t.Fatalf("open shop gold=%d, want %d", after.Gold, 1000-88-128)
	}
}
