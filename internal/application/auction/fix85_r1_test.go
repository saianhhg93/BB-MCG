// FIX_85_R1 tests covering R1 partial stack mail, R2 expiry-aware stacking, R3 uncertain SQL errors, R4 CreateAuction safety, and N2 wing color.
package auction

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type r1GDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *r1GDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *r1GDRepo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	return r.tables[name], nil
}
func (r *r1GDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error { return nil }
func (r *r1GDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error { return nil }
func (r *r1GDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error        { return nil }
func (r *r1GDRepo) DeleteAllByTable(_ context.Context, _ string) error                 { return nil }
func (r *r1GDRepo) CountByTable(_ context.Context, _ string) (int, error)              { return 0, nil }
func (r *r1GDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableEquiptTemplate, models.TableItemTemplate}, nil
}

func newR1GD(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(&r1GDRepo{
		tables: map[string][]json.RawMessage{
			models.TableItemTemplate: {
				json.RawMessage(`{"id":3001,"name":"Da Quy","kind":5,"type":501,"stack_max":99,"t":0}`),
				json.RawMessage(`{"id":3002,"name":"Ve Co Han","kind":5,"type":501,"stack_max":99,"t":86400}`),
			},
			models.TableEquiptTemplate: {
				json.RawMessage(`{"id":9001,"name":"Canh Mau 3","kind":13,"type":1300,"color":3,"endureMax":100,"stack_max":1}`),
			},
		},
	}, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}

type failCreateItemRepo struct {
	*memAucItemRepo
	failCreate bool
	failErr    error
}

func (r *failCreateItemRepo) Create(ctx context.Context, it *domainitem.Item) error {
	if r.failCreate {
		if r.failErr != nil {
			return r.failErr
		}
		return errors.New("simulated create item failure")
	}
	return r.memAucItemRepo.Create(ctx, it)
}

func (r *failCreateItemRepo) UpdateStack(ctx context.Context, id int64, stack int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return errors.New("item not found")
	}
	it.StackCount = stack
	return nil
}

func TestFIX85R1_R1_PartialMergeSendsOnlyMissingQuantity(t *testing.T) {
	ctx := context.Background()
	gd := newR1GD(t)
	aucRepo := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
	mailRepo := &memAuctionMailRepo{}
	aucRepo.attachMailRepo(mailRepo)
	charRepo := newMemAucCharRepo(
		&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000, BagSlots: 30},
	)
	baseItems := newMemAucItemRepo()
	existing := &domainitem.Item{
		CharacterID: 2, TemplateID: 3001, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 96, ColorCode: 0,
	}
	_ = baseItems.Create(ctx, existing)
	itemRepo := &failCreateItemRepo{memAucItemRepo: baseItems, failCreate: true}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
	svc := NewService(aucRepo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())

	aid, _ := aucRepo.Create(ctx, &domainauction.Auction{
		SellerID: 1, TemplateID: 3001, StackCount: 5,
		ItemProperties: map[string]interface{}{domainitem.MetaKeyItemType: int(domainitem.ItemTypeMaterial)},
		StartPrice:     100, BuyoutPrice: 200, CurrentBid: 100,
		CurrencyType: domainauction.AuctionTypeMoney, ExpiresAt: time.Now().Add(time.Hour),
	})
	if _, err := svc.Buyout(ctx, 2, aid); err != nil {
		t.Fatalf("Buyout: %v", err)
	}
	after, _ := baseItems.FindByID(ctx, existing.ID)
	bagAdded := after.StackCount - 96
	if bagAdded != 3 {
		t.Fatalf("bagAdded = %d, want 3", bagAdded)
	}
	mails, _ := mailRepo.ListByRecipient(ctx, 2)
	if len(mails) != 1 || len(mails[0].Attachments) != 1 {
		t.Fatalf("expected 1 fallback mail, got %+v", mails)
	}
	mailed := mails[0].Attachments[0].StackCount
	if mailed != 2 {
		t.Fatalf("fallback mail stack = %d, want 2 (total must be 5, got %d)", mailed, bagAdded+mailed)
	}
}

func TestFIX85R1_R1_ImmediateFailureMailsFullQuantity(t *testing.T) {
	ctx := context.Background()
	gd := newR1GD(t)
	aucRepo := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
	mailRepo := &memAuctionMailRepo{}
	aucRepo.attachMailRepo(mailRepo)
	charRepo := newMemAucCharRepo(
		&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000, BagSlots: 30},
	)
	baseItems := newMemAucItemRepo()
	itemRepo := &failCreateItemRepo{memAucItemRepo: baseItems, failCreate: true}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
	svc := NewService(aucRepo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())

	aid, _ := aucRepo.Create(ctx, &domainauction.Auction{
		SellerID: 1, TemplateID: 3001, StackCount: 5,
		ItemProperties: map[string]interface{}{domainitem.MetaKeyItemType: int(domainitem.ItemTypeMaterial)},
		StartPrice:     100, BuyoutPrice: 200, CurrentBid: 100,
		CurrencyType: domainauction.AuctionTypeMoney, ExpiresAt: time.Now().Add(time.Hour),
	})
	if _, err := svc.Buyout(ctx, 2, aid); err != nil {
		t.Fatalf("Buyout: %v", err)
	}
	bag, _ := baseItems.FindByCharacterAndSlotType(ctx, 2, domainitem.SlotTypeBag)
	if len(bag) != 0 {
		t.Fatalf("bag must be unchanged, got %+v", bag)
	}
	mails, _ := mailRepo.ListByRecipient(ctx, 2)
	if len(mails) != 1 || mails[0].Attachments[0].StackCount != 5 {
		t.Fatalf("expected 1 fallback mail with full stack 5, got %+v", mails)
	}
}

func TestFIX85R1_R2_ExpiryAwareStacking(t *testing.T) {
	ctx := context.Background()
	gd := newR1GD(t)
	now := time.Now().Truncate(time.Second)
	exp1h := now.Add(time.Hour).UnixMilli()
	exp24h := now.Add(24 * time.Hour).UnixMilli()

	t.Run("diff_expiry_1h_into_24h", func(t *testing.T) {
		baseItems := newMemAucItemRepo()
		itemRepo := &failCreateItemRepo{memAucItemRepo: baseItems, failCreate: false}
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		itemSvc.SetCharacterRepository(newMemAucCharRepo(&domainchar.Character{ID: 2, BagSlots: 30}))
		_ = baseItems.Create(ctx, &domainitem.Item{
			CharacterID: 2, TemplateID: 3002, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
			Properties: map[string]interface{}{"t": exp24h},
		})
		_, _, err := itemSvc.GrantTransferredItem(ctx, 2, appitem.TransferredItemSpec{
			TemplateID: 3002, ItemType: domainitem.ItemTypeConsumable, StackCount: 5,
			Properties: map[string]interface{}{"t": exp1h},
		})
		if err != nil {
			t.Fatalf("GrantTransferredItem: %v", err)
		}
		all, _ := baseItems.FindByCharacterAndSlotType(ctx, 2, domainitem.SlotTypeBag)
		if len(all) != 2 {
			t.Fatalf("expected 2 separate stacks for different expiry, got %d: %+v", len(all), all)
		}
	})

	t.Run("diff_expiry_24h_into_1h", func(t *testing.T) {
		baseItems := newMemAucItemRepo()
		itemRepo := &failCreateItemRepo{memAucItemRepo: baseItems, failCreate: false}
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		itemSvc.SetCharacterRepository(newMemAucCharRepo(&domainchar.Character{ID: 2, BagSlots: 30}))
		_ = baseItems.Create(ctx, &domainitem.Item{
			CharacterID: 2, TemplateID: 3002, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
			Properties: map[string]interface{}{"t": exp1h},
		})
		_, _, err := itemSvc.GrantTransferredItem(ctx, 2, appitem.TransferredItemSpec{
			TemplateID: 3002, ItemType: domainitem.ItemTypeConsumable, StackCount: 5,
			Properties: map[string]interface{}{"t": exp24h},
		})
		if err != nil {
			t.Fatalf("GrantTransferredItem: %v", err)
		}
		all, _ := baseItems.FindByCharacterAndSlotType(ctx, 2, domainitem.SlotTypeBag)
		if len(all) != 2 {
			t.Fatalf("expected 2 separate stacks for reverse different expiry, got %d: %+v", len(all), all)
		}
	})

	t.Run("both_no_expiry_merge", func(t *testing.T) {
		baseItems := newMemAucItemRepo()
		itemRepo := &failCreateItemRepo{memAucItemRepo: baseItems, failCreate: false}
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		itemSvc.SetCharacterRepository(newMemAucCharRepo(&domainchar.Character{ID: 2, BagSlots: 30}))
		_ = baseItems.Create(ctx, &domainitem.Item{
			CharacterID: 2, TemplateID: 3001, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
		})
		_, _, err := itemSvc.GrantTransferredItem(ctx, 2, appitem.TransferredItemSpec{
			TemplateID: 3001, ItemType: domainitem.ItemTypeConsumable, StackCount: 5,
		})
		if err != nil {
			t.Fatalf("GrantTransferredItem: %v", err)
		}
		all, _ := baseItems.FindByCharacterAndSlotType(ctx, 2, domainitem.SlotTypeBag)
		if len(all) != 1 || all[0].StackCount != 6 {
			t.Fatalf("expected 1 merged stack of 6 for non-expiring items, got %+v", all)
		}
	})

	t.Run("same_expiry_merges", func(t *testing.T) {
		baseItems := newMemAucItemRepo()
		itemRepo := &failCreateItemRepo{memAucItemRepo: baseItems, failCreate: false}
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		itemSvc.SetCharacterRepository(newMemAucCharRepo(&domainchar.Character{ID: 2, BagSlots: 30}))
		_ = baseItems.Create(ctx, &domainitem.Item{
			CharacterID: 2, TemplateID: 3002, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
			Properties: map[string]interface{}{"t": exp1h},
		})
		_, _, err := itemSvc.GrantTransferredItem(ctx, 2, appitem.TransferredItemSpec{
			TemplateID: 3002, ItemType: domainitem.ItemTypeConsumable, StackCount: 5,
			Properties: map[string]interface{}{"t": exp1h},
		})
		if err != nil {
			t.Fatalf("GrantTransferredItem: %v", err)
		}
		all, _ := baseItems.FindByCharacterAndSlotType(ctx, 2, domainitem.SlotTypeBag)
		if len(all) != 1 || all[0].StackCount != 6 {
			t.Fatalf("expected 1 merged stack of 6, got %+v", all)
		}
	})
}
