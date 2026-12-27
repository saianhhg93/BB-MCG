// FIX_80B part E against the compose database: M36 stats of every new battle, seed rows, and daily reward bindings.
package postgres

import (
	"context"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
)

const fix80bPlayerLevel = 80

func TestFix80B_RealDBStatsTable(t *testing.T) {
	pool := openFix80ATestPool(t)
	seen := map[int]bool{}
	var npcIDs []int
	for _, spec := range dungeonrun.AllSpecs() {
		if spec.Key == dungeonrun.DesertTreasureKey {
			continue
		}
		for npcID, rule := range spec.Battles {
			if rule.Rank != dungeonrun.RankFromData {
				continue
			}
			npcIDs = append(npcIDs, npcID)
		}
	}
	rows, err := pool.Query(context.Background(), `
		SELECT nc.nid, nc.cid, nc.level, count(*)::int, c.name, c.life, c.grow_base,
		       c.att_strength, c.att_agility, c.att_stamina, c.att_intelligence, c.att_energy,
		       c.apt_strength, c.apt_agility, c.apt_stamina, c.apt_intelligence, c.apt_energy
		FROM data.data_tbl_npc_creature nc
		JOIN data.data_tbl_creature c ON c.id = nc.cid
		WHERE nc.nid = ANY($1)
		GROUP BY nc.nid, nc.cid, nc.level, nc.boss_flag, c.id
		ORDER BY nc.nid, nc.boss_flag, nc.cid`, npcIDs)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	t.Log("| NPC | CID | Tên quái | Cấp | SL | HP | Công | Công phép | Thủ | Thủ phép |")
	mains := 0
	for rows.Next() {
		var nid, cid, lv, cnt int
		var c models.CreatureTemplate
		if err := rows.Scan(&nid, &cid, &lv, &cnt, &c.Name, &c.Life, &c.GrowBase,
			&c.AttStrength, &c.AttAgility, &c.AttStamina, &c.AttIntelligence, &c.AttEnergy,
			&c.AptStrength, &c.AptAgility, &c.AptStamina, &c.AptIntelligence, &c.AptEnergy); err != nil {
			t.Fatal(err)
		}
		if lv == 0 {
			lv = fix80bPlayerLevel
		}
		c.ID = int64(cid)
		raw := appcombat.CalculateCreatureStats(&c, lv)
		raw.ID = cid
		out := dungeonrun.ApplyEncounterScale(nid, []appcombat.NPCTemplateData{raw})[0]
		_, rule, _ := dungeonrun.BattleByNPC(nid)
		if cid == rule.CreatureID {
			mains++
			if out.Life != max(1, raw.Life*rule.Boss.HP/100) {
				t.Errorf("npc %d: HP %d -> %d", nid, raw.Life, out.Life)
			}
		} else if _, declared := rule.Minions[cid]; !declared {
			t.Errorf("npc %d: creature %d has no declared scale", nid, cid)
		}
		seen[nid] = true
		t.Logf("| %d | %d | %s | %d | %d | %d→%d | %d→%d | %d→%d | %d→%d | %d→%d |", nid, cid, c.Name, lv, cnt,
			raw.Life, out.Life, raw.Attack, out.Attack, raw.MagicAttack, out.MagicAttack,
			raw.Defense, out.Defense, raw.MagicDefense, out.MagicDefense)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != len(npcIDs) || mains != len(npcIDs) {
		t.Fatalf("%d battles declared, %d with a formation, %d main creatures", len(npcIDs), len(seen), mains)
	}
}

func TestFix80B_NPCsStandOnTheirDeclaredMaps(t *testing.T) {
	pool := openFix80ATestPool(t)
	for _, spec := range dungeonrun.AllSpecs() {
		maps := map[int]int{}
		for id, rule := range spec.Battles {
			maps[id] = rule.MapID
		}
		for id, rule := range spec.Actions {
			maps[id] = rule.MapID
		}
		for id, rule := range spec.Gates {
			if rule.ToMap > 0 {
				maps[id] = rule.MapID
			}
		}
		for id, want := range maps {
			if dungeonrun.IsSpawnTemplate(id) {
				continue
			}
			var got int
			if err := pool.QueryRow(context.Background(), "SELECT pos_map_id::int FROM data.data_tbl_npc WHERE id = $1", id).Scan(&got); err != nil {
				t.Errorf("%s npc %d: %v", spec.Key, id, err)
			} else if got != want {
				t.Errorf("%s npc %d stands on map %d, declared %d", spec.Key, id, got, want)
			}
		}
	}
}

func TestFix80B_DailyRewardFunctionsBind(t *testing.T) {
	repo := NewDungeonRunRepositoryFromPool(openFix80ATestPool(t))
	ctx := context.Background()
	ids, err := repo.ListDailyRewarded(ctx, dungeonrun.LucTienKey, "1999-01-01", []int64{1, 2})
	if err != nil || len(ids) != 0 {
		t.Fatalf("list: %v %v", ids, err)
	}
	ok, err := repo.SetMemberDailyReward(ctx, -1, -1, dungeonrun.PendingReward{Exp: 1}, "1999-01-01")
	if err != nil || ok {
		t.Fatalf("reward for a run that does not exist: %v %v", ok, err)
	}
}
