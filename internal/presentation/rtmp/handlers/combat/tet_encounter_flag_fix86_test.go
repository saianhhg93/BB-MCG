// FIX_86 Part B.2 tests verifying wild encounter eligibility excludes map 525, dungeon maps, and non-field maps.
package combat

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap/zaptest"
)

func TestFIX86B_IsWildEncounterEligibleMap(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	maps := []models.MapTemplate{
		{ID: 40, Name: "Thiên Lục Châu", T: 1},
		{ID: 525, Name: "Thành Phố Chìm", T: 1},
		{ID: 500, Name: "Kho Báu Đại Mạc", T: 1},
		{ID: 2003, Name: "Mê Huyễn Động", T: 1},
		{ID: 69, Name: "Quỷ Hút Máu", T: 1},
		{ID: 510, Name: "Lang Huyệt", T: 1},
		{ID: 99, Name: "Bản Đồ Không Phải Dã Ngoại", T: 2},
	}
	raw := make([]json.RawMessage, 0, len(maps))
	for _, m := range maps {
		b, _ := json.Marshal(m)
		raw = append(raw, b)
	}
	if err := gd.GetCache().LoadTable(models.TableMap, raw); err != nil {
		t.Fatalf("load maps: %v", err)
	}

	cases := []struct {
		mapID int
		want  bool
	}{
		{40, true},
		{525, false},
		{500, false},
		{2003, false},
		{69, false},
		{510, false},
		{99, false},
	}
	for _, tc := range cases {
		if got := isWildEncounterEligibleMap(gd, tc.mapID); got != tc.want {
			t.Fatalf("map %d: got %v want %v", tc.mapID, got, tc.want)
		}
	}
	if isWildEncounterEligibleMap(nil, 40) {
		t.Fatal("nil gameData must return false")
	}
}
