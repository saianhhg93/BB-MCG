// Đoạt Bảo Kỳ Binh rows of one Saturday: who entered on which side, the score of every level bracket, refunds and digs already claimed.
package postgres

import (
	"context"

	apphunt "mcgame-server/internal/application/treasurehunt"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type TreasureHuntRepository struct {
	db *Database
}

func NewTreasureHuntRepository(db *Database) *TreasureHuntRepository {
	return &TreasureHuntRepository{db: db}
}

func (r *TreasureHuntRepository) exec(ctx context.Context, message, query string, args ...any) error {
	if _, err := r.db.pool.Exec(ctx, query, args...); err != nil {
		return pkgerrors.Wrap(err, message)
	}
	return nil
}

func (r *TreasureHuntRepository) flag(ctx context.Context, message, query string, args ...any) (ok bool, err error) {
	if err = r.db.pool.QueryRow(ctx, query, args...).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, message)
	}
	return ok, nil
}

func (r *TreasureHuntRepository) Enter(ctx context.Context, hunt string, charID int64, bracket int, fee int64, tie int) (apphunt.Place, error) {
	var p apphunt.Place
	err := r.db.pool.QueryRow(ctx, "select side, bracket, created from player.treasure_hunt_enter($1::text::date, $2, $3, $4, $5)", hunt, charID, bracket, fee, tie).
		Scan(&p.Side, &p.Bracket, &p.Created)
	if err != nil {
		return p, pkgerrors.Wrap(err, "failed to enter treasure hunt")
	}
	return p, nil
}

func (r *TreasureHuntRepository) Drop(ctx context.Context, hunt string, charID int64) error {
	return r.exec(ctx, "failed to drop treasure hunt entry", "select player.treasure_hunt_drop($1::text::date, $2)", hunt, charID)
}

func (r *TreasureHuntRepository) Leave(ctx context.Context, hunt string, charID int64) error {
	return r.exec(ctx, "failed to leave treasure hunt", "select player.treasure_hunt_leave($1::text::date, $2)", hunt, charID)
}

func (r *TreasureHuntRepository) Entries(ctx context.Context, hunt string) ([]apphunt.Entry, error) {
	rows, err := r.db.pool.Query(ctx, `select character_id, bracket, side, fee, state = 'in', digs, refunded from player.treasure_hunt_list_entries($1::text::date)`, hunt)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list treasure hunt entries")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (apphunt.Entry, error) {
		var e apphunt.Entry
		return e, row.Scan(&e.CharacterID, &e.Bracket, &e.Side, &e.Fee, &e.In, &e.Digs, &e.Refunded)
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read treasure hunt entries")
	}
	return out, nil
}

func (r *TreasureHuntRepository) standings(ctx context.Context, query string, args ...any) ([]apphunt.Standing, error) {
	rows, err := r.db.pool.Query(ctx, "select bracket, red, blue, state, coalesce(winner, -1) from "+query, args...)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to query treasure hunt score")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (apphunt.Standing, error) {
		var s apphunt.Standing
		return s, row.Scan(&s.Bracket, &s.Score[0], &s.Score[1], &s.State, &s.Winner)
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read treasure hunt score")
	}
	return out, nil
}

func (r *TreasureHuntRepository) Standings(ctx context.Context, hunt string) ([]apphunt.Standing, error) {
	return r.standings(ctx, "player.treasure_hunt_list_brackets($1::text::date)", hunt)
}

func (r *TreasureHuntRepository) Score(ctx context.Context, hunt string, bracket, side, points int) (apphunt.Standing, bool, error) {
	rows, err := r.standings(ctx, "player.treasure_hunt_score($1::text::date, $2, $3, $4)", hunt, bracket, side, points)
	if err != nil || len(rows) == 0 {
		return apphunt.Standing{}, false, err
	}
	return rows[0], true, nil
}

func (r *TreasureHuntRepository) Settle(ctx context.Context, hunt string, bracket, winner int) (bool, error) {
	return r.flag(ctx, "failed to settle treasure hunt", "select player.treasure_hunt_settle($1::text::date, $2, $3)", hunt, bracket, winner)
}

func (r *TreasureHuntRepository) Cancel(ctx context.Context, hunt string, bracket int) (bool, error) {
	return r.flag(ctx, "failed to cancel treasure hunt", "select player.treasure_hunt_cancel($1::text::date, $2)", hunt, bracket)
}

func (r *TreasureHuntRepository) TakeRefund(ctx context.Context, hunt string, charID int64, taken bool) (bool, error) {
	return r.flag(ctx, "failed to mark treasure hunt refund", "select player.treasure_hunt_take_refund($1::text::date, $2, $3)", hunt, charID, taken)
}

func (r *TreasureHuntRepository) Dig(ctx context.Context, hunt string, charID int64, limit int) (bool, error) {
	return r.flag(ctx, "failed to claim treasure hunt dig", "select player.treasure_hunt_dig($1::text::date, $2, $3)", hunt, charID, limit)
}

func (r *TreasureHuntRepository) Undig(ctx context.Context, hunt string, charID int64) error {
	return r.exec(ctx, "failed to return treasure hunt dig", "select player.treasure_hunt_undig($1::text::date, $2)", hunt, charID)
}
