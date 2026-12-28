// FIX_85_R1 tests covering R3 uncertain SQL errors, R4 CreateAuction safety, and N2 wing color.
package auction

import (
	"context"
	"errors"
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

type uncertainBidSettleRepo struct {
	*memAuctionRepo
	placeErr   error
	settleErr  error
	createErr  error
	createID   int64
	getErr     error
	listErr    error
	listCalled int
	cancelHit  bool
}

func (r *uncertainBidSettleRepo) PlaceBid(ctx context.Context, p domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	if r.placeErr != nil {
		return nil, r.placeErr
	}
	return r.memAuctionRepo.PlaceBid(ctx, p)
}

func (r *uncertainBidSettleRepo) Settle(ctx context.Context, p domainauction.SettleParams) (*domainauction.SettleResult, error) {
	if p.Mode == "cancel" {
		r.cancelHit = true
	}
	if r.settleErr != nil {
		return nil, r.settleErr
	}
	return r.memAuctionRepo.Settle(ctx, p)
}

func (r *uncertainBidSettleRepo) Create(ctx context.Context, a *domainauction.Auction) (int64, error) {
	if r.createID > 0 {
		a.ID = r.createID
		cp := *a
		r.mu.Lock()
		r.auctions[a.ID] = &cp
		r.mu.Unlock()
		return a.ID, nil
	}
	if r.createErr != nil {
		return 0, r.createErr
	}
	return r.memAuctionRepo.Create(ctx, a)
}

func (r *uncertainBidSettleRepo) GetByID(ctx context.Context, id int64) (*domainauction.Auction, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.memAuctionRepo.GetByID(ctx, id)
}

func (r *uncertainBidSettleRepo) ListActiveBySeller(ctx context.Context, sellerID int64) ([]*domainauction.Auction, error) {
	r.listCalled++
	if r.listCalled > 1 && r.listErr != nil {
		return nil, r.listErr
	}
	return r.memAuctionRepo.ListActiveBySeller(ctx, sellerID)
}

func TestFIX85R1_R3_UncertainErrorsDoNotRefundBlindly(t *testing.T) {
	ctx := context.Background()
	netErr := errors.New("connection reset by peer")

	t.Run("place_bid_uncertain_recheck_fails_no_refund", func(t *testing.T) {
		base := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
		aid, _ := base.Create(ctx, &domainauction.Auction{
			SellerID: 1, TemplateID: 3001, StackCount: 1,
			StartPrice: 100, BuyoutPrice: 1000, CurrentBid: 100,
			CurrencyType: domainauction.AuctionTypeMoney, ExpiresAt: time.Now().Add(time.Hour),
		})
		charRepo := newMemAucCharRepo(&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000})
		repo := &uncertainBidSettleRepo{memAuctionRepo: base, placeErr: netErr, getErr: netErr}
		svc := NewService(repo, charRepo, nil, nil, nil, zap.NewNop())
		if _, err := svc.PlaceBid(ctx, 2, aid, 200); err == nil {
			t.Fatalf("expected error")
		}
		buyer, _ := charRepo.FindByID(ctx, 2)
		if buyer.Money != 4800 {
			t.Fatalf("R3 violated: refunded money despite unknown commit state: money=%d, want 4800", buyer.Money)
		}
	})

	t.Run("place_bid_pgerror_refunds_immediately", func(t *testing.T) {
		base := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
		aid, _ := base.Create(ctx, &domainauction.Auction{
			SellerID: 1, TemplateID: 3001, StackCount: 1,
			StartPrice: 100, BuyoutPrice: 1000, CurrentBid: 100,
			CurrencyType: domainauction.AuctionTypeMoney, ExpiresAt: time.Now().Add(time.Hour),
		})
		charRepo := newMemAucCharRepo(&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000})
		repo := &uncertainBidSettleRepo{memAuctionRepo: base, placeErr: &pgconn.PgError{Code: "40001"}, getErr: netErr}
		svc := NewService(repo, charRepo, nil, nil, nil, zap.NewNop())
		if _, err := svc.PlaceBid(ctx, 2, aid, 200); err == nil {
			t.Fatalf("expected error")
		}
		buyer, _ := charRepo.FindByID(ctx, 2)
		if buyer.Money != 5000 {
			t.Fatalf("definite PgError must refund immediately: money=%d, want 5000", buyer.Money)
		}
	})

	t.Run("buyout_uncertain_recheck_fails_no_refund", func(t *testing.T) {
		base := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
		aid, _ := base.Create(ctx, &domainauction.Auction{
			SellerID: 1, TemplateID: 3001, StackCount: 1,
			StartPrice: 100, BuyoutPrice: 500, CurrentBid: 100,
			CurrencyType: domainauction.AuctionTypeMoney, ExpiresAt: time.Now().Add(time.Hour),
		})
		charRepo := newMemAucCharRepo(&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000})
		repo := &uncertainBidSettleRepo{memAuctionRepo: base, settleErr: netErr, getErr: netErr}
		svc := NewService(repo, charRepo, nil, nil, nil, zap.NewNop())
		if _, err := svc.Buyout(ctx, 2, aid); err == nil {
			t.Fatalf("expected error")
		}
		buyer, _ := charRepo.FindByID(ctx, 2)
		if buyer.Money != 4500 {
			t.Fatalf("R3 violated on buyout: refunded money despite unknown commit state: money=%d, want 4500", buyer.Money)
		}
	})
}

func TestFIX85R1_R4_CreateAuctionOverflowAndUncertain(t *testing.T) {
	ctx := context.Background()
	gd := newR1GD(t)

	t.Run("synth_overflow_cancels_instead_of_bag_restore", func(t *testing.T) {
		base := newMemAuctionRepo(map[int64]string{1: "Seller"})
		mailRepo := &memAuctionMailRepo{}
		base.attachMailRepo(mailRepo)
		repo := &uncertainBidSettleRepo{memAuctionRepo: base, createID: domainauction.MaxAuctionIDForSynth + 1}
		charRepo := newMemAucCharRepo(&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30})
		itemRepo := newMemAucItemRepo()
		it := &domainitem.Item{CharacterID: 1, TemplateID: 3001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
		_ = itemRepo.Create(ctx, it)
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetCharacterRepository(charRepo)
		itemSvc.SetGameDataManager(gd)
		mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
		svc := NewService(repo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())
		_, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
			AuctionType: domainauction.AuctionTypeMoney, SlotID: it.ID, NowMoney: 100, MaxMoney: 500, DurationHrs: 12,
		})
		if err == nil {
			t.Fatalf("expected overflow error")
		}
		if !repo.cancelHit {
			t.Fatalf("expected Settle(cancel) on synth overflow")
		}
		bag, _ := itemRepo.FindByCharacterAndSlotType(ctx, 1, domainitem.SlotTypeBag)
		if len(bag) != 0 {
			t.Fatalf("item must not be restored to bag when overflow auction cancelled to mail: %+v", bag)
		}
	})

	t.Run("uncertain_create_recheck_fails_no_restore", func(t *testing.T) {
		netErr := errors.New("connection reset by peer")
		base := newMemAuctionRepo(map[int64]string{1: "Seller"})
		repo := &uncertainBidSettleRepo{memAuctionRepo: base, createErr: netErr, listErr: netErr}
		charRepo := newMemAucCharRepo(&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30})
		itemRepo := newMemAucItemRepo()
		it := &domainitem.Item{CharacterID: 1, TemplateID: 3001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
		_ = itemRepo.Create(ctx, it)
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetCharacterRepository(charRepo)
		itemSvc.SetGameDataManager(gd)
		svc := NewService(repo, charRepo, itemSvc, nil, gd, zap.NewNop())
		_, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{
			AuctionType: domainauction.AuctionTypeMoney, SlotID: it.ID, NowMoney: 100, MaxMoney: 500, DurationHrs: 12,
		})
		if err == nil {
			t.Fatalf("expected error")
		}
		bag, _ := itemRepo.FindByCharacterAndSlotType(ctx, 1, domainitem.SlotTypeBag)
		if len(bag) != 0 {
			t.Fatalf("R4 violated: item restored despite uncertain Create state: %+v", bag)
		}
	})
}

func TestFIX85R1_N2_WingColorPropertyUntouched(t *testing.T) {
	ctx := context.Background()
	gd := newR1GD(t)
	aucRepo := newMemAuctionRepo(map[int64]string{1: "Seller", 2: "Buyer"})
	charRepo := newMemAucCharRepo(
		&domainchar.Character{ID: 1, Name: "Seller", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "Buyer", Money: 5000, BagSlots: 30},
	)
	itemRepo := newMemAucItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	svc := NewService(aucRepo, charRepo, itemSvc, nil, gd, zap.NewNop())

	aid, _ := aucRepo.Create(ctx, &domainauction.Auction{
		SellerID: 1, TemplateID: 9001, StackCount: 1,
		ItemProperties: map[string]interface{}{
			domainitem.MetaKeyItemType:  int(domainitem.ItemTypeEquipment),
			domainitem.MetaKeyColorCode: 3,
			"color":                     "3",
		},
		StartPrice: 100, BuyoutPrice: 200, CurrentBid: 100,
		CurrencyType: domainauction.AuctionTypeMoney, ExpiresAt: time.Now().Add(time.Hour),
	})
	res, err := svc.Buyout(ctx, 2, aid)
	if err != nil {
		t.Fatalf("Buyout wing: %v", err)
	}
	if res.GrantedItem.Properties["color"] != "3" {
		t.Fatalf("N2 wing color overwritten: got %v, want \"3\"", res.GrantedItem.Properties["color"])
	}
}
