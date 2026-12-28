// PostgreSQL repository for player.auctions with row-level FOR UPDATE locking via schema-qualified functions.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	domainauction "mcgame-server/internal/domain/auction"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuctionRepository struct {
	pool *pgxpool.Pool
}

func NewAuctionRepository(db *Database) *AuctionRepository {
	return &AuctionRepository{pool: db.Pool()}
}

func (r *AuctionRepository) ListActive(ctx context.Context, limit int) ([]*domainauction.Auction, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := r.pool.Query(ctx, `select * from player.list_active_auctions($1)`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domainauction.Auction
	for rows.Next() {
		a, scanErr := scanAuctionRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *AuctionRepository) ListActiveBySeller(ctx context.Context, sellerID int64) ([]*domainauction.Auction, error) {
	rows, err := r.pool.Query(ctx, `select * from player.auctions where seller_id = $1 and status = 0 order by created_at desc limit 200`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domainauction.Auction
	for rows.Next() {
		a, scanErr := scanAuctionRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *AuctionRepository) GetActiveByID(ctx context.Context, auctionID int64) (*domainauction.Auction, error) {
	row := r.pool.QueryRow(ctx, `select * from player.auctions where id = $1 and status = 0 limit 1`, auctionID)
	a, err := scanAuctionRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return a, nil
}

func (r *AuctionRepository) GetByID(ctx context.Context, auctionID int64) (*domainauction.Auction, error) {
	row := r.pool.QueryRow(ctx, `select * from player.auctions where id = $1 limit 1`, auctionID)
	a, err := scanAuctionRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return a, nil
}

func (r *AuctionRepository) ListExpiredActiveIDs(ctx context.Context, limit int) ([]int64, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `select id from player.auctions where status = 0 and expires_at <= now() order by expires_at asc limit $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if scanErr := rows.Scan(&id); scanErr != nil {
			return nil, scanErr
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *AuctionRepository) GetCharacterNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	res := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return res, nil
	}
	rows, err := r.pool.Query(ctx, `select * from player.get_character_names($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		res[id] = name
	}
	return res, rows.Err()
}

func (r *AuctionRepository) Create(ctx context.Context, a *domainauction.Auction) (int64, error) {
	propsJSON := []byte("{}")
	if len(a.ItemProperties) > 0 {
		b, err := json.Marshal(a.ItemProperties)
		if err != nil {
			return 0, err
		}
		propsJSON = b
	}
	var id int64
	err := r.pool.QueryRow(ctx,
		`select player.insert_auction($1, $2, $3, $4, $5, $6, $7, $8)`,
		a.SellerID,
		a.TemplateID,
		a.StackCount,
		propsJSON,
		a.StartPrice,
		a.BuyoutPrice,
		a.CurrencyType,
		a.ExpiresAt,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	a.ID = id
	return id, nil
}

func (r *AuctionRepository) ExecuteLocked(
	ctx context.Context,
	auctionID int64,
	fn func(locked *domainauction.Auction) (newStatus int, err error),
) (*domainauction.Auction, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	row := tx.QueryRow(ctx, `select * from player.lock_active_auction($1)`, auctionID)
	locked, err := scanAuctionRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	newStatus, err := fn(locked)
	if err != nil {
		return nil, err
	}

	var updated bool
	err = tx.QueryRow(ctx,
		`select player.update_auction_status($1, $2, $3)`,
		locked.ID, domainauction.StatusActive, newStatus,
	).Scan(&updated)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, errors.New("auction state changed concurrently")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	locked.Status = newStatus
	return locked, nil
}

func (r *AuctionRepository) PlaceBid(ctx context.Context, p domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	var res domainauction.PlaceBidResult
	err := r.pool.QueryRow(ctx,
		`select ok, reject_code, new_current_bid, new_bidder_id, new_bid_count, prev_bidder_id, prev_bid_amount, refund_mail_id
		from player.place_auction_bid($1, $2, $3, $4, $5, $6, $7)`,
		p.AuctionID,
		p.BidderID,
		p.BidAmount,
		p.ExpectedPrevBid,
		p.ExpectedPrevBidder,
		p.RefundTitle,
		p.RefundContent,
	).Scan(
		&res.OK,
		&res.RejectCode,
		&res.NewCurrentBid,
		&res.NewBidderID,
		&res.NewBidCount,
		&res.PrevBidderID,
		&res.PrevBidAmount,
		&res.RefundMailID,
	)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *AuctionRepository) Settle(ctx context.Context, p domainauction.SettleParams) (*domainauction.SettleResult, error) {
	var res domainauction.SettleResult
	err := r.pool.QueryRow(ctx,
		`select ok, reject_code, new_status, final_price, net_proceeds, winner_id, seller_id, prev_bidder_id, prev_bid_amount, item_mail_id, seller_mail_id, refund_mail_id
		from player.settle_auction($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		p.AuctionID,
		p.Mode,
		p.ActorID,
		p.ExpectedPrevBidder,
		p.ExpectedPrevBid,
		p.DeliverItemByMail,
		p.ItemTitle,
		p.ItemContent,
		p.SellerTitle,
		p.SellerContent,
		p.RefundTitle,
		p.RefundContent,
	).Scan(
		&res.OK,
		&res.RejectCode,
		&res.NewStatus,
		&res.FinalPrice,
		&res.NetProceeds,
		&res.WinnerID,
		&res.SellerID,
		&res.PrevBidderID,
		&res.PrevBidAmount,
		&res.ItemMailID,
		&res.SellerMailID,
		&res.RefundMailID,
	)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

type auctionRowScanner interface {
	Scan(dest ...any) error
}

func scanAuctionRow(row auctionRowScanner) (*domainauction.Auction, error) {
	var a domainauction.Auction
	var propsBytes []byte
	var buyout pgtype.Int8
	var currentBid pgtype.Int8
	var bidderID pgtype.Int8

	err := row.Scan(
		&a.ID,
		&a.SellerID,
		&a.TemplateID,
		&a.StackCount,
		&propsBytes,
		&a.StartPrice,
		&buyout,
		&currentBid,
		&a.CurrencyType,
		&bidderID,
		&a.BidCount,
		&a.CreatedAt,
		&a.ExpiresAt,
		&a.Status,
	)
	if err != nil {
		return nil, err
	}
	if len(propsBytes) > 0 {
		_ = json.Unmarshal(propsBytes, &a.ItemProperties)
	}
	if buyout.Valid {
		a.BuyoutPrice = buyout.Int64
	}
	if currentBid.Valid {
		a.CurrentBid = currentBid.Int64
	}
	if bidderID.Valid {
		a.BidderID = bidderID.Int64
	}
	return &a, nil
}
