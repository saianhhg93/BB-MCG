// FIX_85 Part C handler tests for auctionBid, auctionBidMax, malformed args, and auctionExchange refusal.
package auction

import (
	"context"
	"math"
	"testing"
	"time"

	appauction "mcgame-server/internal/application/auction"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type stubBidHandlerRepo struct {
	stubFix85ARepo
}

func (r *stubBidHandlerRepo) PlaceBid(_ context.Context, p domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	for _, a := range r.rows {
		if a.ID == p.AuctionID {
			a.CurrentBid = p.BidAmount
			a.BidderID = p.BidderID
			a.BidCount++
			return &domainauction.PlaceBidResult{
				OK:            true,
				NewCurrentBid: a.CurrentBid,
				NewBidderID:   a.BidderID,
				NewBidCount:   a.BidCount,
			}, nil
		}
	}
	return &domainauction.PlaceBidResult{RejectCode: "not_found"}, nil
}

func (r *stubBidHandlerRepo) Settle(_ context.Context, p domainauction.SettleParams) (*domainauction.SettleResult, error) {
	for _, a := range r.rows {
		if a.ID == p.AuctionID && p.Mode == "buyout" {
			a.Status = domainauction.StatusSold
			return &domainauction.SettleResult{
				OK:         true,
				NewStatus:  domainauction.StatusSold,
				FinalPrice: a.BuyoutPrice,
				WinnerID:   p.ActorID,
				SellerID:   a.SellerID,
			}, nil
		}
	}
	return &domainauction.SettleResult{RejectCode: "not_found"}, nil
}

func TestFIX85C_BidAndExchangeHandlerContracts(t *testing.T) {
	repo := &stubBidHandlerRepo{
		stubFix85ARepo: stubFix85ARepo{
			rows: []*domainauction.Auction{{
				ID:           10,
				SellerID:     1,
				TemplateID:   2,
				StackCount:   1,
				StartPrice:   100,
				CurrentBid:   100,
				BuyoutPrice:  500,
				CurrencyType: domainauction.AuctionTypeMoney,
				ExpiresAt:    time.Now().Add(time.Hour),
				Status:       domainauction.StatusActive,
			}},
			names: map[int64]string{1: "Seller", 2: "Buyer"},
		},
	}
	charRepo := &stubFix85CharRepo{chars: map[int64]*domainchar.Character{
		2: {ID: 2, Name: "Buyer", Money: 5000, BagSlots: 30},
	}}
	svc := appauction.NewService(repo, charRepo, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	var calls []recordedCall
	h.callbackFn = func(_ *rtmp.Connection, method string, args ...interface{}) error {
		calls = append(calls, recordedCall{method: method, args: args})
		return nil
	}

	disp := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(disp)
	conn := rtmp.NewConnection(1, nil, disp, zap.NewNop())
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "2", Connection: conn}

	exRes, err := h.AuctionExchange(rpcCtx, []interface{}{float64(10)})
	if err != nil {
		t.Fatalf("AuctionExchange: %v", err)
	}
	exMap := exRes.(map[string]interface{})
	if exMap["flag"] != false || exMap["code"] != "not_exchange" {
		t.Fatalf("unexpected auctionExchange response: %+v", exMap)
	}
	if charRepo.chars[2].Money != 5000 {
		t.Fatalf("auctionExchange must not deduct money: %d", charRepo.chars[2].Money)
	}

	for _, bad := range []interface{}{math.NaN(), math.Inf(1), math.Inf(-1), 10.5, float64(-5), float64(0), 1e20} {
		res, err := h.AuctionBid(rpcCtx, []interface{}{float64(10), bad})
		if err != nil {
			t.Fatalf("AuctionBid malformed %v returned error: %v", bad, err)
		}
		m, ok := res.(map[string]interface{})
		if !ok || m["flag"] != false || m["info"] == "" {
			t.Fatalf("AuctionBid malformed %v unexpected payload: %+v", bad, res)
		}
	}

	bidRes, err := h.AuctionBid(rpcCtx, []interface{}{float64(10), float64(200)})
	if err != nil {
		t.Fatalf("AuctionBid: %v", err)
	}
	bidMap := bidRes.(map[string]interface{})
	if bidMap["flag"] != true || bidMap["auctionData"] == nil || bidMap["info"] == "" {
		t.Fatalf("unexpected AuctionBid success payload: %+v", bidMap)
	}
	aucData := bidMap["auctionData"].(map[string]interface{})
	if aucData["nowMoney"] != float64(200) || aucData["pn"] != "Buyer" {
		t.Fatalf("unexpected auctionData: %+v", aucData)
	}

	calls = nil
	buyRes, err := h.AuctionBidMax(rpcCtx, []interface{}{float64(10)})
	if err != nil {
		t.Fatalf("AuctionBidMax: %v", err)
	}
	buyMap := buyRes.(map[string]interface{})
	if buyMap["flag"] != true || buyMap["auctionId"] != float64(10) || buyMap["info"] == "" {
		t.Fatalf("unexpected AuctionBidMax success payload: %+v", buyMap)
	}
	foundUPP := false
	for _, c := range calls {
		if c.method == "onUPP" {
			foundUPP = true
		}
	}
	if !foundUPP {
		t.Fatalf("expected onUPP callback on AuctionBidMax success")
	}
}
