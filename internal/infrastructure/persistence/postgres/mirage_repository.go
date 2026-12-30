// Ảo Cảnh Tầm Bảo rows of one Sunday: who entered, who was dropped a floor, when each reached the top, and who took the prize.
package postgres

import (
	"context"
	"time"

	appmirage "mcgame-server/internal/application/mirage"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type MirageRepository struct {
	db *Database
}

func NewMirageRepository(db *Database) *MirageRepository { return &MirageRepository{db: db} }

func (r *MirageRepository) exec(ctx context.Context, message, query string, args ...any) error {
	if _, err := r.db.pool.Exec(ctx, query, args...); err != nil {
		return pkgerrors.Wrap(err, message)
	}
	return nil
}

func (r *MirageRepository) Enter(ctx context.Context, event string, charID int64) error {
	return r.exec(ctx, "failed to enter mirage", "select player.mirage_enter($1::text::date, $2)", event, charID)
}

func (r *MirageRepository) Leave(ctx context.Context, event string, charID int64) error {
	return r.exec(ctx, "failed to leave mirage", "select player.mirage_leave($1::text::date, $2)", event, charID)
}

func (r *MirageRepository) Fall(ctx context.Context, event string, charIDs []int64) error {
	return r.exec(ctx, "failed to save mirage fall", "select player.mirage_fall($1::text::date, $2)", event, charIDs)
}

func (r *MirageRepository) Unclaim(ctx context.Context, event string, charID int64) error {
	return r.exec(ctx, "failed to give back mirage prize", "select player.mirage_unclaim($1::text::date, $2)", event, charID)
}

func (r *MirageRepository) Claim(ctx context.Context, event string, charID int64) (ok bool, err error) {
	if err = r.db.pool.QueryRow(ctx, "select player.mirage_claim($1::text::date, $2)", event, charID).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to claim mirage prize")
	}
	return ok, nil
}

func (r *MirageRepository) Entries(ctx context.Context, event string) ([]appmirage.Entry, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, state = 'in', fell from player.mirage_list($1::text::date)", event)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list mirage entries")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appmirage.Entry, error) {
		var e appmirage.Entry
		err := row.Scan(&e.CharacterID, &e.In, &e.Fell)
		return e, err
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read mirage entries")
	}
	return out, nil
}

func (r *MirageRepository) Finish(ctx context.Context, event string, charIDs []int64, at time.Time) ([]int64, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.mirage_finish($1::text::date, $2, $3)", event, charIDs, at)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to save mirage arrival")
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read mirage arrival")
	}
	return out, nil
}

func (r *MirageRepository) Ranking(ctx context.Context, event string) ([]appmirage.Finisher, error) {
	rows, err := r.db.pool.Query(ctx, "select rank, character_id, name, finished_at, claimed from player.mirage_ranking($1::text::date)", event)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to query mirage ranking")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appmirage.Finisher, error) {
		var f appmirage.Finisher
		err := row.Scan(&f.Rank, &f.CharacterID, &f.Name, &f.At, &f.Claimed)
		return f, err
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read mirage ranking")
	}
	return out, nil
}
