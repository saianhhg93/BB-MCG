// Ảo Ma Tháp records: floors passed in the current climb, the highest floor ever, and the best floor of the week.
package postgres

import (
	"context"
	"errors"

	apptower "mcgame-server/internal/application/tower"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type TowerRepository struct {
	db *Database
}

func NewTowerRepository(db *Database) *TowerRepository {
	return &TowerRepository{db: db}
}

func (r *TowerRepository) Get(ctx context.Context, charID int64) (apptower.Record, error) {
	var rec apptower.Record
	err := r.db.pool.QueryRow(ctx, "select cleared, best, week_key, week_best, reset_week from player.tower_get($1)", charID).
		Scan(&rec.Cleared, &rec.Best, &rec.WeekKey, &rec.WeekBest, &rec.ResetWeek)
	if errors.Is(err, pgx.ErrNoRows) {
		return apptower.Record{}, nil
	}
	if err != nil {
		return apptower.Record{}, pkgerrors.Wrap(err, "failed to read tower record")
	}
	return rec, nil
}

func (r *TowerRepository) Win(ctx context.Context, charID int64, floor int, week string) error {
	if _, err := r.db.pool.Exec(ctx, "select player.tower_win($1, $2, $3)", charID, floor, week); err != nil {
		return pkgerrors.Wrap(err, "failed to save tower floor")
	}
	return nil
}

func (r *TowerRepository) flag(ctx context.Context, what, query string, args ...any) (bool, error) {
	var ok bool
	if err := r.db.pool.QueryRow(ctx, query, args...).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to "+what)
	}
	return ok, nil
}

func (r *TowerRepository) Jump(ctx context.Context, charID int64, floor int) (bool, error) {
	return r.flag(ctx, "jump to tower floor", "select player.tower_jump($1, $2)", charID, floor)
}

func (r *TowerRepository) Reset(ctx context.Context, charID int64, week string) (bool, error) {
	return r.flag(ctx, "reset tower", "select player.tower_reset($1, $2)", charID, week)
}

func (r *TowerRepository) UndoReset(ctx context.Context, charID int64, week string, old apptower.Record) error {
	_, err := r.flag(ctx, "undo tower reset", "select player.tower_undo_reset($1, $2, $3, $4)", charID, week, old.Cleared, old.ResetWeek)
	return err
}

func (r *TowerRepository) WeekRanks(ctx context.Context, week string, limit int) ([]apptower.Rank, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, name, level, week_best from player.tower_week_ranks($1, $2)", week, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read tower ranking")
	}
	defer rows.Close()
	var out []apptower.Rank
	for rows.Next() {
		var rank apptower.Rank
		if err := rows.Scan(&rank.CharacterID, &rank.Name, &rank.Level, &rank.Floor); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan tower ranking")
		}
		out = append(out, rank)
	}
	return out, rows.Err()
}
