// Viễn Chinh Vô Ưu rows of one event week: who holds which fort since when, battle points per area, and awards already claimed.
package postgres

import (
	"context"
	"encoding/json"
	"time"

	appexpedition "mcgame-server/internal/application/expedition"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type ExpeditionRepository struct {
	db *Database
}

func NewExpeditionRepository(db *Database) *ExpeditionRepository {
	return &ExpeditionRepository{db: db}
}

func wrapExpedition(err error, message string) error {
	if err == nil {
		return nil
	}
	return pkgerrors.Wrap(err, message)
}

func (r *ExpeditionRepository) flag(ctx context.Context, message, query string, args ...any) (bool, error) {
	var ok bool
	err := r.db.pool.QueryRow(ctx, query, args...).Scan(&ok)
	return ok, wrapExpedition(err, message)
}

func (r *ExpeditionRepository) Holds(ctx context.Context, event string) ([]appexpedition.Hold, error) {
	rows, err := r.db.pool.Query(ctx, `select area, fort, character_id, name, level, icon_code, leader, "first", taken_at, left_at
		from player.expedition_list_holds($1::text::date)`, event)
	if err != nil {
		return nil, wrapExpedition(err, "failed to list expedition forts")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appexpedition.Hold, error) {
		var h appexpedition.Hold
		err := row.Scan(&h.Area, &h.Fort, &h.CharID, &h.Name, &h.Level, &h.IconCode, &h.Leader, &h.First, &h.TakenAt, &h.LeftAt)
		return h, err
	})
	return out, wrapExpedition(err, "failed to read expedition forts")
}

func (r *ExpeditionRepository) Capture(ctx context.Context, event string, area, fort int, members []appexpedition.Hold, at time.Time) (bool, error) {
	type member struct {
		CharacterID int64  `json:"character_id"`
		Name        string `json:"name"`
		Level       int    `json:"level"`
		IconCode    int64  `json:"icon_code"`
		Leader      bool   `json:"leader"`
	}
	list := make([]member, 0, len(members))
	for _, m := range members {
		list = append(list, member{m.CharID, m.Name, m.Level, m.IconCode, m.Leader})
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return false, wrapExpedition(err, "failed to encode expedition team")
	}
	return r.flag(ctx, "failed to capture expedition fort", "select player.expedition_capture($1::text::date, $2, $3, $4::text::jsonb, $5)", event, area, fort, string(raw), at)
}

func (r *ExpeditionRepository) GiveUp(ctx context.Context, event string, area, fort int, charID int64, at time.Time) (bool, error) {
	return r.flag(ctx, "failed to give up expedition fort", "select player.expedition_give_up($1::text::date, $2, $3, $4, $5)", event, area, fort, charID, at)
}

func (r *ExpeditionRepository) AddScore(ctx context.Context, event string, area int, charIDs []int64, won bool) error {
	_, err := r.db.pool.Exec(ctx, "select player.expedition_add_score($1::text::date, $2, $3, $4)", event, area, charIDs, won)
	return wrapExpedition(err, "failed to add expedition points")
}

func (r *ExpeditionRepository) Scores(ctx context.Context, event string, charID int64) ([]appexpedition.Score, error) {
	rows, err := r.db.pool.Query(ctx, "select area, wins, losses from player.expedition_list_scores($1::text::date, $2)", event, charID)
	if err != nil {
		return nil, wrapExpedition(err, "failed to list expedition points")
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (appexpedition.Score, error) {
		var s appexpedition.Score
		err := row.Scan(&s.Area, &s.Wins, &s.Losses)
		return s, err
	})
	return out, wrapExpedition(err, "failed to read expedition points")
}

func (r *ExpeditionRepository) Claim(ctx context.Context, event string, charID int64, kind string) (bool, error) {
	return r.flag(ctx, "failed to claim expedition award", "select player.expedition_claim($1::text::date, $2, $3)", event, charID, kind)
}

func (r *ExpeditionRepository) Unclaim(ctx context.Context, event string, charID int64, kind string) error {
	_, err := r.db.pool.Exec(ctx, "select player.expedition_unclaim($1::text::date, $2, $3)", event, charID, kind)
	return wrapExpedition(err, "failed to reopen expedition award")
}
