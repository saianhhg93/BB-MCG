// FIX_80A Part E3: computes real-DB Desert Treasure M35 before/after stats table for all 7 encounter types.
package postgres

import (
	"context"
	"fmt"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
)

func TestDesertTreasureE3_RealDBStatsTable(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()
	rows, err := pool.Query(ctx, `
		SELECT nc.nid, nc.cid, nc.level, count(*) AS cnt,
		       c.name, c.life, c.grow_base,
		       c.att_strength, c.att_agility, c.att_stamina, c.att_intelligence, c.att_energy,
		       c.apt_strength, c.apt_agility, c.apt_stamina, c.apt_intelligence, c.apt_energy
		FROM data.data_tbl_npc_creature nc
		JOIN data.data_tbl_creature c ON c.id = nc.cid
		WHERE nc.nid IN (684,685,686,687,688,689,898)
		GROUP BY nc.nid, nc.cid, nc.level, c.name, c.life, c.grow_base,
		         c.att_strength, c.att_agility, c.att_stamina, c.att_intelligence, c.att_energy,
		         c.apt_strength, c.apt_agility, c.apt_stamina, c.apt_intelligence, c.apt_energy
		ORDER BY nc.nid, nc.cid
	`)
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}
	defer rows.Close()

	t.Log("| NPC | CID | Tên quái | Cấp | SL | HP (trước→sau) | Công (trước→sau) | Công phép (trước→sau) | Thủ (trước→sau) | Thủ phép (trước→sau) |")
	t.Log("|---|---|---|---:|---:|---:|---:|---:|---:|---:|")
	count := 0
	for rows.Next() {
		var nid, cid, lv, cnt int
		var c models.CreatureTemplate
		if err := rows.Scan(
			&nid, &cid, &lv, &cnt,
			&c.Name, &c.Life, &c.GrowBase,
			&c.AttStrength, &c.AttAgility, &c.AttStamina, &c.AttIntelligence, &c.AttEnergy,
			&c.AptStrength, &c.AptAgility, &c.AptStamina, &c.AptIntelligence, &c.AptEnergy,
		); err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		c.ID = int64(cid)
		raw := appcombat.CalculateCreatureStats(&c, lv)
		raw.ID = cid
		scaled := dungeonrun.ApplyDesertTreasureM35(nid, []appcombat.NPCTemplateData{raw})[0]
		t.Log(fmt.Sprintf("| %d | %d | %s | %d | %d | %d → %d | %d → %d | %d → %d | %d → %d | %d → %d |",
			nid, cid, c.Name, lv, cnt,
			raw.Life, scaled.Life,
			raw.Attack, scaled.Attack,
			raw.MagicAttack, scaled.MagicAttack,
			raw.Defense, scaled.Defense,
			raw.MagicDefense, scaled.MagicDefense))
		count++
	}
	if count == 0 {
		t.Fatal("expected Desert Treasure creature rows in DB")
	}
}
