// Weekly progress in Công Viên Trên Không: the highest stage passed and the chests taken, one row per character and week.
package postgres

import (
	"context"

	appskypark "mcgame-server/internal/application/skypark"
	pkgerrors "mcgame-server/pkg/errors"
)

type SkyParkRepository struct {
	db *Database
}

func NewSkyParkRepository(db *Database) *SkyParkRepository {
	return &SkyParkRepository{db: db}
}

func (r *SkyParkRepository) WeekStatus(ctx context.Context, week string, charIDs []int64) (map[int64]appskypark.WeekRecord, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, passed, chests from player.sky_park_week_status($1, $2)", week, charIDs)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read sky park week")
	}
	defer rows.Close()
	out := make(map[int64]appskypark.WeekRecord)
	for rows.Next() {
		var rec appskypark.WeekRecord
		if err := rows.Scan(&rec.CharacterID, &rec.Passed, &rec.Chests); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan sky park week")
		}
		out[rec.CharacterID] = rec
	}
	return out, rows.Err()
}

func (r *SkyParkRepository) MarkPassed(ctx context.Context, week string, charIDs []int64, stage int) error {
	if _, err := r.db.pool.Exec(ctx, "select player.sky_park_mark_passed($1, $2, $3)", week, charIDs, stage); err != nil {
		return pkgerrors.Wrap(err, "failed to mark sky park stage")
	}
	return nil
}

func (r *SkyParkRepository) SetChest(ctx context.Context, week string, charID int64, stage int, taken bool) (bool, error) {
	var ok bool
	if err := r.db.pool.QueryRow(ctx, "select player.sky_park_set_chest($1, $2, $3, $4)", week, charID, stage, taken).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to set sky park chest")
	}
	return ok, nil
}
