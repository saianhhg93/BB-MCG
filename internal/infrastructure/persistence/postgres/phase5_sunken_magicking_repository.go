// PostgreSQL repository for Sunken City runs/rankings and Magic King tournament entries.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	domainpk "mcgame-server/internal/domain/pk"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type Phase5SunkenMagicKingRepository struct {
	db *Database
}

func NewPhase5SunkenMagicKingRepository(db *Database) *Phase5SunkenMagicKingRepository {
	return &Phase5SunkenMagicKingRepository{db: db}
}

func (r *Phase5SunkenMagicKingRepository) UpsertSunkenRun(ctx context.Context, run domainpk.SunkenRunRecord) (int64, error) {
	rawMembers, err := json.Marshal(run.Members)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to marshal sunken members")
	}
	var runID int64
	err = r.db.pool.QueryRow(
		ctx,
		"select player.upsert_sunken_run($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10, $11)",
		run.RunID,
		run.WeekKey,
		run.LeaderID,
		string(rawMembers),
		run.Stage,
		run.Floor,
		run.Lives,
		run.DurationMs,
		run.Curse,
		run.Cleared,
		run.TopAwardClaimed,
	).Scan(&runID)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to upsert sunken run")
	}
	return runID, nil
}

func (r *Phase5SunkenMagicKingRepository) ListSunkenRanks(ctx context.Context, weekKey string, limit int) ([]domainpk.SunkenRunRecord, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select run_id, leader_id, member_json, stage, floor, lives, duration_ms, curse, cleared, top_award_claimed from player.list_sunken_ranks($1, $2)",
		weekKey,
		limit,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list sunken ranks")
	}
	defer rows.Close()

	var list []domainpk.SunkenRunRecord
	for rows.Next() {
		row := domainpk.SunkenRunRecord{WeekKey: weekKey}
		var rawMembers []byte
		if scanErr := rows.Scan(&row.RunID, &row.LeaderID, &rawMembers, &row.Stage, &row.Floor, &row.Lives, &row.DurationMs, &row.Curse, &row.Cleared, &row.TopAwardClaimed); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan sunken run")
		}
		_ = json.Unmarshal(rawMembers, &row.Members)
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase5SunkenMagicKingRepository) ReleaseMagicKingAward(ctx context.Context, seasonKey string, charID int64) error {
	return releaseAward(ctx, r.db, "select player.release_magic_king_award($1, $2)", seasonKey, charID)
}

func (r *Phase5SunkenMagicKingRepository) UpsertMagicKingEntry(ctx context.Context, entry domainpk.MagicKingEntry, worshipDelta int) error {
	rawSeats, err := json.Marshal(entry.Seats)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to marshal magic king seats")
	}
	_, err = r.db.pool.Exec(
		ctx,
		"select player.upsert_magic_king_entry($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10, $11, $12, $13, $14)",
		entry.SeasonKey,
		entry.CharacterID,
		entry.GroupCode,
		entry.CharName,
		entry.CharLevel,
		entry.IconCode,
		entry.Enrolled,
		entry.FightPID,
		string(rawSeats),
		entry.Swapped,
		entry.Locked,
		entry.AwardTier,
		entry.AwardClaimed,
		worshipDelta,
	)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert magic king entry")
	}
	return nil
}

func (r *Phase5SunkenMagicKingRepository) ListMagicKingEntries(ctx context.Context, seasonKey, groupCode string) ([]domainpk.MagicKingEntry, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select character_id, group_code, char_name, char_level, icon_code, enrolled, fight_pid, seats_json, swapped, locked, award_tier, award_claimed, worship_count from player.list_magic_king_entries($1, $2)",
		seasonKey,
		groupCode,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list magic king entries")
	}
	defer rows.Close()

	var list []domainpk.MagicKingEntry
	for rows.Next() {
		row := domainpk.MagicKingEntry{SeasonKey: seasonKey}
		var rawSeats []byte
		if scanErr := rows.Scan(&row.CharacterID, &row.GroupCode, &row.CharName, &row.CharLevel, &row.IconCode, &row.Enrolled, &row.FightPID, &rawSeats, &row.Swapped, &row.Locked, &row.AwardTier, &row.AwardClaimed, &row.WorshipCount); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan magic king entry")
		}
		_ = json.Unmarshal(rawSeats, &row.Seats)
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase5SunkenMagicKingRepository) GetMagicKingEntry(ctx context.Context, seasonKey string, charID int64) (*domainpk.MagicKingEntry, error) {
	row := domainpk.MagicKingEntry{SeasonKey: seasonKey}
	var rawSeats []byte
	err := r.db.pool.QueryRow(
		ctx,
		"select character_id, group_code, char_name, char_level, icon_code, enrolled, fight_pid, seats_json, swapped, locked, award_tier, award_claimed, worship_count from player.get_magic_king_entry($1, $2)",
		seasonKey,
		charID,
	).Scan(&row.CharacterID, &row.GroupCode, &row.CharName, &row.CharLevel, &row.IconCode, &row.Enrolled, &row.FightPID, &rawSeats, &row.Swapped, &row.Locked, &row.AwardTier, &row.AwardClaimed, &row.WorshipCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to get magic king entry")
	}
	_ = json.Unmarshal(rawSeats, &row.Seats)
	return &row, nil
}
