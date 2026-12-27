// FIX_84 E2: read-only referential integrity guard ensuring no orphan quest require/award/pre rows remain.
// Skips when MCGAME_TEST_DB_URL is unset.
package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFIX84E_QuestDataIntegrityNoOrphans(t *testing.T) {
	dbURL := os.Getenv("MCGAME_TEST_DB_URL")
	if dbURL == "" {
		t.Skip("MCGAME_TEST_DB_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	defer pool.Close()

	checks := []struct {
		name  string
		query string
	}{
		{
			name: "data_tbl_quest_require_to_quest",
			query: `SELECT count(*) FROM data.data_tbl_quest_require r
				WHERE r.qid IS NULL OR NOT EXISTS (SELECT 1 FROM data.data_tbl_quest q WHERE q.id = r.qid)`,
		},
		{
			name: "data_tbl_quest_award_to_quest",
			query: `SELECT count(*) FROM data.data_tbl_quest_award a
				WHERE a.qid IS NULL OR NOT EXISTS (SELECT 1 FROM data.data_tbl_quest q WHERE q.id = a.qid)`,
		},
		{
			name: "data_tbl_quest_pre_to_quest",
			query: `SELECT count(*) FROM data.data_tbl_quest_pre p
				WHERE p.qid IS NULL OR NOT EXISTS (SELECT 1 FROM data.data_tbl_quest q WHERE q.id = p.qid)`,
		},
	}

	for _, tc := range checks {
		var broken int64
		if err := pool.QueryRow(ctx, tc.query).Scan(&broken); err != nil {
			t.Fatalf("%s query failed: %v", tc.name, err)
		}
		if broken != 0 {
			t.Fatalf("%s found %d orphan rows", tc.name, broken)
		}
	}
}
