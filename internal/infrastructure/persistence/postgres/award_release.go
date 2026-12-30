// Gives a claimed reward back to the player when the reward could not be paid out, so it can be collected again.
package postgres

import (
	"context"

	pkgerrors "mcgame-server/pkg/errors"
)

func releaseAward(ctx context.Context, db *Database, query string, args ...any) error {
	if db == nil {
		return nil
	}
	var released bool
	if err := db.pool.QueryRow(ctx, query, args...).Scan(&released); err != nil {
		return pkgerrors.Wrap(err, "failed to release award claim")
	}
	if !released {
		return pkgerrors.ErrNotFound
	}
	return nil
}
