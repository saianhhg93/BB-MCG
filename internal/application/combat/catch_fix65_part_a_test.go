// FIX_65 Part A tests: soft catch difficulty formula (1-12), table cells, bounds, excess points, and SelfCatch display.
package combat

import (
	"context"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type catchTestPetRepo struct {
	emptyPetRepoForE
	pets      []*domainpet.Pet
	nextID    int64
	saveErr   error
	saveCount int
}

func (r *catchTestPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saveCount++
	if p.ID == 0 {
		r.nextID++
		p.ID = r.nextID
	}
	cp := *p
	for i, existing := range r.pets {
		if existing.ID == cp.ID {
			r.pets[i] = &cp
			return nil
		}
	}
	r.pets = append(r.pets, &cp)
	return nil
}

func (r *catchTestPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *catchTestPetRepo) Count(_ context.Context, charID int64) (int, error) {
	n := 0
	for _, p := range r.pets {
		if p.CharacterID == charID {
			n++
		}
	}
	return n, nil
}

func TestFIX65A_Difficulty10TableAll12Cells(t *testing.T) {
	cases := []struct {
		name   string
		points int
		curHP  int
		want   int
	}{
		{"pts0_full", 0, 1000, 5},
		{"pts0_half", 0, 500, 8},
		{"pts0_low", 0, 100, 34},
		{"pts2_full", 2, 1000, 5},
		{"pts2_half", 2, 500, 18},
		{"pts2_low", 2, 100, 44},
		{"pts3_full", 3, 1000, 5},
		{"pts3_half", 3, 500, 23},
		{"pts3_low", 3, 100, 49},
		{"pts10_full", 10, 1000, 25},
		{"pts10_half", 10, 500, 58},
		{"pts10_low", 10, 100, 84},
	}
	for _, tc := range cases {
		got := calculateCatchRateDetailed(150, 100, tc.curHP, 1000, 20, 65, 10, tc.points, 0)
		if got != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestFIX65A_DifficultyBoundsExcessAndRateBonus(t *testing.T) {
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 1, 0, 0); got != 79 {
		t.Fatalf("diff 1 pts 0 at 10%% HP = %d, want 79", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 1, 1, 0); got != 84 {
		t.Fatalf("diff 1 pts 1 at 10%% HP = %d, want 84", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 12, 0, 0); got != 24 {
		t.Fatalf("diff 12 pts 0 at 10%% HP = %d, want 24", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 12, 10, 0); got != 74 {
		t.Fatalf("diff 12 pts 10 at 10%% HP = %d, want 74", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 12, 12, 0); got != 84 {
		t.Fatalf("diff 12 pts 12 at 10%% HP = %d, want 84", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 12, 20, 0); got != 84 {
		t.Fatalf("diff 12 pts 20 at 10%% HP = %d, want 84 (no excess bonus)", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 10, 15, 0); got != 84 {
		t.Fatalf("diff 10 pts 15 at 10%% HP = %d, want 84 (no excess bonus)", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 1000, 1000, 20, 65, 10, 0, 50); got != 25 {
		t.Fatalf("rateBonus +50 on diff 10 pts 0 full HP = %d, want 25", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, 20, 65, 10, 10, 100); got != 95 {
		t.Fatalf("cap check = %d, want 95", got)
	}
	if got := calculateCatchRateDetailed(100, 105, 1000, 1000, 20, 65, 12, 0, 0); got != 5 {
		t.Fatalf("floor check = %d, want 5", got)
	}
}

func TestFIX65A_AttemptCatchAllows1To12AndReturnsTotalPoints(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":100,"catchable":10}`,
			`{"id":342,"name":"Cây Mê Ảo","use_lv":50,"catchable":0}`,
			`{"id":612,"name":"Khó 12","use_lv":100,"catchable":12}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: 150}
	chars := memrepo.NewCharacters(ch)
	petsRepo := &catchTestPetRepo{}
	petSvc := apppet.NewService(petsRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetPetService(petSvc)
	svc.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {PetCatchPoints: 3},
	}})

	handler := &combatCatchHandler{service: svc, rng: func(int) int { return 99 }}

	blocked := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 342,
		CreatureLevel:    50,
		CurrentHP:        100,
		MaxHP:            1000,
		ItemCatchPoints:  2,
	})
	if blocked.Success || blocked.SelfCatch != 5 {
		t.Fatalf("catchable=0 result = %+v, want Success=false SelfCatch=5", blocked)
	}

	res10 := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 608,
		CreatureLevel:    100,
		CurrentHP:        100,
		MaxHP:            1000,
		ItemCatchPoints:  2,
	})
	if res10.Success || res10.SelfCatch != 5 || res10.Rate != 59 {
		t.Fatalf("catchable=10 (pts 3+2=5) result = %+v, want Success=false SelfCatch=5 Rate=59", res10)
	}

	res12 := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 612,
		CreatureLevel:    100,
		CurrentHP:        100,
		MaxHP:            1000,
		ItemCatchPoints:  10,
	})
	if res12.Success || res12.SelfCatch != 13 || res12.Rate != 84 {
		t.Fatalf("catchable=12 (pts 3+10=13) result = %+v, want Success=false SelfCatch=13 Rate=84", res12)
	}

	_ = context.Background()
}
