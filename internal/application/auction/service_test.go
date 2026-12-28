// Unit and concurrency tests for auction house search, listing, cancellation, and atomic buyout.
package auction

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

func TestCreateSearchAndCancelAuction(t *testing.T) {
	ctx := context.Background()
	aucRepo := newMemAuctionRepo(map[int64]string{1: "SellerA"})
	mailRepo := &memAuctionMailRepo{}
	aucRepo.attachMailRepo(mailRepo)
	charRepo := newMemAucCharRepo(&domainchar.Character{ID: 1, Name: "SellerA", Money: 5000, BagSlots: 30})
	itemRepo := newMemAucItemRepo()
	gd := newTestAuctionGD(t)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	_ = itemRepo.Create(ctx, &domainitem.Item{
		CharacterID: 1,
		TemplateID:  3001,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  5,
		ColorCode:   4,
		Properties:  map[string]interface{}{"tag": "rare"},
	})

	mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
	svc := NewService(aucRepo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())

	res, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
		AuctionType: domainauction.AuctionTypeMoney,
		SlotID:      1,
		NowMoney:    1000,
		MaxMoney:    2000,
		DurationHrs: 12,
		Wants:       []interface{}{"Gem"},
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}
	if res.Row.ItemName != "Dragon Flame Stone" || res.Row.ReqLevel != 40 {
		t.Fatalf("unexpected row enrichment: %+v", res.Row)
	}

	_, matched, _ := svc.Search(ctx, domainauction.SearchFilter{Kind: 5, LevelLow: 30, LevelHigh: 50, Name: "dragon"})
	if len(matched) != 1 {
		t.Fatalf("matched = %d, want 1", len(matched))
	}
	_, empty, _ := svc.Search(ctx, domainauction.SearchFilter{LevelLow: 60})
	if len(empty) != 0 {
		t.Fatalf("expected 0 results for level >= 60")
	}

	if _, err := svc.CancelAuction(ctx, 1, res.Row.Auction.ID); err != nil {
		t.Fatalf("CancelAuction failed: %v", err)
	}
	mails, _ := mailRepo.ListByRecipient(ctx, 1)
	if len(mails) != 1 || len(mails[0].Attachments) != 1 {
		t.Fatalf("expected return mail with attachment, got %+v", mails)
	}
	if _, hasWants := mails[0].Attachments[0].Properties["wants"]; hasWants {
		t.Fatalf("expected wants stripped on return")
	}
}

func TestBuyoutAndConcurrentSingleWinner(t *testing.T) {
	ctx := context.Background()
	aucRepo := newMemAuctionRepo(map[int64]string{1: "SellerA"})
	mailRepo := &memAuctionMailRepo{}
	aucRepo.attachMailRepo(mailRepo)
	charRepo := newMemAucCharRepo(
		&domainchar.Character{ID: 1, Name: "SellerA", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "BuyerB", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 3, Name: "BuyerC", Money: 5000, BagSlots: 30},
	)
	itemRepo := newMemAucItemRepo()
	gd := newTestAuctionGD(t)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	_ = itemRepo.Create(ctx, &domainitem.Item{
		CharacterID: 1,
		TemplateID:  3001,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  2,
		ColorCode:   4,
		Properties:  map[string]interface{}{"bonus": float64(15)},
	})

	mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
	svc := NewService(aucRepo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())
	created, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
		AuctionType: domainauction.AuctionTypeMoney,
		SlotID:      1,
		NowMoney:    500,
		MaxMoney:    1000,
		DurationHrs: 12,
	})
	if err != nil {
		t.Fatalf("CreateAuction: %v", err)
	}

	var wg sync.WaitGroup
	var wins atomic.Int32
	for i := 0; i < 8; i++ {
		buyerID := int64(2 + (i % 2))
		wg.Add(1)
		go func(bid int64) {
			defer wg.Done()
			res, buyErr := svc.Buyout(ctx, bid, created.Row.Auction.ID)
			if buyErr == nil && res != nil {
				wins.Add(1)
			}
		}(buyerID)
	}
	wg.Wait()

	if wins.Load() != 1 {
		t.Fatalf("concurrent buyout wins = %d, want 1", wins.Load())
	}
	sellerMails, _ := mailRepo.ListByRecipient(ctx, 1)
	if len(sellerMails) != 1 || sellerMails[0].Money != 950 {
		t.Fatalf("expected 950 net money mail (1000 - 5%% tax), got %+v", sellerMails)
	}
}
