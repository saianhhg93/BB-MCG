// Bang Hội Chiến rows of one Friday: sign-ups, pairs, fighters with their action points, chests and prizes already claimed.
package postgres

import (
	"context"
	"errors"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type GuildWarEventRepository struct {
	db *Database
}

func NewGuildWarEventRepository(db *Database) *GuildWarEventRepository {
	return &GuildWarEventRepository{db: db}
}

func guildWarValue[T any](ctx context.Context, r *GuildWarEventRepository, message, query string, args ...any) (T, error) {
	var out T
	if err := r.db.pool.QueryRow(ctx, query, args...).Scan(&out); err != nil {
		return out, pkgerrors.Wrap(err, message)
	}
	return out, nil
}

func guildWarRows[T any](ctx context.Context, r *GuildWarEventRepository, message string, scan func(pgx.CollectableRow) (T, error), query string, args ...any) ([]T, error) {
	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, pkgerrors.Wrap(err, message)
	}
	out, err := pgx.CollectRows(rows, scan)
	if err != nil {
		return nil, pkgerrors.Wrap(err, message)
	}
	return out, nil
}

func (r *GuildWarEventRepository) exec(ctx context.Context, message, query string, args ...any) error {
	if _, err := r.db.pool.Exec(ctx, query, args...); err != nil {
		return pkgerrors.Wrap(err, message)
	}
	return nil
}

func (r *GuildWarEventRepository) Register(ctx context.Context, war string, charID int64, minLevel int, minFunds, fee int64) (string, error) {
	return guildWarValue[string](ctx, r, "failed to sign up for guild war", "select player.guild_war_register($1::text::date, $2, $3, $4, $5)", war, charID, minLevel, minFunds, fee)
}

func (r *GuildWarEventRepository) Draw(ctx context.Context, war string, maxGuilds int, channels []int) (int, error) {
	return guildWarValue[int](ctx, r, "failed to draw guild war", "select player.guild_war_draw($1::text::date, $2, $3::int[])", war, maxGuilds, channels)
}

func (r *GuildWarEventRepository) Registrations(ctx context.Context, war string) ([]appguildwar.Registration, error) {
	return guildWarRows(ctx, r, "failed to list guild war sign-ups", func(row pgx.CollectableRow) (appguildwar.Registration, error) {
		var g appguildwar.Registration
		err := row.Scan(&g.GuildID, &g.Name, &g.Level, &g.Status)
		return g, err
	}, "select guild_id, name, level, status from player.guild_war_list_registrations($1::text::date)", war)
}

func (r *GuildWarEventRepository) Matches(ctx context.Context, war string) ([]appguildwar.Match, error) {
	return guildWarRows(ctx, r, "failed to list guild war matches", func(row pgx.CollectableRow) (appguildwar.Match, error) {
		var m appguildwar.Match
		err := row.Scan(&m.Slot, &m.ChannelID, &m.Guilds[0], &m.Guilds[1], &m.Names[0], &m.Names[1], &m.State, &m.Winner)
		return m, err
	}, `select slot, channel_id, guild_a, guild_b, name_a, name_b, state, coalesce(winner, 0) from player.guild_war_list_matches($1::text::date)`, war)
}

func scanGuildWarFighter(row pgx.CollectableRow) (appguildwar.Fighter, error) {
	var f appguildwar.Fighter
	err := row.Scan(&f.CharacterID, &f.GuildID, &f.Slot, &f.Points, &f.State, &f.Chests, &f.Claimed)
	return f, err
}

func (r *GuildWarEventRepository) Fighters(ctx context.Context, war string) ([]appguildwar.Fighter, error) {
	return guildWarRows(ctx, r, "failed to list guild war fighters", scanGuildWarFighter,
		"select character_id, guild_id, slot, points, state, chests, claimed_at is not null from player.guild_war_list_fighters($1::text::date)", war)
}

func (r *GuildWarEventRepository) Enter(ctx context.Context, war string, charID int64) (bool, error) {
	return guildWarValue[bool](ctx, r, "failed to enter guild war", "select player.guild_war_enter($1::text::date, $2)", war, charID)
}

func (r *GuildWarEventRepository) Spend(ctx context.Context, war string, charIDs []int64, points int) ([]appguildwar.Fighter, error) {
	return guildWarRows(ctx, r, "failed to spend guild war points", scanGuildWarFighter,
		"select character_id, guild_id, slot, points, state, chests, claimed_at is not null from player.guild_war_spend($1::text::date, $2, $3)", war, charIDs, points)
}

func (r *GuildWarEventRepository) Quit(ctx context.Context, war string, charID int64, state string) (bool, error) {
	return guildWarValue[bool](ctx, r, "failed to leave guild war", "select player.guild_war_quit($1::text::date, $2, $3)", war, charID, state)
}

func (r *GuildWarEventRepository) Settle(ctx context.Context, war string, slot int, winner, seconds, expPerLevel int64) (bool, error) {
	return guildWarValue[bool](ctx, r, "failed to settle guild war", "select player.guild_war_settle($1::text::date, $2, $3, $4, $5)", war, slot, winner, seconds, expPerLevel)
}

func (r *GuildWarEventRepository) TakeChest(ctx context.Context, war string, charID int64, limit int) (bool, error) {
	return guildWarValue[bool](ctx, r, "failed to take guild war chest", "select player.guild_war_take_chest($1::text::date, $2, $3)", war, charID, limit)
}

func (r *GuildWarEventRepository) ReturnChest(ctx context.Context, war string, charID int64) error {
	return r.exec(ctx, "failed to return guild war chest", "select player.guild_war_return_chest($1::text::date, $2)", war, charID)
}

func (r *GuildWarEventRepository) Claim(ctx context.Context, war string, charID int64) (bool, error) {
	return guildWarValue[bool](ctx, r, "failed to claim guild war consolation", "select player.guild_war_claim($1::text::date, $2)", war, charID)
}

func (r *GuildWarEventRepository) Unclaim(ctx context.Context, war string, charID int64) error {
	return r.exec(ctx, "failed to reopen guild war consolation", "select player.guild_war_unclaim($1::text::date, $2)", war, charID)
}

func (r *GuildWarEventRepository) Champion(ctx context.Context, month string) (int64, int, error) {
	var guildID int64
	var wins int
	err := r.db.pool.QueryRow(ctx, "select guild_id, wins from player.guild_war_champion($1::text::date)", month).Scan(&guildID, &wins)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, pkgerrors.Wrap(err, "failed to read guild war champion")
	}
	return guildID, wins, nil
}

func (r *GuildWarEventRepository) ClaimTitle(ctx context.Context, month string, charID, guildID int64, joinedBefore time.Time) (string, error) {
	return guildWarValue[string](ctx, r, "failed to claim guild war title", "select player.guild_war_claim_title($1::text::date, $2, $3, $4)", month, charID, guildID, joinedBefore)
}

func (r *GuildWarEventRepository) UnclaimTitle(ctx context.Context, month string, charID int64) error {
	return r.exec(ctx, "failed to reopen guild war title", "select player.guild_war_unclaim_title($1::text::date, $2)", month, charID)
}

func (r *GuildWarEventRepository) GrantTimedTitle(ctx context.Context, charID int64, titleID int, expiresAt time.Time) error {
	return r.exec(ctx, "failed to grant guild war title", "select player.grant_timed_title($1, $2, $3)", charID, titleID, expiresAt)
}
