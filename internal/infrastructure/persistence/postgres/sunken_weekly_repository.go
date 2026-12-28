// Weekly Sunken City attempts: one row per character and week, claimed for a whole team or not at all.
package postgres

import (
	"context"

	appsunken "mcgame-server/internal/application/sunken"
	pkgerrors "mcgame-server/pkg/errors"
)

type SunkenWeeklyRepository struct {
	db *Database
}

func NewSunkenWeeklyRepository(db *Database) *SunkenWeeklyRepository {
	return &SunkenWeeklyRepository{db: db}
}

func (r *SunkenWeeklyRepository) ClaimWeek(ctx context.Context, week string, runID int64, charIDs []int64) (bool, error) {
	var ok bool
	if err := r.db.pool.QueryRow(ctx, "select player.sunken_claim_week($1, $2, $3)", week, runID, charIDs).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to claim sunken week")
	}
	return ok, nil
}

func (r *SunkenWeeklyRepository) WeekStatus(ctx context.Context, week string, charIDs []int64) (map[int64]appsunken.WeekRecord, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, run_id, stages, cleared, gift_taken from player.sunken_week_status($1, $2)", week, charIDs)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read sunken week")
	}
	defer rows.Close()
	out := make(map[int64]appsunken.WeekRecord)
	for rows.Next() {
		var rec appsunken.WeekRecord
		if err := rows.Scan(&rec.CharacterID, &rec.RunID, &rec.Stages, &rec.Cleared, &rec.GiftTaken); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan sunken week")
		}
		out[rec.CharacterID] = rec
	}
	return out, rows.Err()
}

func (r *SunkenWeeklyRepository) MarkStage(ctx context.Context, week string, charIDs []int64, stages int, cleared bool) error {
	if _, err := r.db.pool.Exec(ctx, "select player.sunken_mark_stage($1, $2, $3, $4)", week, charIDs, stages, cleared); err != nil {
		return pkgerrors.Wrap(err, "failed to mark sunken stage")
	}
	return nil
}

func (r *SunkenWeeklyRepository) SetGift(ctx context.Context, week string, charID int64, taken bool) (bool, error) {
	var ok bool
	if err := r.db.pool.QueryRow(ctx, "select player.sunken_set_gift($1, $2, $3)", week, charID, taken).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to set sunken gift")
	}
	return ok, nil
}
