// Thi Câu Cá entries: one row per season and character, final ranks written once, and prizes claimed at most once.
package postgres

import (
	"context"
	"errors"
	"time"

	appfishing "mcgame-server/internal/application/fishing"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type FishingRepository struct {
	db *Database
}

func NewFishingRepository(db *Database) *FishingRepository {
	return &FishingRepository{db: db}
}

func (r *FishingRepository) Join(ctx context.Context, season string, charID int64, name string) error {
	_, err := r.db.pool.Exec(ctx, "select player.fishing_join($1::text::date, $2, $3)", season, charID, name)
	return wrapFishing(err, "failed to join fishing contest")
}

func (r *FishingRepository) AddScore(ctx context.Context, season string, charID int64, points int) (int, bool, error) {
	var score int
	err := r.db.pool.QueryRow(ctx, "select score from player.fishing_add_score($1::text::date, $2, $3)", season, charID, points).Scan(&score)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return score, err == nil, wrapFishing(err, "failed to add fishing score")
}

func (r *FishingRepository) Standing(ctx context.Context, season string, charID int64) (appfishing.Standing, error) {
	out := appfishing.Standing{Joined: true}
	err := r.db.pool.QueryRow(ctx, "select score, place from player.fishing_standing($1::text::date, $2)", season, charID).Scan(&out.Score, &out.Place)
	if errors.Is(err, pgx.ErrNoRows) {
		return appfishing.Standing{}, nil
	}
	return out, wrapFishing(err, "failed to read fishing standing")
}

func (r *FishingRepository) Board(ctx context.Context, season string, limit int) ([]appfishing.Rank, error) {
	return r.ranks(ctx, "select character_id, char_name, score, place from player.fishing_board($1::text::date, $2)", season, limit)
}

func (r *FishingRepository) Settle(ctx context.Context, season string) ([]appfishing.Rank, error) {
	return r.ranks(ctx, "select character_id, char_name, score, place from player.fishing_settle($1::text::date)", season)
}

func (r *FishingRepository) ranks(ctx context.Context, query string, args ...any) ([]appfishing.Rank, error) {
	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, wrapFishing(err, "failed to read fishing ranking")
	}
	defer rows.Close()
	var out []appfishing.Rank
	for rows.Next() {
		var rank appfishing.Rank
		if err := rows.Scan(&rank.CharacterID, &rank.Name, &rank.Score, &rank.Place); err != nil {
			return nil, wrapFishing(err, "failed to scan fishing ranking")
		}
		out = append(out, rank)
	}
	return out, wrapFishing(rows.Err(), "failed to read fishing ranking")
}

func (r *FishingRepository) Claim(ctx context.Context, charID int64, since string) (string, int, error) {
	var (
		season string
		place  int
	)
	err := r.db.pool.QueryRow(ctx, "select season::text, place from player.fishing_claim($1, $2::text::date)", charID, since).Scan(&season, &place)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, nil
	}
	return season, place, wrapFishing(err, "failed to claim fishing prize")
}

func (r *FishingRepository) Unclaim(ctx context.Context, season string, charID int64) error {
	_, err := r.db.pool.Exec(ctx, "select player.fishing_unclaim($1::text::date, $2)", season, charID)
	return wrapFishing(err, "failed to reopen fishing prize")
}

func (r *FishingRepository) GrantTimedTitle(ctx context.Context, charID int64, titleID int, expires time.Time) error {
	_, err := r.db.pool.Exec(ctx, "select player.grant_timed_title($1, $2, $3)", charID, titleID, expires)
	return wrapFishing(err, "failed to grant timed title")
}

func wrapFishing(err error, message string) error {
	if err == nil {
		return nil
	}
	return pkgerrors.Wrap(err, message)
}
