// Package petseed gives regression tests real pet rows of the game database: one active pet skill for each of the 133
// different battle effects a catchable, handbook or pool skill can have, their buffs, the Mật Thư / Cấm Kỵ / Thánh Thú
// books with every skill they name, the Thường Thế attribute gear and Mệnh Hồn gems. Only tests import it.
//
// data/rows.txt holds one "table json" row per line, exported from the compose database after seed fix47.
package petseed

import (
	_ "embed"
	"encoding/json"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

//go:embed data/rows.txt
var rows string

func table(name string) []json.RawMessage {
	var out []json.RawMessage
	for _, line := range strings.Split(rows, "\n") {
		if owner, row, ok := strings.Cut(strings.TrimSpace(line), " "); ok && owner == name {
			out = append(out, json.RawMessage(row))
		}
	}
	return out
}

func Load(t testing.TB, manager *gamedata.Manager) {
	t.Helper()
	for _, name := range []string{
		models.TableSkill, models.TableBuff, models.TableItemTemplate, models.TableEquiptTemplate,
		models.TableEquiptSuit, models.TablePetSoul, models.TableSkillPool,
	} {
		found := table(name)
		if len(found) == 0 {
			t.Fatalf("no %s rows in the pet fixture", name)
		}
		if err := manager.GetCache().LoadTable(name, found); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
}

func Manager(t testing.TB) *gamedata.Manager {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	Load(t, manager)
	return manager
}

func SkillIDs(t testing.TB) []int {
	t.Helper()
	var ids []int
	for _, row := range table(models.TableSkill) {
		var skill struct {
			ID int `json:"id"`
		}
		if err := json.Unmarshal(row, &skill); err != nil {
			t.Fatalf("skill row: %v", err)
		}
		ids = append(ids, skill.ID)
	}
	return ids
}
