// Unit tests for FEAT_14 shop open/close availability, time-windowed sale pricing, and currency isolation.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestEffectiveSlotPrice_WindowsAndCurrencyPriority(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	past := now.Add(-1 * time.Hour)
	future := now.Add(1 * time.Hour)
	later := now.Add(2 * time.Hour)
	sale := 60.0

	openEnded := &models.ShopSlotTemplate{
		ID: 1, Sid: 35, Gold: 100, SalePrice: &sale,
	}
	active, orig, onSale := EffectiveSlotPrice(openEnded, now)
	if !onSale || active != 60 || orig != 100 {
		t.Fatalf("openEnded got (%d, %d, %v), want (60, 100, true)", active, orig, onSale)
	}

	windowed := &models.ShopSlotTemplate{
		ID: 2, Sid: 83, PType1: 20, PNum1: 200, SalePrice: &sale, SaleStartAt: &past, SaleEndAt: &future,
	}
	active, orig, onSale = EffectiveSlotPrice(windowed, now)
	if !onSale || active != 60 || orig != 200 {
		t.Fatalf("windowed got (%d, %d, %v), want (60, 200, true)", active, orig, onSale)
	}

	notStarted := &models.ShopSlotTemplate{
		ID: 3, Sid: 35, Gold: 100, SalePrice: &sale, SaleStartAt: &future, SaleEndAt: &later,
	}
	active, orig, onSale = EffectiveSlotPrice(notStarted, now)
	if onSale || active != 100 || orig != 100 {
		t.Fatalf("future got (%d, %d, %v), want (100, 100, false)", active, orig, onSale)
	}

	expired := &models.ShopSlotTemplate{
		ID: 4, Sid: 35, Gold: 100, SalePrice: &sale, SaleEndAt: &past,
	}
	active, orig, onSale = EffectiveSlotPrice(expired, now)
	if onSale || active != 100 || orig != 100 {
		t.Fatalf("expired got (%d, %d, %v), want (100, 100, false)", active, orig, onSale)
	}
}

func TestShopClosedAndSlotSaleEnforcement(t *testing.T) {
	ctx := context.Background()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	loadTbl := func(tbl string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(tbl, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", tbl, err)
		}
	}
	loadTbl(models.TableShop,
		`{"id":35,"name":"Shop Open","type":1,"is_enabled":true}`,
		`{"id":1,"name":"Shop Closed","type":1,"is_enabled":false}`,
		`{"id":99,"name":"VIP Closed","type":1,"is_enabled":false}`,
	)
	loadTbl(models.TableShopSlot,
		`{"id":2000010,"sid":35,"item_id":298,"type":29,"gold":100,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":1,"is_enabled":true,"sale_price":25}`,
		`{"id":2000011,"sid":35,"item_id":298,"type":29,"gold":100,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":2,"st":1,"is_enabled":false}`,
		`{"id":10,"sid":1,"item_id":298,"type":29,"gold":0,"money":40,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":0,"is_enabled":true}`,
	)
	loadTbl(models.TableItemTemplate,
		`{"id":298,"name":"Scroll","type":301,"kind":2,"price":10,"gold":1,"color":0,"stack_max":99}`,
	)

	char := character.NewCharacter(uuid.New(), "buyer", 1, 0)
	char.ID = 10
	char.SelectedGoldType = 4
	char.Gold = 200
	char.ArenaPoints = 55
	char.BagSlotNum = 20
	charRepo := newVIPShopCharacterRepo(char)
	itemRepo := newPurchaseSyncItemRepo()
	itemSvc := item.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(mgr)

	svc := NewService()
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(mgr)
	svc.SetItemService(itemSvc)
	svc.SetVIPShopRepository(newFakeVIPShopRepo())

	if _, err := svc.BuyItem(ctx, 10, 10, 1); !errors.Is(err, ErrShopClosed) {
		t.Fatalf("BuyItem closed shop: want ErrShopClosed, got %v", err)
	}
	if _, err := svc.BuySystemItem(ctx, 10, 2000011, 1); !errors.Is(err, ErrShopSlotDisabled) {
		t.Fatalf("BuySystemItem disabled slot: want ErrShopSlotDisabled, got %v", err)
	}
	if _, err := svc.GetVIPShopConfig(ctx, 10); !errors.Is(err, ErrShopClosed) {
		t.Fatalf("GetVIPShopConfig closed VIP: want ErrShopClosed, got %v", err)
	}

	res, err := svc.BuySystemItem(ctx, 10, 2000010, 2)
	if err != nil {
		t.Fatalf("BuySystemItem sale failed: %v", err)
	}
	if res.Cost != 50 || res.NewMoney != 150 {
		t.Fatalf("expected discounted cost=50 remaining=150, got cost=%d remaining=%d", res.Cost, res.NewMoney)
	}
	gotChar, _ := charRepo.FindByID(ctx, 10)
	if gotChar.ArenaPoints != 55 {
		t.Fatalf("ArenaPoints mutated to %d during gold purchase", gotChar.ArenaPoints)
	}
}
