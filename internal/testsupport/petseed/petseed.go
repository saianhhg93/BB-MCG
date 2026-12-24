// Package petseed gives regression tests real pet rows of the game database: one active pet skill for each of the 133
// different battle effects a catchable, handbook or pool skill can have, their buffs, the Mật Thư / Cấm Kỵ / Thánh Thú
// books with every skill they name, the Thường Thế attribute gear and Mệnh Hồn gems. Only tests import it.
//
// data/rows.txt holds one "table json" row per line, exported from the compose database after seed fix47. data/gear.txt
// (after seed fix48) adds every pet gear piece of Thuộc tính I and II with its set, the skills those sets enhance in all
// levels and versions, and where the pets that wear them get these skills. data/special.txt (after seed fix49) has the five
// special pets and their evolved forms with their handbook rows, skills and buffs.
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

//go:embed data/gear.txt
var gear string

//go:embed data/special.txt
var special string

var SpecialPetIDs = []int{2279, 2280, 2281, 2282, 2290, 2291, 2292, 2293, 2331, 2332}

func SpecialPets(t testing.TB) *gamedata.Manager {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	for _, name := range []string{
		models.TableCreature, models.TableCreatureHandbook, models.TableCreatureSkill, models.TableSkill, models.TableBuff,
	} {
		if err := manager.GetCache().LoadTable(name, table(special, name)); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
	return manager
}

func table(rows, name string) []json.RawMessage {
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
		models.TableEquiptSuit, models.TablePetSoul, models.TableSkillPool, models.TableCreatureHandbook, models.TableCreatureSkill,
	} {
		found := table(rows+"\n"+gear, name)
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
	return idsOf(t, table(rows, models.TableSkill))
}

func GearIDs(t testing.TB) []int {
	t.Helper()
	return idsOf(t, table(gear, models.TableEquiptTemplate))
}

func GearSkillIDs(t testing.TB) []int {
	t.Helper()
	return idsOf(t, table(gear, models.TableSkill))
}

func idsOf(t testing.TB, found []json.RawMessage) []int {
	t.Helper()
	ids := make([]int, 0, len(found))
	for _, raw := range found {
		var row struct {
			ID int `json:"id"`
		}
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatalf("fixture row: %v", err)
		}
		ids = append(ids, row.ID)
	}
	return ids
}
