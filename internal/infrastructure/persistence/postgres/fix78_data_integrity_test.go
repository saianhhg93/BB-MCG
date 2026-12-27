// FIX_78 Test #17: read-only referential integrity guard for the 5 SYS-004 boss/map/loot relations
// (PLAN_ARTIFACT_AND_BOSS_DB §1.1). Skips when MCGAME_TEST_DB_URL is unset; adds no foreign keys.
package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFIX78E_DataIntegrityFiveBossRelations(t *testing.T) {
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
			name: "data_tbl_map_creature_to_map_and_creature",
			query: `SELECT count(*) FROM data.data_tbl_map_creature mc
				WHERE NOT EXISTS (SELECT 1 FROM data.data_tbl_map m WHERE m.id = mc.mid)
				   OR NOT EXISTS (SELECT 1 FROM data.data_tbl_creature c WHERE c.id = mc.cid)`,
		},
		{
			name: "data_tbl_creature_loot_to_creature_and_item",
			query: `SELECT count(*) FROM data.data_tbl_creature_loot cl
				WHERE NOT EXISTS (SELECT 1 FROM data.data_tbl_creature c WHERE c.id = cl.cid)
				   OR (NOT EXISTS (SELECT 1 FROM data.data_tbl_item_template i WHERE i.id = cl.item_id)
				   AND NOT EXISTS (SELECT 1 FROM data.data_tbl_equipt_template e WHERE e.id = cl.item_id))`,
		},
		{
			name: "data_tbl_npc_creature_to_npc_and_creature",
			query: `SELECT count(*) FROM data.data_tbl_npc_creature nc
				WHERE NOT EXISTS (SELECT 1 FROM data.data_tbl_npc n WHERE n.id = nc.nid)
				   OR NOT EXISTS (SELECT 1 FROM data.data_tbl_creature c WHERE c.id = nc.cid)`,
		},
		{
			name: "data_tbl_boss_loot_to_boss_and_item",
			query: `SELECT count(*) FROM data.data_tbl_boss_loot bl
				WHERE NOT EXISTS (SELECT 1 FROM data.data_tbl_npc n WHERE n.id = bl.boss_nid)
				   OR (NOT EXISTS (SELECT 1 FROM data.data_tbl_item_template i WHERE i.id = bl.item_id)
				   AND NOT EXISTS (SELECT 1 FROM data.data_tbl_equipt_template e WHERE e.id = bl.item_id))`,
		},
		{
			name: "data_tbl_schedule_boss_to_npc_and_nonzero_map",
			query: `SELECT count(*) FROM data.data_tbl_schedule_boss sb
				WHERE NOT EXISTS (SELECT 1 FROM data.data_tbl_npc n WHERE n.id = sb.nid)
				   OR (sb.map_id <> 0 AND NOT EXISTS (SELECT 1 FROM data.data_tbl_map m WHERE m.id = sb.map_id))`,
		},
	}

	for _, tc := range checks {
		var broken int64
		if err := pool.QueryRow(ctx, tc.query).Scan(&broken); err != nil {
			t.Fatalf("%s query failed: %v", tc.name, err)
		}
		if broken != 0 {
			t.Fatalf("%s found %d broken rows", tc.name, broken)
		}
	}
}
