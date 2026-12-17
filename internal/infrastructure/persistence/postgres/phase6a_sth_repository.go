// PostgreSQL repository for Phase 6A Secret Treasure Hunt weekly score and speed rankings.
package postgres

import (
	"context"

	pkgerrors "mcgame-server/pkg/errors"
)

type STHRankRow struct {
	Rank        int
	CharacterID int64
	CharName    string
	Value       int
}

type Phase6ASTHRepository struct {
	db *Database
}

func NewPhase6ASTHRepository(db *Database) *Phase6ASTHRepository {
	return &Phase6ASTHRepository{db: db}
}

func (r *Phase6ASTHRepository) UpsertSTHRanking(ctx context.Context, weekKey string, charID int64, charName string, scoreDelta, bestTimeSec int) error {
	_, err := r.db.pool.Exec(
		ctx,
		"select player.upsert_sth_ranking($1, $2, $3, $4, $5)",
		weekKey,
		charID,
		charName,
		scoreDelta,
		bestTimeSec,
	)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert sth ranking")
	}
	return nil
}

func (r *Phase6ASTHRepository) ListSTHScoreRanks(ctx context.Context, weekKey string, limit int) ([]STHRankRow, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, char_name, score from player.list_sth_score_ranks($1, $2)", weekKey, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list sth score ranks")
	}
	defer rows.Close()

	var list []STHRankRow
	for rows.Next() {
		var row STHRankRow
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.Value); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan sth score rank")
		}
		row.Rank = len(list) + 1
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase6ASTHRepository) ListSTHSpeedRanks(ctx context.Context, weekKey string, limit int) ([]STHRankRow, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, char_name, best_time_sec from player.list_sth_speed_ranks($1, $2)", weekKey, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list sth speed ranks")
	}
	defer rows.Close()

	var list []STHRankRow
	for rows.Next() {
		var row STHRankRow
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.Value); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan sth speed rank")
		}
		row.Rank = len(list) + 1
		list = append(list, row)
	}
	return list, rows.Err()
}
