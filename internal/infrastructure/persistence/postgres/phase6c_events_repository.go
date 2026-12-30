// PostgreSQL repository for Phase 6C Flop Pass rankings, wishes, broadcast logs, and WaWa global limits.
package postgres

import (
	"context"

	pkgerrors "mcgame-server/pkg/errors"
)

type FlopRankRow struct {
	Rank        int
	CharacterID int64
	CharName    string
	ClearCount  int
}

type EventWishRow struct {
	ID          int64
	Kind        string
	CharacterID int64
	SName       string
	RName       string
	Words       string
	Color       int64
}

type EventBroadcastRow struct {
	ID          int64
	Kind        string
	CharacterID int64
	CharName    string
	TI          int
	II          int
	N           int
	Q           int
	P           int
	CL          int
}

type Phase6CEventsRepository struct {
	db *Database
}

func NewPhase6CEventsRepository(db *Database) *Phase6CEventsRepository {
	return &Phase6CEventsRepository{db: db}
}

func (r *Phase6CEventsRepository) UpsertFlopPassRanking(ctx context.Context, seasonKey string, charID int64, charName string, clearCount int) error {
	if r == nil || r.db == nil {
		return nil
	}
	_, err := r.db.pool.Exec(ctx, "select player.upsert_flop_pass_ranking($1, $2, $3, $4)", seasonKey, charID, charName, clearCount)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert flop pass ranking")
	}
	return nil
}

func (r *Phase6CEventsRepository) ListFlopPassRanks(ctx context.Context, seasonKey string, limit int) ([]FlopRankRow, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	rows, err := r.db.pool.Query(ctx, "select character_id, char_name, clear_count from player.list_flop_pass_ranks($1, $2)", seasonKey, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list flop pass ranks")
	}
	defer rows.Close()

	var list []FlopRankRow
	for rows.Next() {
		var row FlopRankRow
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.ClearCount); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan flop pass rank")
		}
		row.Rank = len(list) + 1
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase6CEventsRepository) ClaimFlopPassRankAward(ctx context.Context, seasonKey string, charID int64) (bool, int, error) {
	if r == nil || r.db == nil {
		return false, 0, nil
	}
	var claimed bool
	var rankPos int
	err := r.db.pool.QueryRow(ctx, "select claimed, rank_pos from player.claim_flop_pass_rank_award($1, $2)", seasonKey, charID).Scan(&claimed, &rankPos)
	if err != nil {
		return false, 0, pkgerrors.Wrap(err, "failed to claim flop pass rank award")
	}
	return claimed, rankPos, nil
}

func (r *Phase6CEventsRepository) ReleaseFlopPassRankAward(ctx context.Context, seasonKey string, charID int64) error {
	return releaseAward(ctx, r.db, "select player.release_flop_pass_rank_award($1, $2)", seasonKey, charID)
}

func (r *Phase6CEventsRepository) AddEventWish(ctx context.Context, kind string, charID int64, sname, rname, words string, color int64) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	var id int64
	err := r.db.pool.QueryRow(ctx, "select player.add_event_wish($1, $2, $3, $4, $5, $6)", kind, charID, sname, rname, words, color).Scan(&id)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to add event wish")
	}
	return id, nil
}

func (r *Phase6CEventsRepository) ListEventWishes(ctx context.Context, kind string, limit int) ([]EventWishRow, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	rows, err := r.db.pool.Query(ctx, "select id, kind, character_id, sname, rname, words, color from player.list_event_wishes($1, $2)", kind, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list event wishes")
	}
	defer rows.Close()

	var list []EventWishRow
	for rows.Next() {
		var row EventWishRow
		if scanErr := rows.Scan(&row.ID, &row.Kind, &row.CharacterID, &row.SName, &row.RName, &row.Words, &row.Color); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan event wish")
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase6CEventsRepository) AddEventBroadcast(ctx context.Context, kind string, charID int64, charName string, ti, ii, n, q, p, cl int) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	var id int64
	err := r.db.pool.QueryRow(ctx, "select player.add_event_broadcast($1, $2, $3, $4, $5, $6, $7, $8, $9)", kind, charID, charName, ti, ii, n, q, p, cl).Scan(&id)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to add event broadcast")
	}
	return id, nil
}

func (r *Phase6CEventsRepository) ListEventBroadcasts(ctx context.Context, kind string, limit int) ([]EventBroadcastRow, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	rows, err := r.db.pool.Query(ctx, "select id, kind, character_id, char_name, ti, ii, n, q, p, cl from player.list_event_broadcasts($1, $2)", kind, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list event broadcasts")
	}
	defer rows.Close()

	var list []EventBroadcastRow
	for rows.Next() {
		var row EventBroadcastRow
		if scanErr := rows.Scan(&row.ID, &row.Kind, &row.CharacterID, &row.CharName, &row.TI, &row.II, &row.N, &row.Q, &row.P, &row.CL); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan event broadcast")
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase6CEventsRepository) IncrementWaWaLimit(ctx context.Context, itemID int) (int, error) {
	if r == nil || r.db == nil {
		return 1, nil
	}
	var used int
	err := r.db.pool.QueryRow(ctx, "select player.increment_wawa_limit($1)", itemID).Scan(&used)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to increment wawa limit")
	}
	return used, nil
}

func (r *Phase6CEventsRepository) ListWaWaLimits(ctx context.Context) (map[int]int, error) {
	out := map[int]int{}
	if r == nil || r.db == nil {
		return out, nil
	}
	rows, err := r.db.pool.Query(ctx, "select item_id, used_count from player.list_wawa_limits()")
	if err != nil {
		return out, pkgerrors.Wrap(err, "failed to list wawa limits")
	}
	defer rows.Close()

	for rows.Next() {
		var itemID, used int
		if scanErr := rows.Scan(&itemID, &used); scanErr != nil {
			return out, pkgerrors.Wrap(scanErr, "failed to scan wawa limit")
		}
		out[itemID] = used
	}
	return out, rows.Err()
}
