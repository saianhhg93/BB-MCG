// FIX_122 DB guard: every item that a type 1, 2, 4 quest wants before it can be accepted has a source, and quest
// 1189 asks for no more seals than quest 1188 pays. Skips when MCGAME_TEST_DB_URL is unset.
// Code start grants (h/quest/start_grants.go): quest 125 gives 587-591, quest 1802 gives 180.
package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFix122_PrerequisiteItemsHaveASource(t *testing.T) {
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

	var missing []int32
	if err := pool.QueryRow(ctx, `
SELECT coalesce(array_agg(DISTINCT p.qid::int), '{}')
FROM data.data_tbl_quest_pre p
JOIN data.data_tbl_quest q ON q.id = p.qid
WHERE p.kind = 1 AND p.type = 29 AND p.item_id > 0 AND q.type IN (1, 2, 4) AND q.start_npc > 0
  AND p.item_id NOT IN (180, 587, 588, 589, 590, 591)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_quest g WHERE g.start_grant_item = p.item_id)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_creature_loot c WHERE c.item_id = p.item_id AND c.type = 29)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_quest_award a WHERE a.item_id = p.item_id AND a.type = 29)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_item_award a WHERE a.award_id = p.item_id AND a.type = 29)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_shop_slot s WHERE s.item_id = p.item_id AND s.type = 29)`).Scan(&missing); err != nil {
		t.Fatalf("query failed: %v", err)
	}
	if len(missing) > 0 {
		t.Fatalf("quests whose prerequisite item has no source: %v", missing)
	}

	var pays, prerequisite, required int
	if err := pool.QueryRow(ctx, `
SELECT (SELECT num::int FROM data.data_tbl_quest_award WHERE qid = 1188 AND item_id = 923),
       (SELECT num::int FROM data.data_tbl_quest_pre WHERE qid = 1189 AND item_id = 923),
       (SELECT num::int FROM data.data_tbl_quest_require WHERE qid = 1189 AND item_id = 923)`).Scan(&pays, &prerequisite, &required); err != nil {
		t.Fatalf("seal query failed: %v", err)
	}
	if prerequisite > pays || required > pays {
		t.Fatalf("quest 1188 pays %d seals, quest 1189 wants %d to start and %d to finish", pays, prerequisite, required)
	}
}
