// FIX_85 Part C real-DB tests verifying place_auction_bid and settle_auction concurrency, D1-D7 atomicity, and mail rollback.
package postgres

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	domainauction "mcgame-server/internal/domain/auction"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func openFIX85TestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("MCGAME_TEST_DB_URL")
	if dbURL == "" {
		t.Skip("MCGAME_TEST_DB_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func seedFIX85Chars(t *testing.T, pool *pgxpool.Pool, count int) []int64 {
	t.Helper()
	ctx := context.Background()
	ids := make([]int64, 0, count)
	uids := make([]uuid.UUID, 0, count)
	prefix := fmt.Sprintf("fix85_%d_", time.Now().UnixNano())
	t.Cleanup(func() {
		cleanCtx := context.Background()
		if len(ids) > 0 {
			if _, err := pool.Exec(cleanCtx, `delete from player.mails where recipient_id = any($1)`, ids); err != nil {
				t.Errorf("cleanup player.mails: %v", err)
			}
			if _, err := pool.Exec(cleanCtx, `delete from player.auctions where seller_id = any($1) or bidder_id = any($1)`, ids); err != nil {
				t.Errorf("cleanup player.auctions: %v", err)
			}
			if _, err := pool.Exec(cleanCtx, `delete from player.characters where id = any($1)`, ids); err != nil {
				t.Errorf("cleanup player.characters: %v", err)
			}
		}
		if len(uids) > 0 {
			if _, err := pool.Exec(cleanCtx, `delete from public.accounts where id = any($1)`, uids); err != nil {
				t.Errorf("cleanup public.accounts: %v", err)
			}
		}
	})
	for i := 0; i < count; i++ {
		uid := uuid.New()
		name := fmt.Sprintf("%s%d", prefix, i)
		_, err := pool.Exec(ctx,
			`insert into public.accounts (id, username, password_hash) values ($1, $2, 'test_hash')`,
			uid, name,
		)
		if err != nil {
			t.Fatalf("seed account %d: %v", i, err)
		}
		uids = append(uids, uid)
		var cid int64
		err = pool.QueryRow(ctx,
			`insert into player.characters (account_id, name, class_id, gender)
			values ($1, $2, 1, 1) returning id`,
			uid, name,
		).Scan(&cid)
		if err != nil {
			t.Fatalf("seed char %d: %v", i, err)
		}
		ids = append(ids, cid)
	}
	return ids
}

func TestFIX85C_RealDB_Concurrent8BiddersInvariant(t *testing.T) {
	pool := openFIX85TestPool(t)
	ctx := context.Background()
	chars := seedFIX85Chars(t, pool, 9)
	sellerID := chars[0]
	bidders := chars[1:]

	repo := &AuctionRepository{pool: pool}
	aid, err := repo.Create(ctx, &domainauction.Auction{
		SellerID:       sellerID,
		TemplateID:     2,
		StackCount:     1,
		ItemProperties: map[string]interface{}{"__mcg_meta_item_type": 2, "__mcg_meta_color_code": 4},
		StartPrice:     100,
		BuyoutPrice:    0,
		CurrentBid:     100,
		CurrencyType:   domainauction.AuctionTypeMoney,
		ExpiresAt:      time.Now().Add(time.Hour),
		Status:         domainauction.StatusActive,
	})
	if err != nil {
		t.Fatalf("create auction: %v", err)
	}

	var totalDeducted atomic.Int64
	var totalInlineRefund atomic.Int64
	var wg sync.WaitGroup
	for i, bidChar := range bidders {
		wg.Add(1)
		bidAmt := int64(200 + i*100)
		go func(cid, amt int64) {
			defer wg.Done()
			res, err := repo.PlaceBid(ctx, domainauction.PlaceBidParams{
				AuctionID:          aid,
				BidderID:           cid,
				BidAmount:          amt,
				ExpectedPrevBid:    0,
				ExpectedPrevBidder: 0,
				RefundTitle:        "Hoan tien",
				RefundContent:      "Bi vuot gia",
			})
			if err != nil {
				t.Errorf("PlaceBid(%d, %d): %v", cid, amt, err)
				return
			}
			if res.OK {
				totalDeducted.Add(amt)
			}
		}(bidChar, bidAmt)
	}
	wg.Wait()

	var currentBid int64
	if err := pool.QueryRow(ctx, `select current_bid from player.auctions where id = $1`, aid).Scan(&currentBid); err != nil {
		t.Fatalf("query current_bid: %v", err)
	}
	var totalMailRefund int64
	if err := pool.QueryRow(ctx, `select coalesce(sum(money), 0) from player.mails where recipient_id = any($1)`, bidders).Scan(&totalMailRefund); err != nil {
		t.Fatalf("query refund mails: %v", err)
	}
	net := totalDeducted.Load() - totalInlineRefund.Load() - totalMailRefund
	if net != currentBid {
		t.Fatalf("money invariant violated: deducted=%d mailRefund=%d net=%d currentBid=%d", totalDeducted.Load(), totalMailRefund, net, currentBid)
	}
}

func TestFIX85CD_RealDB_RaceBidBuyoutExpireAndAtomicCancel(t *testing.T) {
	pool := openFIX85TestPool(t)
	ctx := context.Background()
	chars := seedFIX85Chars(t, pool, 4)
	sellerID, bidderID, buyerID := chars[0], chars[1], chars[2]
	repo := &AuctionRepository{pool: pool}

	aid1, err := repo.Create(ctx, &domainauction.Auction{
		SellerID:       sellerID,
		TemplateID:     2,
		StackCount:     1,
		ItemProperties: map[string]interface{}{"__mcg_meta_item_type": 2, "__mcg_meta_color_code": 3},
		StartPrice:     100,
		BuyoutPrice:    1000,
		CurrentBid:     100,
		CurrencyType:   domainauction.AuctionTypeMoney,
		ExpiresAt:      time.Now().Add(-time.Second),
		Status:         domainauction.StatusActive,
	})
	if err != nil {
		t.Fatalf("create expired auction: %v", err)
	}

	var wins atomic.Int32
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		res, err := repo.Settle(ctx, domainauction.SettleParams{
			AuctionID:         aid1,
			Mode:              "buyout",
			ActorID:           buyerID,
			DeliverItemByMail: true,
			ItemTitle:         "Mua",
			SellerTitle:       "Ban",
			RefundTitle:       "Hoan",
		})
		if err == nil && res.OK {
			wins.Add(1)
		}
	}()
	go func() {
		defer wg.Done()
		res, err := repo.Settle(ctx, domainauction.SettleParams{
			AuctionID:         aid1,
			Mode:              "expire",
			DeliverItemByMail: true,
			ItemTitle:         "Het han",
			SellerTitle:       "Ban",
			RefundTitle:       "Hoan",
		})
		if err == nil && res.OK {
			wins.Add(1)
		}
	}()
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("expected exactly 1 winner between buyout and expire, got %d", wins.Load())
	}

	aid2, _ := repo.Create(ctx, &domainauction.Auction{
		SellerID:       sellerID,
		TemplateID:     2,
		StackCount:     1,
		ItemProperties: map[string]interface{}{"__mcg_meta_item_type": 2},
		StartPrice:     100,
		BuyoutPrice:    1000,
		CurrentBid:     100,
		CurrencyType:   domainauction.AuctionTypeMoney,
		ExpiresAt:      time.Now().Add(time.Hour),
		Status:         domainauction.StatusActive,
	})
	if res, err := repo.PlaceBid(ctx, domainauction.PlaceBidParams{AuctionID: aid2, BidderID: bidderID, BidAmount: 200, RefundTitle: "H"}); err != nil || !res.OK {
		t.Fatalf("PlaceBid on aid2 failed: (%+v, %v)", res, err)
	}
	if res, err := repo.Settle(ctx, domainauction.SettleParams{AuctionID: aid2, Mode: "cancel", ActorID: sellerID, ItemTitle: "Huy"}); err != nil || res.OK || res.RejectCode != "has_bids" {
		t.Fatalf("expected cancel with bids rejected with has_bids, got (%+v, %v)", res, err)
	}
}

func TestFIX85D_RealDB_MailFailureRollsBackAuctionStatus(t *testing.T) {
	pool := openFIX85TestPool(t)
	ctx := context.Background()
	chars := seedFIX85Chars(t, pool, 1)
	sellerID := chars[0]
	repo := &AuctionRepository{pool: pool}

	aid, err := repo.Create(ctx, &domainauction.Auction{
		SellerID:       sellerID,
		TemplateID:     2,
		StackCount:     1,
		ItemProperties: map[string]interface{}{"__mcg_meta_item_type": 2},
		StartPrice:     100,
		BuyoutPrice:    500,
		CurrentBid:     100,
		CurrencyType:   domainauction.AuctionTypeMoney,
		ExpiresAt:      time.Now().Add(-time.Minute),
		Status:         domainauction.StatusActive,
	})
	if err != nil {
		t.Fatalf("create auction: %v", err)
	}

	failTitle := fmt.Sprintf("fix85_fail_mail_%d", time.Now().UnixNano())
	fnName := fmt.Sprintf("player.fix85_fail_mail_trg_%d", time.Now().UnixNano())
	trgName := fmt.Sprintf("fix85_fail_trg_%d", time.Now().UnixNano())
	_, err = pool.Exec(ctx, fmt.Sprintf(`
		create or replace function %s() returns trigger language plpgsql as $$
		begin
			if new.title = '%s' then
				raise exception 'simulated mail failure';
			end if;
			return new;
		end;
		$$;
		create trigger %s before insert on player.mails for each row execute function %s();
	`, fnName, failTitle, trgName, fnName))
	if err != nil {
		t.Fatalf("install temp trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), fmt.Sprintf(`drop trigger if exists %s on player.mails; drop function if exists %s();`, trgName, fnName))
	})

	if _, err := repo.Settle(ctx, domainauction.SettleParams{
		AuctionID:   aid,
		Mode:        "expire",
		ItemTitle:   failTitle,
		ItemContent: "fail",
	}); err == nil {
		t.Fatalf("expected settle error when mail insert fails")
	}

	var status int
	if err := pool.QueryRow(ctx, `select status from player.auctions where id = $1`, aid).Scan(&status); err != nil {
		t.Fatalf("query status: %v", err)
	}
	if status != domainauction.StatusActive {
		t.Fatalf("auction status = %d after mail failure, want Active (0)", status)
	}
}
