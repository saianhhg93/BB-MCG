// How often a character bought each limited row of an event credit shop, per day, week, month or ever.
package postgres

import (
	"context"

	"mcgame-server/internal/application/shop"
	pkgerrors "mcgame-server/pkg/errors"
)

type CreditUseRepository struct {
	db *Database
}

func NewCreditUseRepository(db *Database) *CreditUseRepository {
	return &CreditUseRepository{db: db}
}

func (r *CreditUseRepository) Take(ctx context.Context, charID int64, creditID int, period string, amount, limit int) (bool, error) {
	var ok bool
	if err := r.db.pool.QueryRow(ctx, "select player.credit_use_take($1, $2, $3::text::date, $4, $5)", charID, creditID, period, amount, limit).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to count credit purchase")
	}
	return ok, nil
}

func (r *CreditUseRepository) Return(ctx context.Context, charID int64, creditID int, period string, amount int) error {
	if _, err := r.db.pool.Exec(ctx, "select player.credit_use_return($1, $2, $3::text::date, $4)", charID, creditID, period, amount); err != nil {
		return pkgerrors.Wrap(err, "failed to return credit purchase")
	}
	return nil
}

func (r *CreditUseRepository) Counts(ctx context.Context, charID int64, periods []string) ([]shop.CreditUse, error) {
	rows, err := r.db.pool.Query(ctx, "select credit_id, period::text, used from player.credit_use_counts($1, $2::text[]::date[])", charID, periods)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read credit purchases")
	}
	defer rows.Close()
	var out []shop.CreditUse
	for rows.Next() {
		var use shop.CreditUse
		if err := rows.Scan(&use.CreditID, &use.Period, &use.Used); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan credit purchase")
		}
		out = append(out, use)
	}
	return out, rows.Err()
}
