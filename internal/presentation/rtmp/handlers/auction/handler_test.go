// Unit tests for auction RTMP RPC handlers and wire formatting.
package auction

import (
	"context"
	"errors"
	"testing"
	"time"

	appauction "mcgame-server/internal/application/auction"
	domainauction "mcgame-server/internal/domain/auction"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type stubAuctionHandlerRepo struct {
	rows []*domainauction.Auction
}

func (r *stubAuctionHandlerRepo) ListActive(_ context.Context, _ int) ([]*domainauction.Auction, error) {
	return r.rows, nil
}
func (r *stubAuctionHandlerRepo) ListActiveBySeller(_ context.Context, _ int64) ([]*domainauction.Auction, error) {
	return r.rows, nil
}
func (r *stubAuctionHandlerRepo) GetActiveByID(_ context.Context, _ int64) (*domainauction.Auction, error) {
	return nil, nil
}
func (r *stubAuctionHandlerRepo) GetByID(_ context.Context, _ int64) (*domainauction.Auction, error) {
	return nil, nil
}
func (r *stubAuctionHandlerRepo) ListExpiredActiveIDs(_ context.Context, _ int) ([]int64, error) {
	return nil, nil
}
func (r *stubAuctionHandlerRepo) GetCharacterNames(_ context.Context, _ []int64) (map[int64]string, error) {
	return map[int64]string{5: "Merchant"}, nil
}
func (r *stubAuctionHandlerRepo) Create(_ context.Context, a *domainauction.Auction) (int64, error) {
	return 1, nil
}
func (r *stubAuctionHandlerRepo) ExecuteLocked(_ context.Context, _ int64, _ func(*domainauction.Auction) (int, error)) (*domainauction.Auction, error) {
	return nil, nil
}
func (r *stubAuctionHandlerRepo) PlaceBid(_ context.Context, _ domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	return &domainauction.PlaceBidResult{RejectCode: "not_found"}, nil
}
func (r *stubAuctionHandlerRepo) Settle(_ context.Context, _ domainauction.SettleParams) (*domainauction.SettleResult, error) {
	return &domainauction.SettleResult{RejectCode: "not_found"}, nil
}

func TestAuctionHandlerRPCs(t *testing.T) {
	repo := &stubAuctionHandlerRepo{
		rows: []*domainauction.Auction{{
			ID:           99,
			SellerID:     5,
			TemplateID:   1001,
			StackCount:   2,
			StartPrice:   500,
			BuyoutPrice:  1000,
			CurrencyType: domainauction.AuctionTypeMoney,
			ExpiresAt:    time.Now().Add(24 * time.Hour),
		}},
	}
	svc := appauction.NewService(repo, nil, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())

	disp := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(disp)
	conn := rtmp.NewConnection(1, nil, disp, zap.NewNop())
	for _, method := range []string{"auctionSearch", "addAuction", "addAuctionMoreByPM", "cancelAuction", "auctionExchange", "closeAuction"} {
		if _, err := disp.Dispatch(conn, method, nil); errors.Is(err, pkgerrors.ErrMethodNotFound) {
			t.Fatalf("missing auction handler %s", method)
		}
	}

	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1"}
	arg := map[string]interface{}{"kind": float64(0)}
	res, err := h.AuctionSearch(rpcCtx, []interface{}{arg})
	if err != nil {
		t.Fatalf("AuctionSearch: %v", err)
	}
	resMap := res.(map[string]interface{})
	if resMap["version"] != float64(1) {
		t.Fatalf("unexpected version: %v", resMap["version"])
	}
	list := resMap["list"].(map[string]interface{})
	if _, ok := list["99"]; !ok {
		t.Fatalf("expected auction 99 in list map, got %+v", list)
	}
	if closed, _ := h.CloseAuction(rpcCtx, nil); closed != nil {
		t.Fatalf("expected nil from closeAuction, got %v", closed)
	}
}
