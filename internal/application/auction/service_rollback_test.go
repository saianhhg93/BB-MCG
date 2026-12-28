// Rollback regression tests verifying auction buyout delta refunds preserve concurrent character updates.
package auction

import (
	"context"
	"testing"
	"time"

	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
)

type failingSettleAuctionRepo struct {
	*memAuctionRepo
	beforeFail func()
}

func (r *failingSettleAuctionRepo) Settle(_ context.Context, _ domainauction.SettleParams) (*domainauction.SettleResult, error) {
	if r.beforeFail != nil {
		r.beforeFail()
	}
	return nil, &pgconn.PgError{Code: "40001", Message: "simulated tx commit failure"}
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

	charRepo := newMemAucCharRepo(&domainchar.Character{
		ID:    2,
		Name:  "buyer",
		Gold:  1000,
		Honor: 15,
	})
	repo := &failingSettleAuctionRepo{
		memAuctionRepo: baseRepo,
		beforeFail: func() {
			c, _ := charRepo.FindByID(ctx, 2)
			c.Honor += 25
			_ = charRepo.Update(ctx, c)
		},
	}
	svc := NewService(repo, charRepo, nil, nil, nil, zap.NewNop())

	if _, err := svc.Buyout(ctx, 2, 1); err == nil {
		t.Fatalf("expected Buyout error on simulated tx commit failure")
	}

	buyer, _ := charRepo.FindByID(ctx, 2)
	if buyer.Gold != 1000 {
		t.Fatalf("buyer gold = %d, want 1000 restored on commit failure", buyer.Gold)
	}
	if buyer.Honor != 40 {
		t.Fatalf("buyer honor = %d, want 40 preserved (no snapshot overwrite)", buyer.Honor)
	}
}
