// Đại Tiệc Pháp Thuật rows: one for each game a character plays on a day, and one for each ranking pack taken.
package postgres

import (
	"context"
	"errors"

	appmagicparty "mcgame-server/internal/application/magicparty"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type MagicPartyRepository struct {
	db *Database
}

func NewMagicPartyRepository(db *Database) *MagicPartyRepository {
	return &MagicPartyRepository{db: db}
}

func (r *MagicPartyRepository) Load(ctx context.Context, day string, charID int64, game string) (*appmagicparty.Row, error) {
	var row appmagicparty.Row
	var state string
	err := r.db.pool.QueryRow(ctx, "select state::text, points, is_over from player.magic_party_load($1::text::date, $2, $3)", day, charID, game).Scan(&state, &row.Points, &row.Over)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to load magic party game")
	}
	row.State = []byte(state)
	return &row, nil
}

func (r *MagicPartyRepository) yes(ctx context.Context, what, query string, args ...interface{}) (ok bool, err error) {
	if err = r.db.pool.QueryRow(ctx, query, args...).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to "+what)
	}
	return ok, nil
}

func (r *MagicPartyRepository) Save(ctx context.Context, day string, charID int64, game string, state []byte) (bool, error) {
	return r.yes(ctx, "save magic party game", "select player.magic_party_save($1::text::date, $2, $3, $4::text::jsonb)", day, charID, game, string(state))
}

func (r *MagicPartyRepository) Finish(ctx context.Context, day string, charID int64, game string, points int, over bool) (bool, error) {
	return r.yes(ctx, "finish magic party game", "select player.magic_party_finish($1::text::date, $2, $3, $4, $5)", day, charID, game, points, over)
}

func (r *MagicPartyRepository) Claim(ctx context.Context, board, from string, charID int64, taken bool) (bool, error) {
	return r.yes(ctx, "claim magic party pack", "select player.magic_party_claim($1, $2::text::date, $3, $4)", board, from, charID, taken)
}

func (r *MagicPartyRepository) Board(ctx context.Context, from, to string, limit int) ([]appmagicparty.Entry, error) {
	rows, err := r.db.pool.Query(ctx, "select character_id, name, points from player.magic_party_board($1::text::date, $2::text::date, $3)", from, to, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to query magic party board")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (e appmagicparty.Entry, err error) {
		return e, row.Scan(&e.CharacterID, &e.Name, &e.Points)
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read magic party board")
	}
	return out, nil
}
