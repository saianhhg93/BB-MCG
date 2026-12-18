// Regression tests for FIX_23 empty shop fixes, H5 onShopTables payload, LimitTimeShop, VIP rollback, and overflow guards.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"mcgame-server/internal/application/item"
	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix23AccRepo struct {
	acc *domainauth.Account
}

func (r *fix23AccRepo) Create(_ context.Context, _ *domainauth.Account) error { return nil }
func (r *fix23AccRepo) FindByID(_ context.Context, _ uuid.UUID) (*domainauth.Account, error) {
	return r.acc, nil
}
func (r *fix23AccRepo) FindByUsername(_ context.Context, _ string) (*domainauth.Account, error) {
	return nil, nil
}
func (r *fix23AccRepo) Update(_ context.Context, acc *domainauth.Account) error {
	r.acc = acc
	return nil
}
func (r *fix23AccRepo) ExistsByUsername(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (r *fix23AccRepo) UpdateLastLogin(_ context.Context, _ uuid.UUID) error { return nil }

type fix23FailCharUpdateRepo struct {
	*vipShopCharacterRepo
	failNext bool
}

func (r *fix23FailCharUpdateRepo) Update(ctx context.Context, char *character.Character) error {
	if r.failNext {
		r.failNext = false
		return errors.New("simulated char update failure")
	}
	return r.vipShopCharacterRepo.Update(ctx, char)
}

type fix23FailRecordVIPRepo struct {
	*fakeVIPShopRepo
}

func (r *fix23FailRecordVIPRepo) RecordPurchase(_ context.Context, _ int64, _ int64, _ int32, _ int32) (bool, error) {
	return false, errors.New("simulated record failure")
}

func mustBuildFix23GameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	mustLoad := func(tbl string, rows []string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(tbl, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", tbl, err)
		}
	}
	mustLoad(models.TableShop, []string{
		`{"id":35,"name":"Shop Quyen Truc","type":1}`,
		`{"id":36,"name":"Shop Bao Thach","type":1}`,
		`{"id":65,"name":"Shop Bao Vat","type":1}`,
		`{"id":66,"name":"Shop Nguyen Lieu","type":1}`,
		`{"id":67,"name":"Shop Pet","type":1}`,
		`{"id":81,"name":"Shop Sach Ky Nang","type":1}`,
		`{"id":88,"name":"Shop Thoi Trang","type":1}`,
		`{"id":89,"name":"Shop Phi Hanh","type":1}`,
		`{"id":99,"name":"Shop Kim Cuong","type":1}`,
		`{"id":1,"name":"Tiem Giap","type":1}`,
	})
	mustLoad(models.TableShopSlot, []string{
		`{"id":100,"sid":35,"item_id":298,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":5}`,
		`{"id":2000001,"sid":35,"item_id":298,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":1}`,
		`{"id":2000002,"sid":36,"item_id":301,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":1,"amount":-1,"quality":0,"r":1,"position":2,"st":2}`,
		`{"id":2000003,"sid":65,"item_id":302,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":99,"quality":5,"r":1,"position":3,"st":3}`,
		`{"id":2000004,"sid":66,"item_id":303,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":4,"st":4}`,
		`{"id":2000005,"sid":67,"item_id":304,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":5,"st":0}`,
		`{"id":2000006,"sid":81,"item_id":305,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":6,"st":0}`,
		`{"id":2000007,"sid":88,"item_id":306,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":7,"st":0}`,
		`{"id":2000008,"sid":89,"item_id":307,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":8,"st":0}`,
		`{"id":4283,"sid":99,"item_id":5001,"type":19,"gold":100,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":10,"r":1,"position":1,"st":0}`,
		`{"id":1,"sid":1,"item_id":298,"type":29,"gold":0,"money":40,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":0}`,
	})
	mustLoad(models.TableItemTemplate, []string{
		`{"id":298,"name":"Scroll","type":301,"kind":2,"price":10,"gold":1,"color":0,"stack_max":99}`,
		`{"id":301,"name":"Gem","type":301,"kind":2,"price":10,"gold":1,"color":0,"stack_max":99}`,
		`{"id":302,"name":"Limit","type":301,"kind":2,"price":10,"gold":1,"color":5,"stack_max":99}`,
	})
	mustLoad(models.TableEquiptTemplate, []string{
		`{"id":5001,"name":"VIP Armor","kind":2,"price":10,"gold":100,"color":10,"durable":100}`,
	})
	return mgr
}

func TestBuildShopTablesPayload_ExcludesHiddenSystemGoldSlotsOnly(t *testing.T) {
	mgr := mustBuildFix23GameData(t)
	payload := BuildShopTablesPayload(mgr)
	shops, ok := payload["shop"].([]map[string]interface{})
	if !ok || len(shops) != 10 {
		t.Fatalf("unexpected shops count: %d (%T)", len(shops), payload["shop"])
	}
	slots, ok := payload["slot"].([]map[string]interface{})
	if !ok || len(slots) != 10 {
		t.Fatalf("expected 10 visible slots (11 total minus 1 hidden id=100), got %d", len(slots))
	}
	seenIDs := make(map[int64]bool, len(slots))
	for _, sl := range slots {
		id := sl["id"].(int64)
		seenIDs[id] = true
	}
	if seenIDs[100] {
		t.Fatalf("expected hidden system gold slot id=100 (st=5) to be omitted")
	}
	for _, want := range []int64{2000001, 2000002, 2000003, 2000004, 2000005, 2000006, 2000007, 2000008, 4283, 1} {
		if !seenIDs[want] {
			t.Fatalf("missing expected slot id=%d in onShopTables payload", want)
		}
	}
}

func TestGetLimitTimeShop_ContractAndTimestamps(t *testing.T) {
	mgr := mustBuildFix23GameData(t)
	svc := NewService()
	svc.SetGameDataManager(mgr)

	res, err := svc.GetLimitTimeShop(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetLimitTimeShop: %v", err)
	}
	raw, ok := res["1"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected key \"1\" map in GetLimitTimeShop result, got %#v", res)
	}
	if raw["tid"] != 29 {
		t.Fatalf("tid = %#v, want table type 29 (not itemId 302)", raw["tid"])
	}
	startTime, _ := raw["startTime"].(float64)
	endTime, _ := raw["endTime"].(float64)
	if startTime <= 0 || endTime <= startTime || endTime > 1e11 {
		t.Fatalf("expected unix seconds timestamps, got start=%v end=%v", startTime, endTime)
	}
}

func TestBuySystemItemMulti_EnforcesGoldOnlyGt1AndEquipmentType(t *testing.T) {
	ctx := context.Background()
	mgr := mustBuildFix23GameData(t)
	char := character.NewCharacter(uuid.New(), "buyer", 1, 0)
	char.ID = 10
	char.SelectedGoldType = 3
	char.GoldBind = 100
	char.Gold = 0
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

	if _, err := svc.BuySystemItemMulti(ctx, 10, []PurchaseRequest{{ShopSlotID: 2000001, Amount: 1}}); err == nil {
		t.Fatalf("expected Gt=1 item to reject GoldBind-only buyer")
	}

	char.Gold = 500
	_ = charRepo.Update(ctx, char)
	if _, err := svc.BuySystemItemMulti(ctx, 10, []PurchaseRequest{{ShopSlotID: 4283, Amount: 1}}); err != nil {
		t.Fatalf("BuySystemItemMulti equip failed: %v", err)
	}
	gotChar, _ := charRepo.FindByID(ctx, 10)
	if gotChar.Gold != 400 || gotChar.GoldBind != 100 {
		t.Fatalf("expected Gold=400 GoldBind=100, got Gold=%d GoldBind=%d", gotChar.Gold, gotChar.GoldBind)
	}
	allItems, _ := itemRepo.FindByCharacterID(ctx, 10)
	if len(allItems) != 1 || allItems[0].ItemType != domainitem.ItemTypeEquipment {
		t.Fatalf("expected non-weapon VIP armor to use ItemTypeEquipment, got %+v", allItems)
	}
}

func TestExchangeAwardToGoldBind_OverflowAndRollback(t *testing.T) {
	ctx := context.Background()
	accID := uuid.New()
	char := character.NewCharacter(accID, "exchanger", 1, 0)
	char.ID = 10
	charRepo := &fix23FailCharUpdateRepo{vipShopCharacterRepo: newVIPShopCharacterRepo(char), failNext: true}
	accRepo := &fix23AccRepo{acc: &domainauth.Account{ID: accID, Gold: 500}}

	svc := NewService()
	svc.SetCharacterRepository(charRepo)

	if _, err := svc.ExchangeAwardToGoldBind(ctx, accRepo, accID, 10, 1<<60); err == nil {
		t.Fatalf("expected overflow rejection")
	}
	if accRepo.acc.Gold != 500 {
		t.Fatalf("account Gold modified on overflow check")
	}

	if _, err := svc.ExchangeAwardToGoldBind(ctx, accRepo, accID, 10, 5); err == nil {
		t.Fatalf("expected char update failure to propagate")
	}
	if accRepo.acc.Gold != 500 {
		t.Fatalf("expected account Gold rolled back to 500, got %d", accRepo.acc.Gold)
	}
}

func TestBuyVIPShopItem_RollbackOnRecordFailure(t *testing.T) {
	ctx := context.Background()
	mgr := mustBuildFix23GameData(t)
	char := newActiveVIPShopCharacter(10, "vip")
	char.Gold = 500
	char.BagSlotNum = 20
	charRepo := newVIPShopCharacterRepo(char)
	itemRepo := newPurchaseSyncItemRepo()
	itemSvc := item.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(mgr)
	vipRepo := &fix23FailRecordVIPRepo{fakeVIPShopRepo: newFakeVIPShopRepo()}

	svc := NewService()
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(mgr)
	svc.SetItemService(itemSvc)
	svc.SetVIPShopRepository(vipRepo)

	if _, err := svc.BuyVIPShopItem(ctx, 10, 4283, 1); err == nil {
		t.Fatalf("expected BuyVIPShopItem to fail on RecordPurchase error")
	}
	gotChar, _ := charRepo.FindByID(ctx, 10)
	if gotChar.Gold != 500 {
		t.Fatalf("expected VIP Gold rolled back to 500, got %d", gotChar.Gold)
	}
	allItems, _ := itemRepo.FindByCharacterID(ctx, 10)
	if len(allItems) != 0 {
		t.Fatalf("expected VIP added item rolled back, remaining=%d", len(allItems))
	}
}
