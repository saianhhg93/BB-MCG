// FIX_85 Part B RED tests covering overlapping template IDs, color, star, enchant, durability, expiry, and metadata stripping across auction paths.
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

type overlapGDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *overlapGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *overlapGDRepo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	return r.tables[name], nil
}
func (r *overlapGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *overlapGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *overlapGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *overlapGDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *overlapGDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *overlapGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableEquiptTemplate, models.TableItemTemplate}, nil
}

func newOverlapGD(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(&overlapGDRepo{
		tables: map[string][]json.RawMessage{
			models.TableEquiptTemplate: {
				json.RawMessage(`{"id":2,"name":"Thanh Đồng Khôi","kind":3,"type":300,"req_level":6,"color":1,"endureMax":100,"stack_max":1}`),
			},
			models.TableItemTemplate: {
				json.RawMessage(`{"id":2,"name":"Dược Thủy Tân Thủ","kind":5,"type":501,"req_level":1,"color":1,"stack_max":99}`),
				json.RawMessage(`{"id":99,"name":"Vé Hạn Giờ","kind":5,"type":501,"req_level":1,"color":1,"stack_max":99,"t":86400}`),
			},
		},
	}, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}

func assertPreservedEquip(t *testing.T, label string, it *domainitem.Item, wantColor, wantStar, wantEnchant, wantDur, wantMaxDur int) {
	t.Helper()
	if it == nil {
		t.Fatalf("%s: item is nil", label)
	}
	if it.ItemType != domainitem.ItemTypeEquipment {
		t.Fatalf("%s: ItemType = %d, want %d", label, it.ItemType, domainitem.ItemTypeEquipment)
	}
	if it.ColorCode != wantColor {
		t.Fatalf("%s: ColorCode = %d, want %d", label, it.ColorCode, wantColor)
	}
	if it.StarLevel != wantStar {
		t.Fatalf("%s: StarLevel = %d, want %d", label, it.StarLevel, wantStar)
	}
	if it.EnchantLevel != wantEnchant {
		t.Fatalf("%s: EnchantLevel = %d, want %d", label, it.EnchantLevel, wantEnchant)
	}
	if it.Durability == nil || *it.Durability != wantDur {
		t.Fatalf("%s: Durability = %v, want %d", label, it.Durability, wantDur)
	}
	if it.MaxDurability == nil || *it.MaxDurability != wantMaxDur {
		t.Fatalf("%s: MaxDurability = %v, want %d", label, it.MaxDurability, wantMaxDur)
	}
	if it.Properties["customRoll"] != float64(77) && it.Properties["customRoll"] != 77 {
		t.Fatalf("%s: customRoll lost: %+v", label, it.Properties)
	}
	for k := range it.Properties {
		if domainitem.IsInternalTransferMetaKey(k) || k == "wants" {
			t.Fatalf("%s: metadata key %q leaked into item properties", label, k)
		}
	}
}

func TestFIX85B_AuctionPreservesEquipmentAndOverlappingID(t *testing.T) {
	ctx := context.Background()
	gd := newOverlapGD(t)
	dur := 35
	maxDur := 100

	newEnv := func() (*Service, *appmail.Service, *memAuctionRepo, *memAuctionMailRepo, *memAucItemRepo, *memAucCharRepo) {
		aucRepo := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
		mailRepo := &memAuctionMailRepo{}
		aucRepo.attachMailRepo(mailRepo)
		charRepo := newMemAucCharRepo(
			&domainchar.Character{ID: 1, Name: "Seller", Money: 10000, BagSlots: 30},
			&domainchar.Character{ID: 2, Name: "Buyer", Money: 10000, BagSlots: 30},
		)
		itemRepo := newMemAucItemRepo()
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetCharacterRepository(charRepo)
		itemSvc.SetGameDataManager(gd)
		mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
		svc := NewService(aucRepo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())
		return svc, mailSvc, aucRepo, mailRepo, itemRepo, charRepo
	}

	seedEquip := func(itemRepo *memAucItemRepo) int64 {
		d, md := dur, maxDur
		it := &domainitem.Item{
			CharacterID:   1,
			TemplateID:    2,
			ItemType:      domainitem.ItemTypeEquipment,
			SlotType:      domainitem.SlotTypeBag,
			SlotIndex:     0,
			StackCount:    1,
			ColorCode:     4,
			StarLevel:     7,
			EnchantLevel:  4,
			Durability:    &d,
			MaxDurability: &md,
			Properties:    map[string]interface{}{"customRoll": float64(77)},
		}
		_ = itemRepo.Create(ctx, it)
		return it.ID
	}

	t.Run("buyout_to_bag", func(t *testing.T) {
		svc, _, _, _, itemRepo, _ := newEnv()
		sid := seedEquip(itemRepo)
		created, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
			AuctionType: domainauction.AuctionTypeMoney,
			SlotID:      sid,
			NowMoney:    100,
			MaxMoney:    500,
			DurationHrs: 12,
		})
		if err != nil {
			t.Fatalf("CreateAuction: %v", err)
		}
		if created.Row.ItemName != "Thanh Đồng Khôi" {
			t.Fatalf("ItemName = %q, want Thanh Đồng Khôi", created.Row.ItemName)
		}
		res, err := svc.Buyout(ctx, 2, created.Row.Auction.ID)
		if err != nil {
			t.Fatalf("Buyout: %v", err)
		}
		assertPreservedEquip(t, "buyout_to_bag", res.GrantedItem, 4, 7, 4, 35, 100)
	})

	t.Run("cancel_via_mail", func(t *testing.T) {
		svc, mailSvc, _, mailRepo, itemRepo, _ := newEnv()
		sid := seedEquip(itemRepo)
		created, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
			AuctionType: domainauction.AuctionTypeMoney,
			SlotID:      sid,
			NowMoney:    100,
			MaxMoney:    500,
			DurationHrs: 12,
		})
		if err != nil {
			t.Fatalf("CreateAuction: %v", err)
		}
		if _, err := svc.CancelAuction(ctx, 1, created.Row.Auction.ID); err != nil {
			t.Fatalf("CancelAuction: %v", err)
		}
		mails, _ := mailRepo.ListByRecipient(ctx, 1)
		if len(mails) != 1 {
			t.Fatalf("expected 1 cancel mail, got %d", len(mails))
		}
		mailRepo.mu.Lock()
		mailRepo.mails[0].HasAttachments = true
		mailRepo.mu.Unlock()
		_ = mailSvc
		cleanProps, meta := domainitem.ExtractTransferMeta(mails[0].Attachments[0].Properties)
		if !meta.HasItemType || meta.ItemType != domainitem.ItemTypeEquipment {
			t.Fatalf("cancel mail lost item type meta: %+v", meta)
		}
		if !meta.HasColorCode || meta.ColorCode != 4 {
			t.Fatalf("cancel mail lost color meta: %+v", meta)
		}
		if !meta.HasStarLevel || meta.StarLevel != 7 || !meta.HasEnchantLv || meta.EnchantLevel != 4 {
			t.Fatalf("cancel mail lost star/enchant meta: %+v", meta)
		}
		if meta.Durability == nil || *meta.Durability != 35 || meta.MaxDurability == nil || *meta.MaxDurability != 100 {
			t.Fatalf("cancel mail lost durability meta: %+v", meta)
		}
		if cleanProps["customRoll"] != float64(77) {
			t.Fatalf("cancel mail lost customRoll: %+v", cleanProps)
		}
	})

	t.Run("expire_via_mail", func(t *testing.T) {
		svc, _, aucRepo, mailRepo, itemRepo, _ := newEnv()
		sid := seedEquip(itemRepo)
		created, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
			AuctionType: domainauction.AuctionTypeMoney,
			SlotID:      sid,
			NowMoney:    100,
			MaxMoney:    500,
			DurationHrs: 12,
		})
		if err != nil {
			t.Fatalf("CreateAuction: %v", err)
		}
		aucRepo.mu.Lock()
		aucRepo.auctions[created.Row.Auction.ID].ExpiresAt = time.Now().Add(-time.Minute)
		aucRepo.mu.Unlock()
		if _, err := svc.SweepExpired(ctx, 10); err != nil {
			t.Fatalf("SweepExpired: %v", err)
		}
		mails, _ := mailRepo.ListByRecipient(ctx, 1)
		if len(mails) != 1 {
			t.Fatalf("expected 1 expire mail, got %d", len(mails))
		}
		_, meta := domainitem.ExtractTransferMeta(mails[0].Attachments[0].Properties)
		if !meta.HasItemType || meta.ItemType != domainitem.ItemTypeEquipment || meta.StarLevel != 7 || meta.EnchantLevel != 4 {
			t.Fatalf("expire mail lost equipment metadata: %+v", meta)
		}
	})
}
