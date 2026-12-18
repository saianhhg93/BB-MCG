// PostgreSQL ranking repository backed by player.list_character_rankings.
package postgres

import (
	"context"
	"fmt"
)

type CharacterRankRow struct {
	Rank        int
	CharacterID int64
	Name        string
	GuildName   string
	Score       int64
}

type RankingRepository struct {
	db *Database
}

func NewRankingRepository(db *Database) *RankingRepository {
	return &RankingRepository{db: db}
}

func (r *RankingRepository) ListCharacterRankings(ctx context.Context, category string, limit int) ([]CharacterRankRow, error) {
	rows, err := r.db.pool.Query(ctx, "select rank, character_id, name, guild_name, score from player.list_character_rankings($1, $2)", category, limit)
	if err != nil {
		return nil, fmt.Errorf("list_character_rankings failed: %w", err)
	}
	defer rows.Close()

	var out []CharacterRankRow
	for rows.Next() {
		var row CharacterRankRow
		if scanErr := rows.Scan(&row.Rank, &row.CharacterID, &row.Name, &row.GuildName, &row.Score); scanErr != nil {
			return nil, fmt.Errorf("scan ranking row failed: %w", scanErr)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
