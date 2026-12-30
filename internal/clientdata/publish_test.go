// Edits real client files in memory, writes them out, reads them again and checks that only the wanted rows moved.
package clientdata

import (
	"os"
	"reflect"
	"testing"
)

const textFile = "../../frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90"

func reopen(t *testing.T, f *Flash) *Flash {
	t.Helper()
	raw, err := f.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	next, err := OpenFlash(raw)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func tableOf(number int) Table {
	for _, table := range Tables {
		if table.Number == number {
			return table
		}
	}
	return Table{}
}

func TestPublishFlash(t *testing.T) {
	main := openMain(t)
	raw, err := os.ReadFile(textFile)
	if err != nil {
		t.Skip(err)
	}
	texts, err := OpenFlash(raw)
	if err != nil {
		t.Fatal(err)
	}
	before := map[int]map[int]Row{19: byID(main.Rows(19)), 29: byID(main.Rows(29)), 51: byID(main.Rows(51)), 59: byID(main.Rows(59))}
	textBefore := byID(texts.Rows(29))
	edits := []Edited{
		{Table: tableOf(29), ID: 1, Values: map[string]any{"name": "Thuốc Thử Nghiệm Ễ", "description": "Mô tả mới\r\"có\" & <b>", "icon_code": "4030200060003", "price": 41.0, "n1": nil}},
		{Table: tableOf(29), ID: 100015, Values: map[string]any{"name": "Vật phẩm mới"}},
		{Table: tableOf(59), ID: 2, Values: map[string]any{"n": "Danh Hiệu Đổi", "s": -1.0}},
		{Table: tableOf(59), ID: 777, Values: map[string]any{"id": 777.0, "n": "Danh Hiệu Mới", "i": "Mô tả", "k": 1.0, "a": "0xd7e4bc|≮|≯"}},
	}
	count, err := PublishFlash(main, texts, edits)
	if err != nil || count != 3 {
		t.Fatalf("count %d, %v", count, err)
	}
	main, texts = reopen(t, main), reopen(t, texts)
	items, titles := byID(main.Rows(29)), byID(main.Rows(59))
	if got := items[1].Values; got["name"] != "Thuốc Thử Nghiệm Ễ" || got["iconCode"] != "4030200060003" || got["price"] != "41" || got["description"] != "" {
		t.Errorf("item: %v", got)
	}
	if got := byID(texts.Rows(29))[1].Values["description"]; got != "Mô tả mới\r\"có\" & <b>" {
		t.Errorf("description %q", got)
	}
	if titles[2].Values["n"] != "Danh Hiệu Đổi" || titles[777].Values["n"] != "Danh Hiệu Mới" || titles[777].Values["id"] != "777" {
		t.Errorf("titles: %v %v", titles[2].Values, titles[777].Values)
	}
	if _, there := items[100015]; there || len(titles) != len(before[59])+1 {
		t.Error("new items must be asked from the server, new titles must be in the file")
	}
	for number, rows := range before {
		after := byID(main.Rows(number))
		for id, row := range rows {
			if (number == 29 && id == 1) || (number == 59 && id == 2) {
				continue
			}
			if !reflect.DeepEqual(after[id].Values, row.Values) {
				t.Fatalf("table %d row %d changed", number, id)
			}
		}
	}
	after := byID(texts.Rows(29))
	for id, row := range textBefore {
		if id != 1 && !reflect.DeepEqual(after[id].Values, row.Values) {
			t.Fatalf("text row %d changed", id)
		}
	}
	if again, err := PublishFlash(main, texts, edits[:3]); err != nil || again != 0 {
		t.Errorf("second run changed %d rows, %v", again, err)
	}
}

func TestPublishXML(t *testing.T) {
	const file = `<?xml version="1.0" encoding="UTF-8"?>
<table id="59" name="title" rows="2">
<r id="1" k="1" n="A&#10;B" s="-1"/>
<r id="2" k="1" n="C" s="5.000000"/>
</table>
`
	table, err := OpenXML([]byte(file))
	if err != nil {
		t.Fatal(err)
	}
	if string(table.Bytes()) != file {
		t.Fatal("opening changed the file")
	}
	edits := []Edited{
		{Table: tableOf(59), ID: 2, Values: map[string]any{"n": `D "x"`, "s": 5.0}},
		{Table: tableOf(59), ID: 9, Values: map[string]any{"id": 9.0, "n": "Mới"}},
	}
	if n := PublishXML(table, edits); n != 2 {
		t.Fatalf("%d rows", n)
	}
	want := `<?xml version="1.0" encoding="UTF-8"?>
<table id="59" name="title" rows="3">
<r id="1" k="1" n="A&#10;B" s="-1"/>
<r id="2" k="1" n="D &quot;x&quot;" s="5.000000"/>
<r id="9" k="0" n="Mới" s="0"/>
</table>
`
	if got := string(table.Bytes()); got != want {
		t.Fatalf("got\n%s", got)
	}
	index := []byte(`<gamedata version="58dc04326e34" built="x"><t id="59" name="title" rows="2" bytes="1" v="aa"/>`)
	next, err := UpdateIndex(index, "title", table.Count(), table.Bytes())
	if err != nil || string(next) == string(index) {
		t.Fatalf("%s %v", next, err)
	}
}
