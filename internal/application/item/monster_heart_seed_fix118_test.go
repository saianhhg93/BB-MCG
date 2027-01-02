// FIX_118 Part A seed verification tests: all 395 Monster Heart keys and 13 boxes from repository SQL seeds.
package item

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func parseSQLInsertTuples(t *testing.T, relPath string) ([]string, [][]string) {
	t.Helper()
	path := filepath.Join("..", "..", "..", relPath)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	text := string(raw)
	var cols []string
	var rows [][]string
	offset := 0
	for {
		insertRel := strings.Index(text[offset:], "INSERT INTO")
		if insertRel < 0 {
			break
		}
		insertIdx := offset + insertRel
		openCol := strings.Index(text[insertIdx:], "(")
		closeCol := strings.Index(text[insertIdx+openCol:], ")")
		if openCol < 0 || closeCol < 0 {
			break
		}
		if len(cols) == 0 {
			colRaw := text[insertIdx+openCol+1 : insertIdx+openCol+closeCol]
			cols = strings.Split(colRaw, ",")
			for i := range cols {
				cols[i] = strings.Trim(strings.TrimSpace(cols[i]), `"`)
			}
		}
		valuesRel := strings.Index(text[insertIdx+openCol+closeCol:], "VALUES")
		if valuesRel < 0 {
			break
		}
		bodyStart := insertIdx + openCol + closeCol + valuesRel + len("VALUES")
		body := text[bodyStart:]
		inStr := false
		depth := 0
		var cur strings.Builder
		var fields []string
		consumed := len(body)
		for i := 0; i < len(body); i++ {
			ch := body[i]
			if inStr {
				if ch == '\'' {
					if i+1 < len(body) && body[i+1] == '\'' {
						cur.WriteByte('\'')
						i++
						continue
					}
					inStr = false
				} else {
					cur.WriteByte(ch)
				}
				continue
			}
			if ch == '\'' {
				inStr = true
				continue
			}
			if ch == '(' {
				if depth == 0 {
					fields = nil
					cur.Reset()
				} else {
					cur.WriteByte(ch)
				}
				depth++
				continue
			}
			if ch == ')' {
				depth--
				if depth == 0 {
					fields = append(fields, strings.TrimSpace(cur.String()))
					cur.Reset()
					rows = append(rows, fields)
				} else {
					cur.WriteByte(ch)
				}
				continue
			}
			if ch == ',' && depth == 1 {
				fields = append(fields, strings.TrimSpace(cur.String()))
				cur.Reset()
				continue
			}
			if ch == ';' && depth == 0 {
				consumed = i + 1
				break
			}
			if depth > 0 {
				cur.WriteByte(ch)
			}
		}
		offset = bodyStart + consumed
	}
	if len(cols) == 0 {
		t.Fatalf("no INSERT INTO in %s", relPath)
	}
	return cols, rows
}

func sqlRowToMap(cols, row []string) map[string]string {
	m := make(map[string]string, len(cols))
	for i, c := range cols {
		if i < len(row) {
			m[c] = row[i]
		}
	}
	return m
}

func TestFIX118_All395MonsterHeartKeysAnd13BoxesFromSeed(t *testing.T) {
	itemCols, itemRows := parseSQLInsertTuples(t, "supabase/seeds/data_tbl_item_template.sql")
	heartCols, heartRows := parseSQLInsertTuples(t, "supabase/seeds/data_tbl_creatureh_heart.sql")

	var heartJSON []string
	for _, row := range heartRows {
		m := sqlRowToMap(heartCols, row)
		id, _ := strconv.Atoi(m["id"])
		ht, _ := strconv.Atoi(m["type"])
		hc, _ := strconv.Atoi(m["color"])
		b, _ := json.Marshal(map[string]interface{}{
			"id": id, "name": m["name"], "type": ht, "color": hc,
		})
		heartJSON = append(heartJSON, string(b))
	}

	var itemJSON []string
	var keyIDs []int
	var allItems []*models.ItemTemplateTemplate
	for _, row := range itemRows {
		m := sqlRowToMap(itemCols, row)
		id, _ := strconv.Atoi(m["id"])
		tp, _ := strconv.Atoi(m["type"])
		ut, _ := strconv.Atoi(m["use_type"])
		pn, _ := strconv.Atoi(m["propl_num"])
		co, _ := strconv.Atoi(m["color"])
		tplObj := &models.ItemTemplateTemplate{
			ID: int64(id), Name: m["name"], Type: float64(tp), UseType: float64(ut),
			ProplNum: float64(pn), Color: float64(co), Description: m["description"],
		}
		allItems = append(allItems, tplObj)
		if tp == 550 {
			b, _ := json.Marshal(map[string]interface{}{
				"id": id, "name": m["name"], "type": tp, "use_type": ut,
				"propl_num": pn, "color": co, "description": m["description"],
			})
			itemJSON = append(itemJSON, string(b))
			if IsMonsterHeartKeyTemplate(tplObj) {
				keyIDs = append(keyIDs, id)
			}
		}
	}

	if len(keyIDs) != 395 {
		t.Fatalf("expected 395 Monster Heart keys in seed, got %d", len(keyIDs))
	}

	mgr := newFIX118MHManager(t, itemJSON, heartJSON)
	colorCounts := map[int]int{}
	for _, keyID := range keyIDs {
		tpl := mgr.GetItem(keyID)
		wantHeart := mgr.GetCreaturehHeart(int(tpl.ProplNum))
		if wantHeart == nil {
			t.Fatalf("key %d propl_num=%d has no heart template", keyID, int(tpl.ProplNum))
		}
		repo := newItemServiceTestRepo()
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(mgr)
		granter := &fix118MHGranter{}
		svc.SetMonsterHeartService(granter)
		char := domainchar.NewCharacter(uuid.New(), "mh", 100, 0)
		char.ID = 1
		repo.items[1] = &domainitem.Item{
			ID: 1, CharacterID: 1, TemplateID: keyID, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
		}
		if _, _, err := svc.UseItem(context.Background(), char, 1, nil); err != nil {
			t.Fatalf("key %d (%s) failed: %v", keyID, tpl.Name, err)
		}
		if len(granter.added) != 1 || granter.added[0].heartID != int(wantHeart.ID) {
			t.Fatalf("key %d got %+v, want heart %d", keyID, granter.added, wantHeart.ID)
		}
		colorCounts[int(wantHeart.Color)]++
	}

	if colorCounts[0] != 323 || colorCounts[3] != 24 || colorCounts[4] != 24 || colorCounts[5] != 24 {
		t.Fatalf("unexpected heart color counts: %+v", colorCounts)
	}

	boxIDs := []int{5842, 5843, 5844, 5845, 5846, 5847, 5848, 5849, 5850, 5885, 5886, 5889, 5890}
	for _, boxID := range boxIDs {
		tpl := mgr.GetItem(boxID)
		if tpl == nil {
			t.Fatalf("missing box template %d", boxID)
		}
		choices := resolveMonsterHeartBoxChoices(allItems, tpl)
		if len(choices) == 0 {
			t.Fatalf("box %d has no choices", boxID)
		}
		for _, ch := range choices {
			keyTpl := mgr.GetItem(ch.ID)
			if !IsMonsterHeartKeyTemplate(keyTpl) {
				t.Fatalf("box %d emits non-key item %d (%+v)", boxID, ch.ID, keyTpl)
			}
			if mgr.GetCreaturehHeart(int(keyTpl.ProplNum)) == nil {
				t.Fatalf("box %d emits key %d with missing heart %d", boxID, ch.ID, int(keyTpl.ProplNum))
			}
		}
	}
}
