// FIX_115 Part B tests: BuildAddItemNotice formats numeric s and " x" suffix for onAddItem, and ensures no "s": "" remains in internal/.
package item

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestFix115_BuildAddItemNoticeRules(t *testing.T) {
	cases := []struct {
		name      string
		tableType int
		kind      int
		color     int
		qty       int
		count     int
		inName    string
		wantName  string
		wantS     int
	}{
		{name: "quest order 2263 table 28", tableType: 28, kind: 5, color: 1, qty: 1, count: 1, inName: "Lệnh Truy Bắt", wantName: "Lệnh Truy Bắt x", wantS: 1},
		{name: "consumable table 29", tableType: 29, kind: 5, color: 2, qty: 3, count: 3, inName: "Thuốc HP", wantName: "Thuốc HP x", wantS: 3},
		{name: "equip table 18 no suffix", tableType: 18, kind: 1, color: 2, qty: 1, count: 1, inName: "Kiếm Thép", wantName: "Kiếm Thép", wantS: 1},
		{name: "equip table 19 no suffix", tableType: 19, kind: 1, color: 3, qty: 6, count: 1, inName: "Tinh Xảo Kiếm", wantName: "Tinh Xảo Kiếm", wantS: 1},
		{name: "material negative color no suffix", tableType: 29, kind: 6, color: -1, qty: 5, count: 5, inName: "Kim Loại", wantName: "Kim Loại", wantS: 5},
		{name: "material non-negative color gets suffix", tableType: 29, kind: 6, color: 2, qty: 4, count: 4, inName: "Kim Loại", wantName: "Kim Loại x", wantS: 4},
		{name: "combine with q=color and count=made", tableType: 29, kind: 6, color: 2, qty: 2, count: 7, inName: "Ngọc", wantName: "Ngọc x", wantS: 7},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildAddItemNotice(2263, tc.qty, tc.count, tc.color, tc.tableType, tc.inName, tc.kind)
			s, ok := got["s"].(int)
			if !ok || s != tc.wantS {
				t.Fatalf("expected int s=%d, got %T(%v)", tc.wantS, got["s"], got["s"])
			}
			if got["n"] != tc.wantName {
				t.Fatalf("expected n=%q, got %q", tc.wantName, got["n"])
			}
			if got["q"] != tc.qty || got["c"] != tc.color || got["t"] != tc.tableType || got["tt"] != tc.kind {
				t.Fatalf("unexpected other fields: %+v", got)
			}
		})
	}
}

func TestFix115_NoEmptySlotStringInOnAddItemNotices(t *testing.T) {
	re := regexp.MustCompile(`"s"\s*:\s*""`)
	root := filepath.Join("..", "..")
	var hits []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info.IsDir() {
			return walkErr
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if re.Match(raw) {
			hits = append(hits, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk internal: %v", err)
	}
	if len(hits) > 0 {
		t.Fatalf("found remaining \"s\": \"\" in: %v", hits)
	}
}
