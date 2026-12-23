// FIX_43 regression tests of the boxes that open directly, without a panel, over Flash (RTMP) and H5 (WebSocket).
package item

import (
	"strconv"
	"testing"
	"time"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
)

func (b *fix43Bench) onlyReward(templateID int) map[string]interface{} {
	b.t.Helper()
	if b.last("itemMultitoSel") != nil || b.last("usePackageByMoney") != nil {
		b.t.Fatal("this box must open directly")
	}
	if got := b.received(); len(got) != 1 || got[templateID] != 1 || b.boxLeft() != 0 {
		b.t.Fatalf("received %v, boxes left %d, want one %d", got, b.boxLeft(), templateID)
	}
	for id, it := range b.repo.items {
		if id != fix43BoxItemID {
			return it.Properties
		}
	}
	return nil
}

func TestFix43_FashionBoxOverRPC(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, boxID := range []int{5330, 5331} {
			b := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: int64(boxID), Name: "Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)", Type: 550}, giftseed.Rows(t, giftseed.AutoMatch, boxID))
			b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{ID: 2065, Name: "Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)", Kind: 11, Type: 1100, T: 1440})
			want := time.Now().Add(24 * time.Hour)
			b.use()
			text, _ := b.onlyReward(2065)["t"].(string)
			millis, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				t.Fatalf("expiry %q: %v", text, err)
			}
			if off := time.UnixMilli(millis).Sub(want); off < -2*time.Second || off > time.Minute {
				t.Fatalf("box %d expiry is %s away from one day", boxID, off)
			}
		}
	})
}

func TestFix43_DevilWingBoxOverRPC(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		b := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: 3000, Name: "Túi Quà Cánh Ác Ma", Type: 550}, giftseed.Rows(t, giftseed.FairyWings, 3000))
		b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{ID: 1677, Name: "Cánh Ác Ma", Kind: 13, Type: 1300, T: -1})
		b.use()
		if color, ok := b.onlyReward(1677)["color"]; ok && color != "0" {
			t.Fatalf("wing colour = %v, want white 0", color)
		}
	})
}

func TestFix43_RandomBoxesOverRPC(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, boxID := range []int{3981, 6, 194, 847} {
			rows := giftseed.Rows(t, giftseed.AutoMatch, boxID)
			allowed := make(map[int]bool)
			for _, row := range rows {
				allowed[int(row.AwardID)] = true
			}
			for i := 0; i < 8; i++ {
				b := newFix43Bench(t, protocol, 0, 1, models.ItemTemplateTemplate{ID: int64(boxID), Name: "Túi Quà", Type: 550}, rows)
				b.use()
				got := b.received()
				if len(got) != 1 || b.boxLeft() != 0 {
					t.Fatalf("box %d gave %v", boxID, got)
				}
				for id, n := range got {
					if !allowed[id] || n < 1 || n > 10 || (id == 16 && n != 5) {
						t.Fatalf("box %d gave %d x%d", boxID, id, n)
					}
				}
			}
		}
	})
}
