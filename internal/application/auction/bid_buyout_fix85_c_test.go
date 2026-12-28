// FIX_85 Part C tests for PlaceBid, Buyout (D1-D5, D8-D10), delta refunds, and uncertain commit handling.
package auction

import (
	"context"
	"math"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
)

func TestFIX85C_ListingFeeAndExchangeReject(t *testing.T) {
	wantMoneyFee := int64(math.Round((1000.0+2000.0)/2.0*0.1/100.0 + 12.0*5.0))
	if got := computeListingFee(domainauction.AuctionTypeMoney, 1000, 2000, 12); got != wantMoneyFee {
		t.Fatalf("money fee = %d, want %d", got, wantMoneyFee)
	}
	wantGoldFee := int64(math.Round((100.0+500.0)/2.0*0.2/100.0 + 24.0*5.0))
	if got := computeListingFee(domainauction.AuctionTypeGold, 100, 500, 24); got != wantGoldFee {
		t.Fatalf("gold fee = %d, want %d", got, wantGoldFee)
	}

	ctx := context.Background()
	aucRepo := newMemAuctionRepo(map[int64]string{1: "Seller"})
	charRepo := newMemAucCharRepo(&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30})
	itemRepo := newMemAucItemRepo()
	it := &domainitem.Item{CharacterID: 1, TemplateID: 3001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	_ = itemRepo.Create(ctx, it)
	gd := newTestAuctionGD(t)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	svc := NewService(aucRepo, charRepo, itemSvc, nil, gd, zap.NewNop())

	if _, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
		AuctionType: domainauction.AuctionTypeExchange,
		SlotID:      it.ID,
		DurationHrs: 12,
	}); err == nil {
		t.Fatalf("expected exchange listing rejected (D10)")
	}
	seller, _ := charRepo.FindByID(ctx, 1)
	if seller.Money != 5000 {
		t.Fatalf("seller money changed after rejected exchange listing: %d", seller.Money)
	}
	if _, err := itemRepo.FindByID(ctx, it.ID); err != nil {
		t.Fatalf("item should remain in seller bag after rejected exchange listing: %v", err)
	}

	if _, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
		AuctionType: domainauction.AuctionTypeGold,
		SlotID:      it.ID,
		NowGold:     math.MaxInt32 + 1,
		DurationHrs: 12,
	}); err == nil {
		t.Fatalf("expected gold > MaxInt32 rejected at listing")
	}
}

func TestFIX85C_BidOutbidSelfRaiseAndNoBuyout(t *testing.T) {
	ctx := context.Background()
	aucRepo := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "A", 3: "B"})
	mailRepo := &memAuctionMailRepo{}
	charRepo := newMemAucCharRepo(
		&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "A", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 3, Name: "B", Money: 5000, BagSlots: 30},
	)
	itemRepo := newMemAucItemRepo()
	it := &domainitem.Item{CharacterID: 1, TemplateID: 3001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	_ = itemRepo.Create(ctx, it)
	gd := newTestAuctionGD(t)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
	svc := NewService(aucRepo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())
	aucRepo.attachMailRepo(mailRepo)

	created, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
		AuctionType: domainauction.AuctionTypeMoney,
		SlotID:      it.ID,
		NowMoney:    100,
		MaxMoney:    0,
		DurationHrs: 12,
	})
	if err != nil {
		t.Fatalf("CreateAuction: %v", err)
	}
	aid := created.Row.Auction.ID

	if _, err := svc.PlaceBid(ctx, 2, aid, 105); err == nil {
		t.Fatalf("expected bid < current + 10 rejected (D2)")
	}
	resA1, err := svc.PlaceBid(ctx, 2, aid, 200)
	if err != nil {
		t.Fatalf("A first bid: %v", err)
	}
	if resA1.Bidder.Money != 4800 {
		t.Fatalf("A money = %d, want 4800", resA1.Bidder.Money)
	}

	resA2, err := svc.PlaceBid(ctx, 2, aid, 900)
	if err != nil {
		t.Fatalf("A self raise: %v", err)
	}
	if resA2.Bidder.Money != 4100 {
		t.Fatalf("A money after self raise = %d, want 4100 (delta 700)", resA2.Bidder.Money)
	}
	if aMails, _ := mailRepo.ListByRecipient(ctx, 2); len(aMails) != 0 {
		t.Fatalf("A should not receive refund mail on self raise, got %+v", aMails)
	}

	if _, err := svc.Buyout(ctx, 3, aid); err == nil {
		t.Fatalf("expected buyout without buyout price rejected (D4)")
	}

	resB, err := svc.PlaceBid(ctx, 3, aid, 950)
	if err != nil {
		t.Fatalf("B outbid: %v", err)
	}
	if resB.Bidder.Money != 4050 {
		t.Fatalf("B money = %d, want 4050", resB.Bidder.Money)
	}
	aMails, _ := mailRepo.ListByRecipient(ctx, 2)
	if len(aMails) != 1 || aMails[0].Money != 900 {
		t.Fatalf("A refund mail = %+v, want 1 mail with 900 money", aMails)
	}
}

type failingPlaceBidRepo struct {
	*memAuctionRepo
	beforeFail func()
}

func (r *failingPlaceBidRepo) PlaceBid(_ context.Context, _ domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	if r.beforeFail != nil {
		r.beforeFail()
	}
	return nil, &pgconn.PgError{Code: "40001", Message: "simulated serialization failure"}
}

func TestFIX85C_DeltaRefundPreservesConcurrentCharacterChanges(t *testing.T) {
	ctx := context.Background()
	base := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
	aid, _ := base.Create(ctx, &domainauction.Auction{
		SellerID:     1,
		TemplateID:   3001,
		StackCount:   1,
		StartPrice:   100,
		CurrentBid:   100,
		BuyoutPrice:  1000,
		CurrencyType: domainauction.AuctionTypeMoney,
		ExpiresAt:    time.Now().Add(time.Hour),
		Status:       domainauction.StatusActive,
	})
	charRepo := newMemAucCharRepo(&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000, Honor: 10})
	repo := &failingPlaceBidRepo{
		memAuctionRepo: base,
		beforeFail: func() {
			c, _ := charRepo.FindByID(ctx, 2)
			c.Honor += 50
			_ = charRepo.Update(ctx, c)
		},
	}
	svc := NewService(repo, charRepo, nil, nil, nil, zap.NewNop())
	if _, err := svc.PlaceBid(ctx, 2, aid, 200); err == nil {
		t.Fatalf("expected PlaceBid failure")
	}
	buyer, _ := charRepo.FindByID(ctx, 2)
	if buyer.Money != 5000 {
		t.Fatalf("buyer money = %d, want 5000 refunded", buyer.Money)
	}
	if buyer.Honor != 60 {
		t.Fatalf("concurrent Honor update clobbered: got %d, want 60", buyer.Honor)
	}
}
