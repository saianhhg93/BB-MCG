// FIX_77 #22 tests: exercises UseItem end-to-end on all 5 Huy Chương (C2)
// and all 5 Kết Tinh Thần Tu (V2/C7) on both Flash and H5, verifying single
// currency notice, onUPP {"expBattle"}, unchanged Experience, and reload accessors.
package item

import (
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func TestFIX77_MedalsAndSpiritualityUseItem(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		medals := []struct {
			tid   int64
			name  string
			delta int64
		}{
			{1084, "Huy Chương Đồng", 10},
			{1083, "Huy Chương Bạc", 50},
			{1085, "Huy Chương Vàng", 100},
			{1453, "Huy Chương Thiếu Tướng", 500},
			{1086, "Huy Chương Tướng Quân", 1000},
		}
		for _, tc := range medals {
			tpl := models.ItemTemplateTemplate{ID: tc.tid, Name: tc.name, Type: 550, UseType: 1}
			rows := []models.ItemAwardTemplate{{ID: tc.tid, ItemID: float64(tc.tid), AwardID: 242, Type: 35, Count: float64(tc.delta), Rate: 100}}
			b, out, _ := newFix57Bench(t, protocol, tpl, 1, rows)
			if res := b.use(); res["success"] != true {
				t.Fatalf("medal %d UseItem failed: %#v", tc.tid, res)
			}
			if b.char.ExpBattle != tc.delta {
				t.Fatalf("medal %d ExpBattle = %d, want %d", tc.tid, b.char.ExpBattle, tc.delta)
			}
			if calls := out.all("onAddMoney"); len(calls) != 1 {
				t.Fatalf("medal %d expected 1 onAddMoney callback, got %d: %#v", tc.tid, len(calls), calls)
			}
			uppHits := 0
			for _, args := range out.all("onUPP") {
				if m, ok := args[0].(map[string]interface{}); ok && m["expBattle"] == tc.delta {
					uppHits++
				}
			}
			if uppHits != 1 {
				t.Fatalf("medal %d expected 1 onUPP expBattle=%d, got %d", tc.tid, tc.delta, uppHits)
			}
			ebAcc, _ := domainchar.LookupGameKVAccessor(domainchar.CurrencyExpBattle)
			if ebAcc.Get(b.char) != tc.delta {
				t.Fatalf("medal %d accessor = %d, want %d", tc.tid, ebAcc.Get(b.char), tc.delta)
			}
		}

		crystals := []struct {
			tid   int64
			name  string
			delta int64
			want  string
		}{
			{2336, "Kết Tinh Thần Tu", 400000, "400000"},
			{2795, "Kết Tinh Thần Tu (3)", 20000, "20000"},
			{2992, "Kết Tinh Thần Tu A", 20000, "20000"},
			{2993, "Kết Tinh Thần Tu B", 50000, "50000"},
			{2994, "Kết Tinh Thần Tu C", 100000, "100000"},
		}
		for _, tc := range crystals {
			tpl := models.ItemTemplateTemplate{ID: tc.tid, Name: tc.name, Type: 550, UseType: 1}
			rows := []models.ItemAwardTemplate{{ID: tc.tid, ItemID: float64(tc.tid), AwardID: 241, Type: 35, Count: float64(tc.delta), Rate: 100}}
			b, _, _ := newFix57Bench(t, protocol, tpl, 1, rows)
			b.char.Experience = 12345
			if res := b.use(); res["success"] != true {
				t.Fatalf("crystal %d UseItem failed: %#v", tc.tid, res)
			}
			if b.char.Experience != 12345 {
				t.Fatalf("crystal %d must not change Experience, got %d", tc.tid, b.char.Experience)
			}
			if b.char.Spirituality != tc.want {
				t.Fatalf("crystal %d Spirituality = %q, want %q", tc.tid, b.char.Spirituality, tc.want)
			}
			spAcc, _ := domainchar.LookupGameKVAccessor(domainchar.CurrencySpirituality)
			if spAcc.Get(b.char) != tc.delta {
				t.Fatalf("crystal %d accessor = %d, want %d", tc.tid, spAcc.Get(b.char), tc.delta)
			}
		}
	})
}
