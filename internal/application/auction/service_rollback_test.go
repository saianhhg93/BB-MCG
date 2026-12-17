// Rollback regression tests for Auction service.
package auction

import (
	"context"
	"errors"
	"testing"
	"time"

	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

type failingUpdateAuctionRepo struct {
	*memAuctionRepo
	failAfterExec bool
}

func (r *failingUpdateAuctionRepo) ExecuteLocked(ctx context.Context, auctionID int64, fn func(locked *domainauction.Auction) (int, error)) (*domainauction.Auction, error) {
	if r.failAfterExec {
		_, err := r.memAuctionRepo.ExecuteLocked(ctx, auctionID, fn)
		if err != nil {
			return nil, err
		}
		return nil, errors.New("simulated tx commit failure")
	}
	return r.memAuctionRepo.ExecuteLocked(ctx, auctionID, fn)
}

func TestBuyout_CommitFailureRestoresBuyerCurrency(t *testing.T) {
	ctx := context.Background()
	baseRepo := newMemAuctionRepo(map[int64]string{1: "seller", 2: "buyer"})
	_, err := baseRepo.Create(ctx, &domainauction.Auction{
		SellerID:     1,
		TemplateID:   1001,
		StackCount:   1,
		StartPrice:   500,
		BuyoutPrice:  500,
		CurrencyType: domainauction.AuctionTypeGold,
		ExpiresAt:    time.Now().Add(time.Hour),
		Status:       domainauction.StatusActive,
	})
	if err != nil {
		t.Fatalf("Create auction: %v", err)
	}

	repo := &failingUpdateAuctionRepo{memAuctionRepo: baseRepo, failAfterExec: true}
	charRepo := newMemAucCharRepo(&domainchar.Character{
		ID:   2,
		Name: "buyer",
		Gold: 1000,
	})
	svc := NewService(repo, charRepo, nil, nil, nil, zap.NewNop())

	if _, err := svc.Buyout(ctx, 2, 1); err == nil {
		t.Fatalf("expected Buyout error on simulated tx commit failure")
	}

	buyer, _ := charRepo.FindByID(ctx, 2)
	if buyer.Gold != 1000 {
		t.Fatalf("buyer gold = %d, want 1000 restored on commit failure", buyer.Gold)
	}
}
