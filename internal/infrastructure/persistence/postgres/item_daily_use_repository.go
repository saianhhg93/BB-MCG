// FIX_78 B7: Postgres adapter for player.consume_item_daily_use and player.refund_item_daily_use.
package postgres

import (
	"context"
	"time"
)

type ItemDailyUseRepository struct {
	db *Database
}

func NewItemDailyUseRepository(db *Database) *ItemDailyUseRepository {
	return &ItemDailyUseRepository{db: db}
}

func (r *ItemDailyUseRepository) ConsumeDailyUse(ctx context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	var ok bool
	err := r.db.pool.QueryRow(ctx,
		"select player.consume_item_daily_use($1, $2, $3, $4)",
		charID, itemID, day.Format("2006-01-02"), limit,
	).Scan(&ok)
	return ok, err
}

func (r *ItemDailyUseRepository) RefundDailyUse(ctx context.Context, charID int64, itemID int, day time.Time, amount int) error {
	var used int
	return r.db.pool.QueryRow(ctx,
		"select player.refund_item_daily_use($1, $2, $3, $4)",
		charID, itemID, day.Format("2006-01-02"), amount,
	).Scan(&used)
}
