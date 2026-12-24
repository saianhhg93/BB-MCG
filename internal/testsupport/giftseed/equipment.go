// Real equipment templates taken from the committed template seed, so set and stat checks use shipped names,
// positions, classes and base stats. Column names lose their underscores because the JSON match ignores case.
package giftseed

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

const (
	equipmentSeed     = "data_tbl_equipt_template.sql"
	equipmentSyncSeed = "z_vietnamese_deep_sync.sql"
)

func Equipment(t testing.TB, rows []models.ItemAwardTemplate) []models.EquiptTemplateTemplate {
	t.Helper()
	wanted := make(map[string]bool)
	for _, row := range rows {
		if row.Type == 19 {
			wanted[strconv.Itoa(int(row.AwardID))] = true
		}
	}
	found := make(map[string]models.EquiptTemplateTemplate)
	for _, source := range []struct{ file, insert string }{
		{equipmentSeed, `INSERT INTO "data"."data_tbl_equipt_template" (`},
		{equipmentSyncSeed, `INSERT INTO data.data_tbl_equipt_template (`},
	} {
		collectEquipment(t, Read(t, source.file), source.insert, wanted, found)
	}
	out := make([]models.EquiptTemplateTemplate, 0, len(found))
	for _, tpl := range found {
		out = append(out, tpl)
	}
	if len(out) != len(wanted) {
		t.Fatalf("found %d of %d equipment templates", len(out), len(wanted))
	}
	return out
}

func collectEquipment(t testing.TB, text, insert string, wanted map[string]bool, found map[string]models.EquiptTemplateTemplate) {
	t.Helper()
	for _, chunk := range strings.Split(text, insert)[1:] {
		head, body, ok := strings.Cut(chunk, ") VALUES")
		if !ok {
			t.Fatal("equipment seed has an unexpected layout")
		}
		columns := strings.Split(strings.ReplaceAll(head, `"`, ""), ", ")
		for _, fields := range tuples(body) {
			if wanted[fields[0]] {
				found[fields[0]] = equipmentFrom(t, columns, fields)
			}
		}
	}
}

func equipmentFrom(t testing.TB, columns, fields []string) models.EquiptTemplateTemplate {
	t.Helper()
	if len(columns) != len(fields) {
		t.Fatalf("equipment %s: %d columns, %d values", fields[0], len(columns), len(fields))
	}
	record := make(map[string]interface{}, len(columns))
	for i, column := range columns {
		value := fields[i]
		switch {
		case value == "NULL":
			continue
		case strings.HasPrefix(value, "'"):
			record[strings.ReplaceAll(column, "_", "")] = strings.ReplaceAll(value[1:len(value)-1], "''", "'")
		default:
			number, err := strconv.ParseFloat(value, 64)
			if err != nil {
				t.Fatalf("equipment %s: %s = %q", fields[0], column, value)
			}
			record[strings.ReplaceAll(column, "_", "")] = number
		}
	}
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	var tpl models.EquiptTemplateTemplate
	if err := json.Unmarshal(raw, &tpl); err != nil {
		t.Fatalf("equipment %s: %v", fields[0], err)
	}
	return tpl
}

func tuples(body string) [][]string {
	var (
		out     [][]string
		fields  []string
		start   int
		quoted  bool
		inTuple bool
	)
	for i := 0; i < len(body); i++ {
		switch c := body[i]; {
		case c == '\'':
			quoted = !quoted
		case quoted:
		case c == ';' && !inTuple:
			return out
		case c == '(' && !inTuple:
			inTuple, start, fields = true, i+1, nil
		case c == ',' && inTuple:
			fields, start = append(fields, strings.TrimSpace(body[start:i])), i+1
		case c == ')' && inTuple:
			out, inTuple = append(out, append(fields, strings.TrimSpace(body[start:i]))), false
		}
	}
	return out
}
