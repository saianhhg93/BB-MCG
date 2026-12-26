// The rows of the client tables that the Tiểu Tinh Linh uses, for tests: its 18 passive and 48 active skills, their buffs
// and the 22 templates. Only the columns the fairy code reads are kept, because some text columns hold bare numbers. The files are read once per test run.
package memrepo

import (
	"encoding/json"
	"maps"
	"sync"
	"testing"
)

var fairyTables struct {
	sync.Mutex
	rows map[string][]string
}

func FairyTables(t testing.TB) map[string][]string {
	t.Helper()
	fairyTables.Lock()
	defer fairyTables.Unlock()
	if fairyTables.rows == nil {
		fairyTables.rows = readFairyTables(t)
	}
	return maps.Clone(fairyTables.rows)
}

func readFairyTables(t testing.TB) map[string][]string {
	t.Helper()
	pick := func(table string, ranges [][2]float64, columns ...string) []string {
		var kept []string
		for _, raw := range ClientTable(t, table) {
			var row map[string]interface{}
			if err := json.Unmarshal([]byte(raw), &row); err != nil {
				t.Fatal(err)
			}
			id, _ := row["id"].(float64)
			inside := false
			for _, r := range ranges {
				inside = inside || (id >= r[0] && id <= r[1])
			}
			if !inside {
				continue
			}
			small := map[string]interface{}{"id": id}
			for _, column := range columns {
				if value, ok := row[column]; ok {
					small[column] = value
				}
			}
			encoded, err := json.Marshal(small)
			if err != nil {
				t.Fatal(err)
			}
			kept = append(kept, string(encoded))
		}
		return kept
	}
	buffs := []string{"code_name", "name", "description", "kind", "level", "percent_flag", "state", "effect_num"}
	for _, n := range []string{"1", "2", "3", "4", "5", "6"} {
		buffs = append(buffs, "prop"+n, "prop_num"+n)
	}
	return map[string][]string{
		"TBL_SKILL":          pick("skill", [][2]float64{{5917, 5934}, {6227, 6277}}, "code_name", "name", "kind", "type", "level", "buff_id", "buff_rate", "buff_round"),
		"TBL_BUFF":           pick("buff", [][2]float64{{2417, 2434}, {2721, 2785}}, buffs...),
		"TBL_FAIRY_TEMPALTE": ClientTable(t, "fairy_tempalte"),
	}
}
