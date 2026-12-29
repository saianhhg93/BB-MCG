// FIX_88 Part B handler tests: UseItem and UseMultiItem for hinted items (1540, 5303, 5351)
// never consume items, never grant pets, and push the exact hint via onSystemMidMsgOrNote.
package item

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestFix88B_Handler_HintItemsShowMessageAndStayIntact(t *testing.T) {
	cases := []struct {
		itemID   int
		itemType float64
		wantHint string
		awards   []models.ItemAwardTemplate
	}{
		{
			1540, 509,
			"Chìa Khóa Long Hồn tạm chưa mở sử dụng, vật phẩm được giữ nguyên trong túi.",
			[]models.ItemAwardTemplate{{ID: 160732, ItemID: 1540, AwardID: 496, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}},
		},
		{
			5303, 550,
			"Hãy mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt hình dạng này. Vật phẩm được giữ nguyên trong túi.",
			[]models.ItemAwardTemplate{{ID: 161501, ItemID: 5303, AwardID: 797, Type: 12, Count: 1, Rate: 5000}},
		},
		{
			5351, 550,
			"Thu thập đủ 30 Mảnh Pasar rồi mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt. Vật phẩm được giữ nguyên trong túi.",
			[]models.ItemAwardTemplate{{ID: 161508, ItemID: 5351, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}},
		},
	}

	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, tc := range cases {
			b := newFix43Bench(t, protocol, 0, 3, models.ItemTemplateTemplate{ID: int64(tc.itemID), Name: "Vật phẩm", Type: tc.itemType, UseType: 1, StackMax: 99}, tc.awards)
			out := &fix44Transport{kind: protocol}
			b.ctx.Connection.SetTransport(out)
			b.handler.sendCallbackFn = nil

			b.use()
			if b.boxLeft() != 3 {
				t.Fatalf("UseItem(%d) stack=%d, want 3", tc.itemID, b.boxLeft())
			}
			if !out.mentions(tc.wantHint) {
				t.Fatalf("UseItem(%d) did not send hint %q", tc.itemID, tc.wantHint)
			}
			if len(out.all("onAddPet")) != 0 {
				t.Fatalf("UseItem(%d) unexpectedly sent onAddPet", tc.itemID)
			}

			out2 := &fix44Transport{kind: protocol}
			b.ctx.Connection.SetTransport(out2)
			_, _ = b.handler.UseMultiItem(b.ctx, []interface{}{float64(0), float64(0), float64(900), float64(2)})
			if b.boxLeft() != 3 {
				t.Fatalf("UseMultiItem(%d) stack=%d, want 3", tc.itemID, b.boxLeft())
			}
			if !out2.mentions(tc.wantHint) {
				t.Fatalf("UseMultiItem(%d) did not send hint %q", tc.itemID, tc.wantHint)
			}
			if len(out2.all("onAddPet")) != 0 {
				t.Fatalf("UseMultiItem(%d) unexpectedly sent onAddPet", tc.itemID)
			}
		}
	})
}
