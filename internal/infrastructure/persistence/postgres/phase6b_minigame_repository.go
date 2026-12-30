// PostgreSQL repository for Phase 6B mini-game seasonal rankings and GM quiz tickets.
package postgres

import (
	"context"

	pkgerrors "mcgame-server/pkg/errors"
)

type MinigameRankRow struct {
	Rank        int
	CharacterID int64
	CharName    string
	ClassID     int
	Score       int
}

type QuizTicketRow struct {
	ID         int64
	Title      string
	Contact    string
	Content    string
	SubmitTime string
	Reply      string
	HandleTime string
	State      int
}

type Phase6BMinigameRepository struct {
	db *Database
}

func NewPhase6BMinigameRepository(db *Database) *Phase6BMinigameRepository {
	return &Phase6BMinigameRepository{db: db}
}

func (r *Phase6BMinigameRepository) UpsertRanking(ctx context.Context, gameKey, seasonKey string, charID int64, charName string, classID, score int) error {
	if r == nil || r.db == nil {
		return nil
	}
	_, err := r.db.pool.Exec(
		ctx,
		"select player.upsert_minigame_ranking($1, $2, $3, $4, $5, $6)",
		gameKey,
		seasonKey,
		charID,
		charName,
		classID,
		score,
	)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert minigame ranking")
	}
	return nil
}

func (r *Phase6BMinigameRepository) ListRanks(ctx context.Context, gameKey, seasonKey string, limit int) ([]MinigameRankRow, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	rows, err := r.db.pool.Query(
		ctx,
		"select character_id, char_name, class_id, score from player.list_minigame_ranks($1, $2, $3)",
		gameKey,
		seasonKey,
		limit,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list minigame ranks")
	}
	defer rows.Close()

	var list []MinigameRankRow
	for rows.Next() {
		var row MinigameRankRow
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.ClassID, &row.Score); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan minigame rank")
		}
		row.Rank = len(list) + 1
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase6BMinigameRepository) ClaimRankAward(ctx context.Context, gameKey, seasonKey string, charID int64) (bool, int, int, error) {
	if r == nil || r.db == nil {
		return false, 0, 0, nil
	}
	var claimed bool
	var rankPos, bestScore int
	err := r.db.pool.QueryRow(
		ctx,
		"select claimed, rank_pos, best_score from player.claim_minigame_rank_award($1, $2, $3)",
		gameKey,
		seasonKey,
		charID,
	).Scan(&claimed, &rankPos, &bestScore)
	if err != nil {
		return false, 0, 0, pkgerrors.Wrap(err, "failed to claim minigame rank award")
	}
	return claimed, rankPos, bestScore, nil
}

func (r *Phase6BMinigameRepository) ReleaseRankAward(ctx context.Context, gameKey, seasonKey string, charID int64) error {
	return releaseAward(ctx, r.db, "select player.release_minigame_rank_award($1, $2, $3)", gameKey, seasonKey, charID)
}

func (r *Phase6BMinigameRepository) UpsertQuizTicket(ctx context.Context, id, charID int64, title, contact, content, submitTime string) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	var outID int64
	err := r.db.pool.QueryRow(
		ctx,
		"select player.upsert_quiz_ticket($1, $2, $3, $4, $5, $6)",
		id,
		charID,
		title,
		contact,
		content,
		submitTime,
	).Scan(&outID)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to upsert quiz ticket")
	}
	return outID, nil
}

func (r *Phase6BMinigameRepository) ListQuizTickets(ctx context.Context, charID int64, state int) ([]QuizTicketRow, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	rows, err := r.db.pool.Query(
		ctx,
		"select id, title, contact, content, submit_time, reply, handle_time, state from player.list_quiz_tickets($1, $2)",
		charID,
		state,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list quiz tickets")
	}
	defer rows.Close()

	var list []QuizTicketRow
	for rows.Next() {
		var row QuizTicketRow
		if scanErr := rows.Scan(&row.ID, &row.Title, &row.Contact, &row.Content, &row.SubmitTime, &row.Reply, &row.HandleTime, &row.State); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan quiz ticket")
		}
		list = append(list, row)
	}
	return list, rows.Err()
}
