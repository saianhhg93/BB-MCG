// FIX_121 DB integrity guard ensuring every type 1, 2, 4 quest with a start NPC has a verified source
// or start grant for every kind=1, type=29 required item, unless explicitly exempted below.
// Skips when MCGAME_TEST_DB_URL is unset.
//
// Exemptions:
//   - Code start grants (h/quest/start_grants.go): 3349 (1748,1746,1744), 3710 (1909,1905), 4608 (2099,2106),
//     and 1803-1810 (180, granted 8x by parent quest 1802).
//   - Code gameplay sources: 1951 (3791, h/npc/quest_quiz.go),
//     5048 (2489,2490) and 5396 (2481,2482) (app/farm/service.go).
//   - CHUA RO (not granted per K3): 1334 (1010), 1816 (182), 5032 (2824, type 550).
//   - FIX_122: 5048 (2368) is caught in level 7 schools (h/npc/fishing_quest_catch.go);
//     126-129 (587-590) get their parcels from quest 125 (h/quest/start_grants.go).
package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFix121_QuestStartGrantsIntegrity(t *testing.T) {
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

	type pair struct {
		qid    int
		itemID int
	}
	allowed := map[pair]string{
		{3349, 1748}: "code start_grants multi-item",
		{3349, 1746}: "code start_grants multi-item",
		{3349, 1744}: "code start_grants multi-item",
		{3710, 1909}: "code start_grants multi-item",
		{3710, 1905}: "code start_grants multi-item",
		{4608, 2099}: "code start_grants multi-item",
		{4608, 2106}: "code start_grants multi-item",
		{1803, 180}:  "granted 8x by parent quest 1802",
		{1804, 180}:  "granted 8x by parent quest 1802",
		{1805, 180}:  "granted 8x by parent quest 1802",
		{1806, 180}:  "granted 8x by parent quest 1802",
		{1807, 180}:  "granted 8x by parent quest 1802",
		{1808, 180}:  "granted 8x by parent quest 1802",
		{1809, 180}:  "granted 8x by parent quest 1802",
		{1810, 180}:  "granted 8x by parent quest 1802",
		{1951, 3791}: "code source h/npc/quest_quiz.go",
		{5048, 2489}: "code source app/farm/service.go",
		{5048, 2490}: "code source app/farm/service.go",
		{5396, 2481}: "code source app/farm/service.go",
		{5396, 2482}: "code source app/farm/service.go",
		{1334, 1010}: "CHUA RO",
		{1816, 182}:  "CHUA RO",
		{5032, 2824}: "CHUA RO type 550",
		{126, 587}:   "granted by quest 125",
		{5048, 2368}: "code source h/npc/fishing_quest_catch.go",
		{127, 588}:   "granted by quest 125",
		{128, 589}:   "granted by quest 125",
		{129, 590}:   "granted by quest 125",
	}

	const query = `
SELECT q.id, r.item_id::int
FROM data.data_tbl_quest q
JOIN data.data_tbl_quest_require r ON r.qid = q.id
WHERE q.type IN (1, 2, 4)
  AND q.start_npc > 0
  AND r.kind = 1
  AND r.type = 29
  AND (q.start_grant_item IS NULL OR q.start_grant_item <> r.item_id::int)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_creature_loot cl WHERE cl.item_id::int = r.item_id::int AND cl.type = 29)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_boss_loot bl WHERE bl.item_id::int = r.item_id::int)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_shop_slot ss WHERE ss.item_id::int = r.item_id::int AND ss.type = 29 AND ss.is_enabled = true)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_item_award ia WHERE ia.award_id::int = r.item_id::int AND ia.type = 29)
  AND NOT EXISTS (SELECT 1 FROM data.data_tbl_quest_award qa WHERE qa.item_id::int = r.item_id::int AND qa.type = 29)
ORDER BY q.id, r.item_id`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}
	defer rows.Close()

	var unexpected []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.qid, &p.itemID); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		if _, ok := allowed[p]; !ok {
			unexpected = append(unexpected, p)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows error: %v", err)
	}
	if len(unexpected) > 0 {
		t.Fatalf("found %d uncovered (quest_id, item_id) pairs without grant or exemption: %v", len(unexpected), unexpected)
	}
}
