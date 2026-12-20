// Unit tests for FIX_38 class rank promotion quests and CallBoard bounty colors.
package quest

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestClassRankFromPromotionQuest_AllTiers(t *testing.T) {
	cases := []struct {
		id     int64
		script string
		want   int
		ok     bool
	}{
		{686, "Sơ cấp nghề", 1, true},
		{687, "Sơ cấp nghề", 1, true},
		{677, "Trung cấp nghề", 2, true},
		{2471, "Cao cấp nghề", 3, true},
		{4045, "Chuyên gia", 4, true},
		{5414, "Tông sư", 5, true},
		{99999, "Chuyên gia", 4, true},
		{1001, "", 0, false},
	}
	for _, tc := range cases {
		got, ok := classRankFromPromotionQuest(&models.QuestTemplate{ID: tc.id, AScriptText: tc.script})
		if ok != tc.ok || got != tc.want {
			t.Fatalf("quest %d (%q) = (%d, %v), want (%d, %v)", tc.id, tc.script, got, ok, tc.want, tc.ok)
		}
	}
}

func TestCallBoardColorRollAndRefreshSpec(t *testing.T) {
	defer SetCallBoardRollFunc(nil)

	rolls := []int{0, 49, 50, 84, 85, 99}
	wantColors := []int{0, 0, 1, 1, 2, 2}
	for i, r := range rolls {
		rollVal := r
		SetCallBoardRollFunc(func(int) int { return rollVal })
		if got := rollRandomCallBoardColor(); got != wantColors[i] {
			t.Fatalf("roll %d => color %d, want %d", r, got, wantColors[i])
		}
	}

	specCases := []struct {
		rt     int
		itemID int
		color  int
		random bool
		ok     bool
	}{
		{0, 731, 0, true, true},
		{1, 1330, 0, false, true},
		{2, 1331, 1, false, true},
		{3, 1332, 2, false, true},
		{4, 1333, 3, false, true},
		{5, 1335, 4, false, true},
		{6, 0, 0, false, false},
	}
	for _, sc := range specCases {
		itemID, color, isRand, ok := resolveCallBoardRefreshSpec(sc.rt)
		if ok != sc.ok || itemID != sc.itemID || color != sc.color || isRand != sc.random {
			t.Fatalf("refreshType %d = (%d,%d,%v,%v), want (%d,%d,%v,%v)",
				sc.rt, itemID, color, isRand, ok, sc.itemID, sc.color, sc.random, sc.ok)
		}
	}
}
