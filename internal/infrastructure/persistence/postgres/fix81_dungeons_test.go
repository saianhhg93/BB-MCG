// FIX_81 against the compose database: M40 stats of every ranked battle, NPC templates, quests without objectives, items.
package postgres

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
)

type dbCreatures struct {
	t    *testing.T
	load func(id int) *models.CreatureTemplate
}

func (d dbCreatures) GetCreature(id int) *models.CreatureTemplate { return d.load(id) }

func newDBCreatures(t *testing.T) dbCreatures {
	pool := openFix80ATestPool(t)
	return dbCreatures{t: t, load: func(id int) *models.CreatureTemplate {
		var raw []byte
		if err := pool.QueryRow(context.Background(), "SELECT to_jsonb(c) FROM data.data_tbl_creature c WHERE id = $1", id).Scan(&raw); err != nil {
			t.Errorf("creature %d: %v", id, err)
			return nil
		}
		var c models.CreatureTemplate
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		return &c
	}}
}

func TestFix81_RealDBStatsTable(t *testing.T) {
	src := newDBCreatures(t)
	t.Log("| Phó bản | Mức | NPC | Tên quái | Cấp | HP | Công | Công phép | Thủ | Thủ phép | Kèm (SL × HP / công) |")
	for _, spec := range dungeonrun.AllSpecs() {
		if spec.EnemyLevel == 0 {
			continue
		}
		base := appcombat.CalculateCreatureStats(src.GetCreature(dungeonrun.M40ModelCreatureID), spec.EnemyLevel)
		for _, npcID := range slices.Sorted(maps.Keys(spec.Battles)) {
			rule := spec.Battles[npcID]
			for level := 1; level <= max(1, len(spec.Difficulties)); level++ {
				got, err := dungeonrun.BuildRankedFormation(src, spec, rule, level)
				if err != nil {
					t.Errorf("npc %d: %v", npcID, err)
					continue
				}
				rank, want := dungeonrun.M40Ranks[rule.Rank], dungeonrun.M40BossFollowers
				if rule.Rank == dungeonrun.RankElite {
					want = dungeonrun.M40EliteFollowers
				}
				if rule.AnyMember {
					want = 0
				}
				if len(got) != want+1 {
					t.Errorf("npc %d has %d followers, want %d", npcID, len(got)-1, want)
				}
				pct := spec.DifficultyAt(level).StatPct
				_, wantDef := appcombat.ScaleRawDefenseForLevel(base.RawDefenseOrDefense(), spec.EnemyLevel, rank.Def)
				if got[0].Life != base.Life*rank.HP/100*pct/100 || got[0].Defense != wantDef {
					t.Errorf("npc %d level %d: %+v", npcID, level, got[0])
				}
				m, mate := got[0], got[len(got)-1]
				t.Logf("| %s | %d | %d | %s | %d | %d | %d | %d | %d | %d | %d × %d / %d |", spec.Name, level, npcID, m.Name, m.Level,
					m.Life, m.Attack, m.MagicAttack, m.Defense, m.MagicDefense, len(got)-1, mate.Life, mate.Attack)
			}
		}
	}
}

func TestFix81_TemplatesQuestsAndItemsExist(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()
	quests := 0
	for _, spec := range dungeonrun.AllSpecs() {
		if len(spec.Spawns) == 0 {
			continue
		}
		for _, rule := range spec.Spawns {
			var width, height int
			if err := pool.QueryRow(ctx, "SELECT m.width::int, m.height::int FROM data.data_tbl_map m, data.data_tbl_npc n WHERE m.id = $1 AND n.id = $2 AND n.res_code > 0", rule.MapID, rule.NPCID).Scan(&width, &height); err != nil {
				t.Errorf("%s npc %d on map %d: %v", spec.Key, rule.NPCID, rule.MapID, err)
			}
			for _, p := range rule.Points {
				if p.X <= 0 || p.Y <= 0 || p.X >= width || p.Y >= height {
					t.Errorf("%s npc %d stands at %v, outside map %d (%dx%d)", spec.Key, rule.NPCID, p, rule.MapID, width, height)
				}
			}
			if !spec.HasMap(rule.MapID) {
				t.Errorf("%s npc %d is on map %d of another dungeon", spec.Key, rule.NPCID, rule.MapID)
			}
		}
		leads := []int{}
		for _, rule := range spec.Battles {
			if spec.FixedLeader {
				leads = append(leads, rule.CreatureID)
			}
		}
		for _, questID := range spec.QuestIDs {
			quests++
			var objectives, finishMap int
			if err := pool.QueryRow(ctx, `SELECT (SELECT count(*)::int FROM data.data_tbl_quest_require r WHERE r.qid = q.id AND NOT (r.kind = 2 AND r.item_id = ANY($2))), n.pos_map_id::int
				FROM data.data_tbl_quest q JOIN data.data_tbl_npc n ON n.id = q.finish_npc::int WHERE q.id = $1`, questID, leads).Scan(&objectives, &finishMap); err != nil {
				t.Fatal(err)
			}
			if _, declared := spec.QuestNeeds[questID]; !declared || objectives != 0 || !spec.HasMap(finishMap) {
				t.Errorf("quest %d: declared %v, %d objectives, finishes on map %d", questID, declared, objectives, finishMap)
			}
		}
		for _, drop := range spec.Final.Drops {
			var name string
			if err := pool.QueryRow(ctx, "SELECT name FROM data.data_tbl_item_template WHERE id = $1", drop.TemplateID).Scan(&name); err != nil {
				t.Errorf("item %d: %v", drop.TemplateID, err)
			}
		}
	}
	t.Logf("%d quests checked", quests)
	var loot int
	if err := pool.QueryRow(ctx, "SELECT count(*)::int FROM data.data_tbl_creature_loot WHERE qid = 5185").Scan(&loot); err != nil || loot != 0 {
		t.Errorf("%d loot rows of quest 5185 left (%v)", loot, err)
	}
	var goats float64
	if err := pool.QueryRow(ctx, "SELECT (end_rate - start_rate)::float8 FROM data.data_tbl_map_creature WHERE mid = 512 AND cid = $1", dungeonrun.LangHuyetGoatCreature).Scan(&goats); err != nil || goats != 80 {
		t.Errorf("goats fill %v%% of the encounters on map 512 (%v)", goats, err)
	}
}
