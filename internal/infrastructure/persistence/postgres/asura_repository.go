// Đấu Trường Tu La rows of one Saturday: the matches with their saved field, and the fighters with camp, score and packs taken.
package postgres

import (
	"context"
	"encoding/json"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type AsuraRepository struct {
	db *Database
}

func NewAsuraRepository(db *Database) *AsuraRepository { return &AsuraRepository{db: db} }

func (r *AsuraRepository) Open(ctx context.Context, contest string, arena int, sides map[int64]int) (ok bool, err error) {
	type seat struct {
		ID   int64 `json:"id"`
		Side int   `json:"side"`
	}
	list := make([]seat, 0, len(sides))
	for id, side := range sides {
		list = append(list, seat{id, side})
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return false, err
	}
	if err = r.db.pool.QueryRow(ctx, "select player.asura_open($1::text::date, $2, $3::text::jsonb)", contest, arena, string(raw)).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to open asura match")
	}
	return ok, nil
}

func (r *AsuraRepository) Matches(ctx context.Context, contest string) ([]appasura.Record, error) {
	rows, err := r.db.pool.Query(ctx, "select arena, coalesce(state::text, ''), winner from player.asura_list_matches($1::text::date)", contest)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to query asura matches")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appasura.Record, error) {
		var rec appasura.Record
		var state string
		if err := row.Scan(&rec.Arena, &state, &rec.Winner); err != nil || state == "" {
			return rec, err
		}
		rec.State = &domain.Saved{}
		return rec, json.Unmarshal([]byte(state), rec.State)
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read asura matches")
	}
	return out, nil
}

func (r *AsuraRepository) Fighters(ctx context.Context, contest string) ([]appasura.Fighter, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.asura_list_fighters($1::text::date)", contest)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to query asura fighters")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appasura.Fighter, error) {
		var f appasura.Fighter
		err := row.Scan(&f.CharacterID, &f.Name, &f.Arena, &f.Side, &f.Score, &f.PVP, &f.Rank, &f.ResultTaken, &f.RankTaken)
		return f, err
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read asura fighters")
	}
	return out, nil
}

func (r *AsuraRepository) Score(ctx context.Context, contest string, charID int64, points, pvp int) (ok bool, err error) {
	if err = r.db.pool.QueryRow(ctx, "select player.asura_score($1::text::date, $2, $3, $4)", contest, charID, points, pvp).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to score asura fighter")
	}
	return ok, nil
}

func (r *AsuraRepository) Save(ctx context.Context, contest string, arena int, state domain.Saved) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if _, err = r.db.pool.Exec(ctx, "select player.asura_save($1::text::date, $2, $3::text::jsonb)", contest, arena, string(raw)); err != nil {
		return pkgerrors.Wrap(err, "failed to save asura match")
	}
	return nil
}

func (r *AsuraRepository) Finish(ctx context.Context, contest string, arena, winner int, state domain.Saved) (settled int, err error) {
	raw, err := json.Marshal(state)
	if err != nil {
		return 0, err
	}
	if err = r.db.pool.QueryRow(ctx, "select player.asura_finish($1::text::date, $2, $3, $4::text::jsonb)", contest, arena, winner, string(raw)).Scan(&settled); err != nil {
		return 0, pkgerrors.Wrap(err, "failed to finish asura match")
	}
	return settled, nil
}

func (r *AsuraRepository) Claim(ctx context.Context, contest string, charID int64, byRank, taken bool) (ok bool, err error) {
	if err = r.db.pool.QueryRow(ctx, "select player.asura_claim($1::text::date, $2, $3, $4)", contest, charID, byRank, taken).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to claim asura pack")
	}
	return ok, nil
}
