// Chu Ma Điện rows: who entered today and in which team, who left, whose chest is opened, and when the king of the day fell.
package postgres

import (
	"context"
	"time"

	appdemonhall "mcgame-server/internal/application/demonhall"
	pkgerrors "mcgame-server/pkg/errors"
)

type DemonHallRepository struct {
	db *Database
}

func NewDemonHallRepository(db *Database) *DemonHallRepository {
	return &DemonHallRepository{db: db}
}

func wrapDemonHall(err error, message string) error {
	if err == nil {
		return nil
	}
	return pkgerrors.Wrap(err, message)
}

func (r *DemonHallRepository) exec(ctx context.Context, message, query string, args ...any) error {
	_, err := r.db.pool.Exec(ctx, query, args...)
	return wrapDemonHall(err, message)
}

func (r *DemonHallRepository) Enter(ctx context.Context, day string, charIDs []int64, maxTeams int) (int, error) {
	var team int
	err := r.db.pool.QueryRow(ctx, "select player.demon_hall_enter($1::text::date, $2, $3)", day, charIDs, maxTeams).Scan(&team)
	return team, wrapDemonHall(err, "failed to enter demon hall")
}

func (r *DemonHallRepository) Cancel(ctx context.Context, day string, charID int64) error {
	return r.exec(ctx, "failed to cancel demon hall entry", "select player.demon_hall_cancel($1::text::date, $2)", day, charID)
}

func (r *DemonHallRepository) Leave(ctx context.Context, day string, charID int64) error {
	return r.exec(ctx, "failed to leave demon hall", "select player.demon_hall_leave($1::text::date, $2)", day, charID)
}

func (r *DemonHallRepository) Entrants(ctx context.Context, day string) ([]appdemonhall.Entrant, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, team, left_at is not null, chest_at is not null from player.demon_hall_entrants($1::text::date)", day)
	if err != nil {
		return nil, wrapDemonHall(err, "failed to read demon hall entrants")
	}
	defer rows.Close()
	var out []appdemonhall.Entrant
	for rows.Next() {
		var e appdemonhall.Entrant
		if err := rows.Scan(&e.CharacterID, &e.Team, &e.Left, &e.ChestOpened); err != nil {
			return nil, wrapDemonHall(err, "failed to scan demon hall entrant")
		}
		out = append(out, e)
	}
	return out, wrapDemonHall(rows.Err(), "failed to read demon hall entrants")
}

func (r *DemonHallRepository) SaveKingDown(ctx context.Context, day string, at time.Time) error {
	return r.exec(ctx, "failed to save demon hall king", "select player.demon_hall_king_down($1::text::date, $2)", day, at)
}

func (r *DemonHallRepository) KingDownAt(ctx context.Context, day string) (time.Time, error) {
	var at *time.Time
	if err := r.db.pool.QueryRow(ctx, "select player.demon_hall_king_down_at($1::text::date)", day).Scan(&at); err != nil {
		return time.Time{}, wrapDemonHall(err, "failed to read demon hall king")
	}
	if at == nil {
		return time.Time{}, nil
	}
	return *at, nil
}

func (r *DemonHallRepository) ClaimChest(ctx context.Context, day string, charID int64) (bool, error) {
	var ok bool
	err := r.db.pool.QueryRow(ctx, "select player.demon_hall_claim_chest($1::text::date, $2)", day, charID).Scan(&ok)
	return ok, wrapDemonHall(err, "failed to claim demon hall chest")
}

func (r *DemonHallRepository) UnclaimChest(ctx context.Context, day string, charID int64) error {
	return r.exec(ctx, "failed to reopen demon hall chest", "select player.demon_hall_unclaim_chest($1::text::date, $2)", day, charID)
}
