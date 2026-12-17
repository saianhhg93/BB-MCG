// PostgreSQL repository for Phase 4 social features (brotherhood, chat mutes, safe guild search, showtime votes, inviters, gm reports).
package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"mcgame-server/internal/domain/social"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type SocialPhase4Repository struct {
	db *Database
}

func NewSocialPhase4Repository(db *Database) *SocialPhase4Repository {
	return &SocialPhase4Repository{db: db}
}

func (r *SocialPhase4Repository) CreateBrotherhood(ctx context.Context, leaderID int64, memberIDs []int64) (int64, error) {
	var id int64
	err := r.db.pool.QueryRow(ctx, "select player.create_brotherhood($1, $2::bigint[])", leaderID, memberIDs).Scan(&id)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to create brotherhood")
	}
	return id, nil
}

func (r *SocialPhase4Repository) UpdateBrotherhoodTitle(ctx context.Context, charID int64, title string) (int64, []int64, error) {
	var bid int64
	var members []int64
	err := r.db.pool.QueryRow(ctx, "select brotherhood_id, member_ids from player.update_brotherhood_title($1, $2)", charID, title).Scan(&bid, &members)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, pkgerrors.ErrNotFound
	}
	if err != nil {
		return 0, nil, pkgerrors.Wrap(err, "failed to update brotherhood title")
	}
	return bid, members, nil
}

func (r *SocialPhase4Repository) GetCharacterBrotherhood(ctx context.Context, charID int64) (*social.Brotherhood, error) {
	b := &social.Brotherhood{}
	err := r.db.pool.QueryRow(ctx, "select brotherhood_id, leader_id, title, member_ids from player.get_character_brotherhood($1)", charID).
		Scan(&b.ID, &b.LeaderID, &b.Title, &b.MemberIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to get character brotherhood")
	}
	return b, nil
}

func (r *SocialPhase4Repository) UpsertChatMute(ctx context.Context, mute *social.ChatMute) error {
	if mute == nil {
		return pkgerrors.ErrInvalidInput
	}
	var byCID sql.NullInt64
	if mute.MutedByCID > 0 {
		byCID = sql.NullInt64{Int64: mute.MutedByCID, Valid: true}
	}
	_, err := r.db.pool.Exec(ctx, "select player.upsert_chat_mute($1, $2, $3, $4::smallint, $5)",
		mute.CharacterID, byCID, mute.MutedByName, mute.Ban12Flag, mute.ExpiresAt)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert chat mute")
	}
	return nil
}

func (r *SocialPhase4Repository) GetActiveChatMute(ctx context.Context, charID int64) (*social.ChatMute, error) {
	m := &social.ChatMute{}
	var byCID sql.NullInt64
	err := r.db.pool.QueryRow(ctx, "select character_id, muted_by_cid, muted_by_name, ban12_flag, expires_at from player.get_active_chat_mute($1)", charID).
		Scan(&m.CharacterID, &byCID, &m.MutedByName, &m.Ban12Flag, &m.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to get active chat mute")
	}
	if byCID.Valid {
		m.MutedByCID = byCID.Int64
	}
	return m, nil
}

func (r *SocialPhase4Repository) DeleteChatMute(ctx context.Context, charID int64) error {
	_, err := r.db.pool.Exec(ctx, "select player.delete_chat_mute($1)", charID)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to delete chat mute")
	}
	return nil
}

func (r *SocialPhase4Repository) SearchGuildsSafe(ctx context.Context, keyword string, limit int) ([]*social.GuildSearchRow, error) {
	rows, err := r.db.pool.Query(ctx, "select id, name, leader_id, level, population, max_population, announcement, description from player.search_guilds_safe($1, $2)", keyword, limit)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to search guilds")
	}
	defer rows.Close()
	out := make([]*social.GuildSearchRow, 0)
	for rows.Next() {
		g := &social.GuildSearchRow{}
		if err := rows.Scan(&g.ID, &g.Name, &g.LeaderID, &g.Level, &g.Population, &g.MaxPopulation, &g.Announcement, &g.Description); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan guild search row")
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *SocialPhase4Repository) UpsertShowtimeVote(ctx context.Context, candidateID, count int64) error {
	_, err := r.db.pool.Exec(ctx, "select player.upsert_showtime_vote($1, $2)", candidateID, count)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert showtime vote")
	}
	return nil
}

func (r *SocialPhase4Repository) ListShowtimeVotes(ctx context.Context) ([]*social.ShowtimeEntry, error) {
	rows, err := r.db.pool.Query(ctx, "select candidate_id, area, name, picture, votes from player.list_showtime_votes()")
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list showtime votes")
	}
	defer rows.Close()
	out := make([]*social.ShowtimeEntry, 0)
	for rows.Next() {
		e := &social.ShowtimeEntry{}
		if err := rows.Scan(&e.CandidateID, &e.Area, &e.Name, &e.Picture, &e.Votes); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan showtime entry")
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *SocialPhase4Repository) SubmitSocialInviter(ctx context.Context, charID int64, serverID int, inviterCID int64, inviterName string) error {
	var inv sql.NullInt64
	if inviterCID > 0 {
		inv = sql.NullInt64{Int64: inviterCID, Valid: true}
	}
	_, err := r.db.pool.Exec(ctx, "select player.submit_social_inviter($1, $2, $3, $4)", charID, serverID, inv, inviterName)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to submit social inviter")
	}
	return nil
}

func (r *SocialPhase4Repository) CountSocialInvites(ctx context.Context, inviterCID int64) (int, error) {
	var cnt int
	err := r.db.pool.QueryRow(ctx, "select player.count_social_invites($1)", inviterCID).Scan(&cnt)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to count social invites")
	}
	return cnt, nil
}

func (r *SocialPhase4Repository) InsertGMReport(ctx context.Context, charID int64, kind string, payload json.RawMessage) (int64, error) {
	var id int64
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}
	err := r.db.pool.QueryRow(ctx, "select player.insert_gm_report($1, $2, $3::jsonb)", charID, kind, string(payload)).Scan(&id)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to insert gm report")
	}
	return id, nil
}
