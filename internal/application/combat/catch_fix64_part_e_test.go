// FIX_64(E) catch rate tests: Thuat Bat Thu (5298..5293) adds 3..18% catch rate,
// stacks with item prop 39 (3399), clamps at 95%, ignores lv 7..10, and persists without guild.
package combat

import (
	"context"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type stubGuildCatchProvider struct {
	bonus int
}

func (p stubGuildCatchProvider) PetCatchRateBonus(context.Context, int64) int {
	return p.bonus
}

func TestFIX64E_ThuatBatThuStacksWithItemAndClamps95(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":100,"catchable":10}`,
		},
	})
	cases := []struct {
		bonus    int
		itemPct  int
		curHP    int
		wantRate int
	}{
		{0, 0, 1000, 30},
		{3, 0, 1000, 33},
		{6, 0, 1000, 36},
		{9, 0, 1000, 39},
		{12, 0, 1000, 42},
		{15, 0, 1000, 45},
		{18, 0, 1000, 48},
		{18, 50, 1000, 95},
		{12, 50, 1000, 92},
	}
	for _, tc := range cases {
		ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: 150, PetMaxNum: 36}
		chars := memrepo.NewCharacters(ch)
		petsRepo := &catchTestPetRepo{}
		petSvc := apppet.NewService(petsRepo, zap.NewNop())
		petSvc.SetGameDataManager(gd)
		svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
		svc.SetGameDataManager(gd)
		svc.SetPetService(petSvc)
		svc.SetGuildPassiveProvider(stubGuildCatchProvider{bonus: tc.bonus})

		h := &combatCatchHandler{service: svc, rng: func(int) int { return 99 }}
		res := h.AttemptCatch(domaincombat.CatchRequest{
			ActorID:          "1",
			CreatureEntityID: 608,
			CreatureLevel:    100,
			CurrentHP:        tc.curHP,
			MaxHP:            1000,
			ItemCatchRatePct: tc.itemPct,
		})
		if res.Rate != tc.wantRate {
			t.Fatalf("bonus=%d itemPct=%d rate=%d, want %d", tc.bonus, tc.itemPct, res.Rate, tc.wantRate)
		}
	}
}
