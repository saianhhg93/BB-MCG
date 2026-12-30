// Brings rows that were edited in the dashboard into both clients. Flash asks the server for items and equipment it does not know, so only
// changed rows and new titles are written into its files; H5 gets every row. Descriptions of the Flash client live in a second file.
package clientdata

import (
	"fmt"
	"strconv"
	"strings"
)

type Table struct {
	Source  string
	Number  int
	XML     string
	Only    []string
	AskedBy bool
}

var textFields = []string{"name", "description", "info", "iconCode"}

var Tables = []Table{
	{Source: "data_tbl_item_template", Number: 29, XML: "item_template", AskedBy: true},
	{Source: "data_tbl_equipt_template", Number: 19, XML: "equipt_template", AskedBy: true},
	{Source: "data_tbl_title", Number: 59, XML: "title"},
	{Source: "data_tbl_skill", Number: 52, XML: "skill", Only: textFields},
	{Source: "data_tbl_creature", Number: 12, XML: "creature", Only: textFields},
}

type Edited struct {
	Table  Table
	ID     int
	Values map[string]any
}

func clientKey(column string) string {
	parts := strings.Split(column, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

func (e Edited) merge(keys []string, old map[string]string, isNew bool) (map[string]string, bool) {
	fresh := make(map[string]any, len(e.Values))
	for column, value := range e.Values {
		fresh[clientKey(column)] = value
	}
	out, changed := make(map[string]string, len(keys)), false
	for _, key := range keys {
		out[key] = old[key]
		if isNew {
			out[key] = blank(old[key])
		}
		value, ok := fresh[key]
		if !ok || value == nil || !isNew && !e.Table.shows(key) {
			continue
		}
		if text := fmt.Sprint(value); !sameValue(text, out[key]) {
			out[key], changed = text, true
		}
	}
	return out, changed
}

func (t Table) shows(key string) bool {
	if t.Only == nil {
		return true
	}
	for _, only := range t.Only {
		if only == key {
			return true
		}
	}
	return false
}

func blank(sample string) string {
	if _, err := strconv.ParseFloat(sample, 64); err == nil {
		return "0"
	}
	return ""
}

func sameValue(a, b string) bool {
	if a == b {
		return true
	}
	x, errX := strconv.ParseFloat(a, 64)
	y, errY := strconv.ParseFloat(b, 64)
	return errX == nil && errY == nil && x == y
}

func PublishXML(table *XMLTable, edits []Edited) int {
	count := 0
	for _, e := range edits {
		id, isNew := e.ID, false
		keys, old, ok := table.Row(id)
		if !ok {
			isNew = true
			keys, old, _ = table.Row(table.LastID())
		}
		if values, changed := e.merge(keys, old, isNew); changed {
			table.Set(id, keys, values)
			count++
		}
	}
	return count
}

func PublishFlash(main, texts *Flash, edits []Edited) (int, error) {
	count := 0
	var mainEdits, textEdits []FlashEdit
	for _, table := range Tables {
		var list []Edited
		for _, e := range edits {
			if e.Table.Number == table.Number {
				list = append(list, e)
			}
		}
		if len(list) == 0 {
			continue
		}
		rows, textRows := main.Rows(table.Number), byID(texts.Rows(table.Number))
		if len(rows) == 0 {
			return 0, fmt.Errorf("the Flash client has no table %d", table.Number)
		}
		known := byID(rows)
		for _, e := range list {
			row, ok := known[e.ID]
			if !ok {
				if table.AskedBy || table.Only != nil {
					continue
				}
				last := rows[len(rows)-1]
				values, _ := e.merge(last.Keys, last.Values, true)
				mainEdits, count = append(mainEdits, FlashEdit{Row: last, NewID: e.ID, Values: values}), count+1
				continue
			}
			values, changed := e.merge(row.Keys, row.Values, false)
			if text, has := textRows[e.ID]; has {
				words, reworded := e.merge(text.Keys, text.Values, false)
				if reworded {
					textEdits = append(textEdits, FlashEdit{Row: text, Values: words})
				}
				changed = false
				for _, key := range row.Keys {
					if _, elsewhere := text.Values[key]; elsewhere {
						values[key] = row.Values[key]
					}
					changed = changed || values[key] != row.Values[key]
				}
				if reworded && !changed {
					count++
				}
			}
			if changed {
				mainEdits, count = append(mainEdits, FlashEdit{Row: row, Values: values}), count+1
			}
		}
	}
	if err := main.Apply(mainEdits); err != nil {
		return 0, err
	}
	return count, texts.Apply(textEdits)
}

func byID(rows []Row) map[int]Row {
	out := make(map[int]Row, len(rows))
	for _, row := range rows {
		out[row.ID] = row
	}
	return out
}
