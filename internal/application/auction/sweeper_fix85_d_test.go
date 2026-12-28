// FIX_85 Part D tests covering cancel D6 guard, expire with/without bidder, idempotent double sweep, and settlement error isolation.
package auction

import (
	"context"
	"errors"
	"testing"
	"time"

	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type failOneSettleRepo struct {
	*memAuctionRepo
	failAuctionID int64
}

func (r *failOneSettleRepo) Settle(ctx context.Context, p domainauction.SettleParams) (*domainauction.SettleResult, error) {
	if p.AuctionID == r.failAuctionID {
		return nil, errors.New("simulated mail insert failure inside tx")
	}
	return r.memAuctionRepo.Settle(ctx, p)
}

func TestFIX85D_CancelAndSweepAllBranches(t *testing.T) {
	ctx := context.Background()
	mailRepo := &memAuctionMailRepo{}
	baseRepo := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Bidder"})
	baseRepo.attachMailRepo(mailRepo)

	aidWithBid, _ := baseRepo.Create(ctx, &domainauction.Auction{
		SellerID:       1,
		BidderID:       2,
		BidCount:       1,
		TemplateID:     2,
		StackCount:     1,
		ItemProperties: map[string]interface{}{domainitem.MetaKeyItemType: int(domainitem.ItemTypeEquipment), domainitem.MetaKeyColorCode: 4},
		StartPrice:     100,
		CurrentBid:     400,
		CurrencyType:   domainauction.AuctionTypeMoney,
		ExpiresAt:      time.Now().Add(-time.Minute),
		Status:         domainauction.StatusActive,
	})
	aidNoBid, _ := baseRepo.Create(ctx, &domainauction.Auction{
		SellerID:       1,
		TemplateID:     2,
		StackCount:     1,
		ItemProperties: map[string]interface{}{domainitem.MetaKeyItemType: int(domainitem.ItemTypeEquipment)},
		StartPrice:     100,
		CurrentBid:     100,
		CurrencyType:   domainauction.AuctionTypeMoney,
		ExpiresAt:      time.Now().Add(-time.Minute),
		Status:         domainauction.StatusActive,
	})
	aidFailMail, _ := baseRepo.Create(ctx, &domainauction.Auction{
		SellerID:     1,
		TemplateID:   2,
		StackCount:   1,
		StartPrice:   100,
		CurrentBid:   100,
		CurrencyType: domainauction.AuctionTypeMoney,
		ExpiresAt:    time.Now().Add(-time.Minute),
		Status:       domainauction.StatusActive,
	})

	repo := &failOneSettleRepo{memAuctionRepo: baseRepo, failAuctionID: aidFailMail}
	svc := NewService(repo, nil, nil, nil, nil, zap.NewNop())

	if _, err := svc.CancelAuction(ctx, 1, aidWithBid); err == nil {
		t.Fatalf("expected cancel with bids rejected (D6)")
	}

	swept, err := svc.SweepExpired(ctx, 10)
	if err != nil {
		t.Fatalf("SweepExpired: %v", err)
	}
	if swept != 2 {
		t.Fatalf("swept = %d, want 2 (1 failed item must not stop loop)", swept)
	}
	if baseRepo.auctions[aidWithBid].Status != domainauction.StatusSold {
		t.Fatalf("with-bid status = %d, want Sold", baseRepo.auctions[aidWithBid].Status)
	}
	if baseRepo.auctions[aidNoBid].Status != domainauction.StatusExpired {
		t.Fatalf("no-bid status = %d, want Expired", baseRepo.auctions[aidNoBid].Status)
	}
	if baseRepo.auctions[aidFailMail].Status != domainauction.StatusActive {
		t.Fatalf("failed-mail auction must stay Active, got %d", baseRepo.auctions[aidFailMail].Status)
	}

	bidderMails, _ := mailRepo.ListByRecipient(ctx, 2)
	if len(bidderMails) != 1 || len(bidderMails[0].Attachments) != 1 {
		t.Fatalf("expected 1 winner item mail, got %+v", bidderMails)
	}
	sellerMails, _ := mailRepo.ListByRecipient(ctx, 1)
	if len(sellerMails) != 2 {
		t.Fatalf("expected 2 seller mails (proceeds 380 + return item), got %+v", sellerMails)
	}
	var gotProceeds int64
	var gotReturn bool
	for _, m := range sellerMails {
		if m.Money == 380 {
			gotProceeds = 380
		}
		if len(m.Attachments) == 1 {
			gotReturn = true
		}
	}
	if gotProceeds != 380 || !gotReturn {
		t.Fatalf("unexpected seller mails: %+v", sellerMails)
	}

	repo.failAuctionID = -1
	baseRepo.auctions[aidFailMail].Status = domainauction.StatusActive
	swept2, _ := svc.SweepExpired(ctx, 10)
	if swept2 != 1 {
		t.Fatalf("second sweep should settle only previously failed item, got %d", swept2)
	}
	swept3, _ := svc.SweepExpired(ctx, 10)
	if swept3 != 0 {
		t.Fatalf("third sweep should deliver nothing, got %d", swept3)
	}
}
