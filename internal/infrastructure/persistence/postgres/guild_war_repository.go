// PostgreSQL repository for guild war rankings backed by player.guild_war_ranks.
package postgres

import (
	"context"
	"fmt"

	domainguild "mcgame-server/internal/domain/guild"
)

type GuildWarRepository struct {
	db *Database
}

func NewGuildWarRepository(db *Database) *GuildWarRepository {
	return &GuildWarRepository{db: db}
}

func (r *GuildWarRepository) ListRanks(ctx context.Context, limit int) ([]*domainguild.WarRankEntry, error) {
	if r == nil || r.db == nil || r.db.pool == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.pool.Query(ctx, "select gid, guild_name, level, leader_name, total_time, win_num from player.list_guild_war_ranks($1)", limit)
	if err != nil {
		return nil, fmt.Errorf("list_guild_war_ranks failed: %w", err)
	}
	defer rows.Close()

	out := make([]*domainguild.WarRankEntry, 0, limit)
	for rows.Next() {
		entry := &domainguild.WarRankEntry{}
		if scanErr := rows.Scan(&entry.GuildID, &entry.GuildName, &entry.Level, &entry.LeaderName, &entry.TotalTime, &entry.WinNum); scanErr != nil {
			return nil, fmt.Errorf("scan guild war rank failed: %w", scanErr)
		}
		out = append(out, entry)
	}
	return out, rows.Err()
}

func (r *GuildWarRepository) RecordResult(ctx context.Context, guildID int64, guildName string, level int, leaderName string, durationSec int64, won bool) error {
	if r == nil || r.db == nil || r.db.pool == nil {
		return nil
	}
	_, err := r.db.pool.Exec(ctx, "select player.record_guild_war_result($1, $2, $3, $4, $5, $6)", guildID, guildName, level, leaderName, durationSec, won)
	if err != nil {
		return fmt.Errorf("record_guild_war_result failed: %w", err)
	}
	return nil
}
