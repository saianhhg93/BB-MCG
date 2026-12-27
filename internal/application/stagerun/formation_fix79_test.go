// Part A tests verifying all 22 K1a/K1b/Corridor formations build from live DB with exact K2 stats.
package stagerun

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func loadDBJSONArray(t *testing.T, query string) []json.RawMessage {
	t.Helper()
	cmd := exec.Command("docker", "exec", "supabase-db", "psql", "-U", "postgres", "-d", "postgres", "-t", "-A", "-c", query)
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("supabase-db unavailable: %v", err)
	}
	trimmed := strings.TrimSpace(string(out))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var rows []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
		t.Fatalf("unmarshal DB JSON failed: %v", err)
	}
	return rows
}

func TestBuildFormation_All22FormationsFromLiveDB(t *testing.T) {
	gm := gamedata.NewManager(nil, zap.NewNop())
	creRows := loadDBJSONArray(t, `SELECT json_agg(t) FROM (SELECT * FROM data.data_tbl_creature WHERE id IN (1272,1273,1315,1274,1275,1276,1277,1278,1284,1285,1286,1287,1288,1269,1292,1293,1294,1295,1307,1308,1309,1310,1311,1300,1301,1306,1289,1290,1304,1303,1312,1313,1316,1317,1318,1814,1816,1817,1818,1819,1846,1837,1843,1847,1840,1803,1802,1794,1795,1796,1797,1822,1821,1827,1828,1833,1834,1835,1836,2182,2183,2184,2185,2186,2187,2189,2190,2191,2192,2193,2194,2195,2205,2208,2209,2213,2214,2215,2240,2241,2242,2243,2244,2245)) t`)
	npcCreRows := loadDBJSONArray(t, `SELECT json_agg(t) FROM (SELECT * FROM data.data_tbl_npc_creature WHERE nid BETWEEN 2301 AND 2308) t`)
	if err := gm.GetCache().LoadTable(models.TableCreature, creRows); err != nil {
		t.Fatalf("load creatures: %v", err)
	}
	if err := gm.GetCache().LoadTable(models.TableNpcCreature, npcCreRows); err != nil {
		t.Fatalf("load npc_creature: %v", err)
	}
	if gm.GetCreature(1307) == nil {
		t.Fatalf("expected creature 1307 loaded from DB, got %d rows", len(creRows))
	}

	checks := []struct {
		stage   string
		floors  int
		tplID   int
		testLv  int
		dualSet map[int]bool
	}{
		{StageNineFloor, 9, 1307, 150, map[int]bool{8: true}},
		{StageTrials, 5, 1307, 150, map[int]bool{3: true, 4: true}},
		{StageCorridor, 8, 2192, 150, map[int]bool{}},
	}
	for _, ch := range checks {
		tpl := gm.GetCreature(ch.tplID)
		base := appcombat.CalculateCreatureStats(tpl, ch.testLv)
		cfg := StageBalanceConfigs[ch.stage]
		for f := 1; f <= ch.floors; f++ {
			enemies, bossNID, err := BuildFormation(gm, ch.stage, f, ch.testLv, zap.NewNop())
			if err != nil {
				t.Fatalf("%s floor %d build failed: %v", ch.stage, f, err)
			}
			if bossNID <= 0 || len(enemies) == 0 {
				t.Fatalf("%s floor %d invalid result bossNID=%d len=%d", ch.stage, f, bossNID, len(enemies))
			}
			pct := cfg.FloorPcts[f-1]
			wantFloorHP := scalePct(base.Life, pct)
			wantBossHP := wantFloorHP
			if ch.dualSet[f] {
				wantBossHP = scalePct(base.Life, pct*DualBossPct/100)
			}
			for _, e := range enemies {
				if e.BossFlag <= 0 {
					t.Fatalf("%s floor %d enemy %d (%s) has BossFlag=%d, want >0", ch.stage, f, e.ID, e.Name, e.BossFlag)
				}
				if e.BossFlag == 1 && e.Life != wantBossHP {
					t.Fatalf("%s floor %d boss %d HP=%d, want %d (pct=%d)", ch.stage, f, e.ID, e.Life, wantBossHP, pct)
				}
				if e.BossFlag == 2 {
					wantMinionHP := scalePct(wantFloorHP, MinionHPPct)
					if e.Life != wantMinionHP {
						t.Fatalf("%s floor %d minion %d HP=%d, want %d", ch.stage, f, e.ID, e.Life, wantMinionHP)
					}
					if e.Level != ch.testLv-MinionLevelDelta {
						t.Fatalf("%s floor %d minion %d lv=%d, want %d", ch.stage, f, e.ID, e.Level, ch.testLv-MinionLevelDelta)
					}
				}
			}
		}
	}

	emptyGM := gamedata.NewManager(nil, zap.NewNop())
	if _, _, err := BuildFormation(emptyGM, StageNineFloor, 1, 150, zap.NewNop()); err == nil {
		t.Fatal("expected error when creature data is missing")
	}
}
