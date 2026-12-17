// Regression tests ensuring curated pet box aliases override monster/boss exact name matches.
package item

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestPetGiftCatalog_CuratedAliasesOverrideBossMatches(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	creatures := []models.CreatureTemplate{
		{ID: 455, Name: "Kim Ngưu", AttStamina: 600, AttEnergy: 9999},
		{ID: 367, Name: "Kim Ngưu [Bảo Bảo]", ShowAble: 1, ClassIds: 1},
		{ID: 331, Name: "Nấm Yêu"},
		{ID: 32, Name: "Nấm Yêu Bảo Bảo", ShowAble: 1, ClassIds: 1},
		{ID: 565, Name: "Dê Con"},
		{ID: 728, Name: "Dê Con Bảo Bảo", ShowAble: 1, ClassIds: 1},
	}
	raws := make([]json.RawMessage, 0, len(creatures))
	for _, c := range creatures {
		b, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("marshal creature: %v", err)
		}
		raws = append(raws, b)
	}
	if err := mgr.GetCache().LoadTable(models.TableCreature, raws); err != nil {
		t.Fatalf("load creatures: %v", err)
	}

	cat := buildCreatureCatalog(mgr)
	cases := []struct {
		boxID   int64
		name    string
		desc    string
		wantTID int
	}{
		{1169, "Túi Kim Ngưu", "Mở ra nhận pet Kim Ngưu", 367},
		{1178, "Kim Ngưu Bảo Bảo", "Mở nhận Kim Ngưu", 367},
		{1806, "Túi Kim Ngưu Đặc Biệt", "Nhận thú cưng Kim Ngưu", 367},
		{1444, "Túi Nấm Yêu", "Mở nhận Nấm Yêu", 32},
		{2087, "Túi Dê Con", "Mở nhận Dê Con", 728},
		{2088, "Quà Dê Con", "Nhận thú Dê Con", 728},
	}
	for _, tc := range cases {
		text := normalizePetSummonText(tc.name + " " + tc.desc)
		matched := matchCreaturesInText(text, cat)
		if len(matched) == 0 || matched[0].TemplateID != tc.wantTID {
			t.Fatalf("box %d (%s) matched %+v, want TemplateID=%d", tc.boxID, tc.name, matched, tc.wantTID)
		}
	}
}
